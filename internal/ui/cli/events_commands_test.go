package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
	"github.com/Or4cu1o/mothdex-cli/internal/buildinfo"
	"github.com/Or4cu1o/mothdex-cli/internal/testutil/fakeclock"
	"github.com/Or4cu1o/mothdex-cli/pkg/mothdex"
)

// Only the command/service boundary is scripted here; app projection tests use the fake proxy.
type eventService struct {
	Service
	search       func(context.Context, app.SearchQuery) (app.SearchPage, error)
	snapshots    []app.JobSnapshot
	events       chan app.Event
	enqueue      func(context.Context, []app.DownloadRequest) ([]app.JobID, error)
	wait         func() (app.BatchResult, error)
	cancel       func(app.JobID) error
	history      []app.HistoryRecord
	historyCalls int
}

func (s *eventService) Search(ctx context.Context, q app.SearchQuery) (app.SearchPage, error) {
	return s.search(ctx, q)
}
func (s *eventService) Links(context.Context, app.Ref, app.LinkSelector) ([]app.LinkChoice, error) {
	return []app.LinkChoice{{Index: 1, Available: true, Link: mothdex.Link{Size: 10}}}, nil
}
func (s *eventService) Events(context.Context) <-chan app.Event { return s.events }
func (s *eventService) Enqueue(ctx context.Context, reqs []app.DownloadRequest) ([]app.JobID, error) {
	return s.enqueue(ctx, reqs)
}
func (s *eventService) Jobs() []app.JobSnapshot                       { return s.snapshots }
func (s *eventService) Wait(context.Context) (app.BatchResult, error) { return s.wait() }
func (s *eventService) Cancel(id app.JobID) error {
	if s.cancel != nil {
		return s.cancel(id)
	}
	return nil
}
func (s *eventService) History(context.Context, app.HistoryFilter) ([]app.HistoryRecord, error) {
	s.historyCalls++
	return s.history, nil
}

func eventDeps(t *testing.T, s *eventService, w io.Writer) (Deps, *bytes.Buffer, *fakeclock.Clock) {
	t.Helper()
	d, _ := helpDeps(t)
	clock := fakeclock.New(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	stderr := new(bytes.Buffer)
	d.Stdout, d.Stderr, d.Now = w, stderr, clock.Now
	d.Version = func() buildinfo.Info { return buildinfo.Info{Version: "1.2.3"} }
	d.Open = func(context.Context, Globals) (*Session, error) {
		return &Session{Svc: s, T: d.Translator("en_us"), PageSize: 10}, nil
	}
	return d, stderr, clock
}

func assertEventRun(t *testing.T, w *eventWriter, code int, command string) []map[string]any {
	t.Helper()
	events := decodeEvents(t, w.String())
	terminals := 0
	for i, e := range events {
		if e["command"] != command {
			t.Fatalf("command: %v", e)
		}
		if e["type"] == "done" || e["type"] == "error" {
			terminals++
			if i != len(events)-1 || e["exit_code"] != float64(code) {
				t.Fatalf("terminal: %v exit=%d", e, code)
			}
		}
	}
	if terminals != 1 || w.writes != len(events) || w.flushes != len(events) {
		t.Fatalf("terminals=%d events=%d writes=%d flushes=%d", terminals, len(events), w.writes, w.flushes)
	}
	return events
}

func TestEventSearchFramingWarningsQuietAndJSONParity(t *testing.T) {
	raw := "Game\n\x1b\u0085\u202e\u200b"
	s := &eventService{search: func(context.Context, app.SearchQuery) (app.SearchPage, error) {
		return app.SearchPage{Page: 1, TotalPages: 1, TotalResults: 1, Dropped: 1, Results: []app.IndexedEntry{{Index: 1, Entry: mothdex.Entry{Slug: "game", Title: raw}}}}, nil
	}}
	var outputs []string
	for _, quiet := range []bool{false, true} {
		w := &eventWriter{}
		d, stderr, _ := eventDeps(t, s, w)
		exportPath := filepath.Join(t.TempDir(), "results.json")
		args := []string{"search", "game", "--events", "--export", exportPath}
		if quiet {
			args = append(args, "-q")
		}
		code := Execute(context.Background(), d, args)
		events := assertEventRun(t, w, code, "search")
		if code != 0 || len(events) != 3 || events[0]["type"] != "start" || events[1]["type"] != "warning" {
			t.Fatalf("%d: %v", code, events)
		}
		terminal := events[2]
		data := terminal["data"].(map[string]any)
		exported, err := os.ReadFile(exportPath) //nolint:gosec // Explicit export under the test temp directory.
		if err != nil {
			t.Fatal(err)
		}
		var export envelope
		if err := json.Unmarshal(exported, &export); err != nil || !reflect.DeepEqual(export.Data, data) {
			t.Fatal(export, err)
		}
		if !reflect.DeepEqual(events[0]["query"], data["query"]) || data["results"].([]any)[0].(map[string]any)["title"] != raw {
			t.Fatal(data)
		}
		warning := events[1]["message"]
		if _, ok := events[1]["code"]; ok || terminal["warnings"].([]any)[0] != warning {
			t.Fatal(events)
		}
		if quiet && stderr.Len() != 0 || !quiet && !strings.Contains(stderr.String(), warning.(string)) {
			t.Fatal(stderr)
		}
		var jsonOut bytes.Buffer
		d.Stdout = &jsonOut
		if code := Execute(context.Background(), d, []string{"search", "game", "--json"}); code != 0 {
			t.Fatal(code)
		}
		var e envelope
		if err := json.Unmarshal(jsonOut.Bytes(), &e); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(e.Data, data) {
			t.Fatalf("json=%v events=%v", e.Data, data)
		}
		outputs = append(outputs, w.String())
	}
	if outputs[0] != outputs[1] {
		t.Fatal("quiet changed the event stream")
	}
}

func TestEventErrorsBeforeAndAfterStart(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		args                       []string
		openError, errorAfterStart bool
		command                    string
		code                       int
	}{
		{name: "unknown command", args: []string{"unknown", "--events"}, command: "", code: 2},
		{name: "late flag", args: []string{"search", "--page", "bad", "--events"}, command: "search", code: 2},
		{name: "unsupported", args: []string{"--events", "info", "game"}, command: "info", code: 2},
		{name: "conflicting modes", args: []string{"search", "--events", "--json"}, command: "search", code: 2},
		{name: "parse", args: []string{"search", "--events", "--page", "bad"}, command: "search", code: 2},
		{name: "help", args: []string{"--events", "--help"}, command: "", code: 2},
		{name: "invalid query", args: []string{"search", "--events", "--page", "0"}, command: "search", code: 2},
		{name: "open", args: []string{"search", "--events"}, openError: true, command: "search", code: 4},
		{name: "search failure", args: []string{"search", "--events"}, errorAfterStart: true, command: "search", code: 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &eventService{search: func(context.Context, app.SearchQuery) (app.SearchPage, error) {
				return app.SearchPage{}, &app.Error{Code: app.CodeNetwork, Message: "offline"}
			}}
			w := &eventWriter{}
			d, _, _ := eventDeps(t, s, w)
			if tc.openError {
				d.Open = func(context.Context, Globals) (*Session, error) {
					return nil, &app.Error{Code: app.CodeNetwork, Message: "offline"}
				}
			}
			code := Execute(context.Background(), d, tc.args)
			events := assertEventRun(t, w, code, tc.command)
			want := 1
			if tc.errorAfterStart {
				want = 2
				if events[0]["type"] != "start" {
					t.Fatal(events)
				}
			}
			if code != tc.code || len(events) != want || events[len(events)-1]["error"].(map[string]any)["ref"] == "" {
				t.Fatalf("%d %v", code, events)
			}
		})
	}
}

func TestEventDownloadOrderPartialBatchAndTerminalParity(t *testing.T) {
	for _, state := range []app.State{app.StateDone, app.StateFailed, app.StateCanceled} {
		t.Run(string(state), func(t *testing.T) {
			w := &eventWriter{}
			s := &eventService{events: make(chan app.Event, 32)}
			d, _, clock := eventDeps(t, s, w)
			first := app.JobSnapshot{ID: "a", Slug: "first", PlannedName: "safe.zip", CatalogSize: 10, Expected: 10, State: app.StateQueued, LinkIndex: 1, Started: clock.Now()}
			second := first
			second.ID, second.Slug = "b", "second"
			s.snapshots = []app.JobSnapshot{second, first}
			s.history = []app.HistoryRecord{{ID: "a", RawName: "first.zip", CRC: "ok"}, {ID: "b", RawName: "second.zip", CRC: "ok"}}
			first.State = app.StateDone
			first.Name = "safe (1).zip"
			first.Finished = clock.Now().Add(time.Second)
			second.State = state
			second.Name = "safe.zip"
			second.Finished = first.Finished
			if state != app.StateDone {
				second.Err = &app.Error{Code: app.CodeNetwork, Message: "offline"}
			}
			if state == app.StateCanceled {
				second.Err = &app.Error{Code: app.CodeCanceled, Message: "canceled"}
			}
			res := app.BatchResult{Done: 1, Jobs: []app.JobSnapshot{second, first}}
			wantCode := 0
			switch state {
			case app.StateDone:
				res.Done++
			case app.StateFailed:
				res.Failed = 1
				wantCode = 7
			case app.StateCanceled:
				res.Cancel = 1
				wantCode = 130
			}
			s.enqueue = func(context.Context, []app.DownloadRequest) ([]app.JobID, error) {
				for _, j := range []app.JobSnapshot{first, second} {
					p := j
					p.State = app.StateConnecting
					p.Finished = time.Time{}
					s.events <- app.Event{Job: p}
					s.events <- app.Event{Job: j}
				}
				return []app.JobID{"a", "b"}, nil
			}
			s.wait = func() (app.BatchResult, error) { return res, nil }
			code := Execute(context.Background(), d, []string{"download", "first", "second", "--events", "-f"})
			events := assertEventRun(t, w, code, "download")
			if s.historyCalls != 2 {
				t.Fatalf("regression T-137b: want one burst read plus terminal read, got %d", s.historyCalls)
			}
			if code != wantCode || events[0]["type"] != "start" {
				t.Fatalf("%d %v", code, events)
			}
			starts := events[0]["jobs"].([]any)
			if starts[0].(map[string]any)["slug"] != "first" || starts[0].(map[string]any)["filename"] != "safe.zip" {
				t.Fatal(starts)
			}
			jobs := events[len(events)-1]["data"].(map[string]any)["jobs"].([]any)
			if jobs[0].(map[string]any)["slug"] != "first" {
				t.Fatal(jobs)
			}
			ends := 0
			for _, e := range events {
				if e["type"] == "job_end" {
					ends++
					n := int(e["job"].(float64))
					row := jobs[n-1].(map[string]any)
					for k, v := range row {
						if !reflect.DeepEqual(e[k], v) {
							t.Fatalf("job_end differs: %s %v != %v", k, e[k], v)
						}
					}
				}
			}
			if ends != 2 {
				t.Fatal(events)
			}
		})
	}
}

func TestEventBrokenPipeCancelsJobsBeforeReturning(t *testing.T) {
	w := &eventWriter{}
	s := &eventService{events: make(chan app.Event, 8)}
	d, _, clock := eventDeps(t, s, w)
	j := app.JobSnapshot{ID: "a", Slug: "game", PlannedName: "game.zip", CatalogSize: 10, State: app.StateQueued, Started: clock.Now()}
	s.snapshots = []app.JobSnapshot{j}
	s.enqueue = func(context.Context, []app.DownloadRequest) ([]app.JobID, error) { return []app.JobID{"a"}, nil }
	canceled := make(chan struct{})
	var once sync.Once
	s.cancel = func(app.JobID) error { once.Do(func() { close(canceled) }); return nil }
	s.wait = func() (app.BatchResult, error) {
		// A real downloader writes history before publishing its collected terminal snapshot.
		<-canceled
		j.State = app.StateCanceled
		j.Finished = clock.Now()
		j.Err = &app.Error{Code: app.CodeCanceled, Message: "canceled"}
		s.history = []app.HistoryRecord{{ID: "a", State: "canceled"}}
		s.events <- app.Event{Job: j}
		return app.BatchResult{Jobs: []app.JobSnapshot{j}, Cancel: 1}, nil
	}
	// Flush failure occurs after the first start line has been written.
	w.flushErr = io.ErrClosedPipe
	code := Execute(context.Background(), d, []string{"download", "game", "--events"})
	if code != 130 || w.writes != 1 || len(s.history) != 1 {
		t.Fatalf("exit=%d writes=%d history=%v", code, w.writes, s.history)
	}
}

func TestEventDownloadSearchAndConfirmation(t *testing.T) {
	for _, force := range []bool{false, true} {
		t.Run(fmt.Sprint(force), func(t *testing.T) {
			w := &eventWriter{}
			s := &eventService{events: make(chan app.Event, 2)}
			d, _, clock := eventDeps(t, s, w)
			s.search = func(context.Context, app.SearchQuery) (app.SearchPage, error) {
				return app.SearchPage{Results: []app.IndexedEntry{{Entry: mothdex.Entry{Slug: "chosen"}}}}, nil
			}
			oldOpen := d.Open
			d.Open = func(ctx context.Context, g Globals) (*Session, error) {
				session, err := oldOpen(ctx, g)
				session.Confirm = true
				return session, err
			}
			j := app.JobSnapshot{ID: "a", Slug: "chosen", State: app.StateSkipped, Started: clock.Now(), Finished: clock.Now()}
			s.snapshots = []app.JobSnapshot{j}
			s.enqueue = func(_ context.Context, reqs []app.DownloadRequest) ([]app.JobID, error) {
				if reqs[0].Ref.Slug != "chosen" {
					t.Fatal(reqs)
				}
				s.events <- app.Event{Job: j}
				return []app.JobID{"a"}, nil
			}
			s.wait = func() (app.BatchResult, error) { return app.BatchResult{Jobs: []app.JobSnapshot{j}, Skipped: 1}, nil }
			args := []string{"download", "--search", "query", "--events"}
			// A batch triggers confirmation even when each catalog size is small.
			if !force {
				args = []string{"download", "first", "second", "--events"}
			} else {
				args = append(args, "-f")
			}
			code := Execute(context.Background(), d, args)
			events := assertEventRun(t, w, code, "download")
			if force {
				if code != 0 || len(events) != 3 {
					t.Fatal(code, events)
				}
			} else {
				if code != 2 || len(events) != 1 || events[0]["error"].(map[string]any)["code"] != app.CodeConfirmationNeeded {
					t.Fatal(code, events)
				}
			}
		})
	}
}

func TestEventRetryThrottleAndUnknownValuesUseFakeClock(t *testing.T) {
	w := &eventWriter{}
	s := &eventService{events: make(chan app.Event, 40)}
	d, _, clock := eventDeps(t, s, w)
	// Each clock read advances fake time; no scheduler timing controls the throttle assertions.
	d.Now = func() time.Time { now := clock.Now(); clock.Advance(50 * time.Millisecond); return now }
	ctx := context.Background()
	r := &runtime{d: d, g: Globals{Events: true}, ctx: ctx, cmd: "download"}
	if err := r.startEvents(map[string]any{"jobs": []any{}}); err != nil {
		t.Fatal(err)
	}
	j := app.JobSnapshot{ID: "a", Slug: "game", State: app.StateConnecting, Attempt: 1}
	emit := func() { s.events <- app.Event{Job: j} }
	emit()
	j.State = app.StateWarming
	emit()
	j.State = app.StateTransferring
	for range 16 {
		j.Bytes++
		emit()
	}
	j.State = app.StateRetryWait
	j.RetryCause = &app.Error{Code: app.CodeNetwork, Message: "connection reset", Cause: io.ErrUnexpectedEOF}
	emit()
	j.RetryCause = nil
	j.State = app.StateConnecting
	j.Attempt = 2
	j.Bytes = 0
	emit()
	j.State = app.StateDone
	j.Finished = clock.Now()
	emit()
	close(s.events)
	r.downloadEventLines(ctx, &Session{Svc: s}, s.events, map[app.JobID]int{"a": 1})
	if err := r.finishEvents(map[string]any{"jobs": []any{}}, nil); err != nil {
		t.Fatal(err)
	}
	events := assertEventRun(t, w, 0, "download")
	var previous time.Time
	transfers, retries, connections := 0, 0, 0
	for _, e := range events {
		if e["type"] != "progress" {
			continue
		}
		if e["total"] != nil || e["rate_bps"] != nil {
			t.Fatalf("unknown value: %v", e)
		}
		switch e["state"] {
		case "transferring":
			now, _ := time.Parse("2006-01-02T15:04:05.000Z", e["ts"].(string))
			if !previous.IsZero() && now.Sub(previous) < 250*time.Millisecond {
				t.Fatalf("unthrottled: %v", e)
			}
			previous = now
			transfers++
		case "retry_wait":
			retries++
			if e["cause"].(map[string]any)["code"] != "network" || e["attempt"] != float64(1) {
				t.Fatal(e)
			}
		case "connecting":
			connections++
			if connections == 2 && e["attempt"] != float64(2) {
				t.Fatal(e)
			}
		}
		if e["state"] != "retry_wait" && e["cause"] != nil {
			t.Fatal(e)
		}
	}
	if transfers < 2 || transfers >= 16 || retries != 1 || connections != 2 || strings.Contains(w.String(), "unexpected EOF") {
		t.Fatal(w.String())
	}
}

// Regression T-137b: output selection survives a bad boolean, before Cobra's hooks run.
func TestMachineModeInvalidBooleanStillPrintsUsage(t *testing.T) {
	for _, mode := range []string{"events", "json"} {
		t.Run(mode, func(t *testing.T) {
			for _, runner := range []bool{false, true} {
				t.Run(fmt.Sprint(runner), func(t *testing.T) {
					w := &eventWriter{}
					d, _, _ := eventDeps(t, &eventService{}, w)
					args := []string{"search", "--" + mode + "=maybe"}
					code := 0
					if runner {
						code = NewRunner(d, &Session{T: d.Translator("en_us")}, false).Run(context.Background(), args)
					} else {
						code = Execute(context.Background(), d, args)
					}
					if code != 2 {
						t.Fatal(code)
					}
					if mode == "events" {
						events := assertEventRun(t, w, code, "search")
						if len(events) != 1 || events[0]["type"] != "error" || events[0]["error"].(map[string]any)["code"] != "usage" {
							t.Fatal(events)
						}
					} else {
						var doc envelope
						if err := json.Unmarshal(w.Bytes(), &doc); err != nil || doc.Error == nil || doc.Error.Code != "usage" || doc.Error.ExitCode != 2 {
							t.Fatal(doc, err)
						}
					}
				})
			}
		})
	}
}

func TestJobEndDoesNotWaitForOtherJobs(t *testing.T) {
	w := &eventWriter{}
	s := &eventService{events: make(chan app.Event, 8)}
	d, _, clock := eventDeps(t, s, w)
	first := app.JobSnapshot{ID: "a", Slug: "first", State: app.StateDone, Started: clock.Now(), Finished: clock.Now()}
	second := first
	second.ID = "b"
	second.Slug = "second"
	s.snapshots = []app.JobSnapshot{first, second}
	s.history = []app.HistoryRecord{{ID: "a", CRC: "ok"}}
	firstEnd := make(chan struct{})
	w.onWrite = func(line []byte) {
		var e map[string]any
		if err := json.Unmarshal(line, &e); err != nil {
			t.Error(err)
			return
		}
		if e["type"] == "job_end" && e["job"] == float64(1) {
			close(firstEnd)
		}
	}
	s.enqueue = func(context.Context, []app.DownloadRequest) ([]app.JobID, error) {
		s.events <- app.Event{Job: first}
		return []app.JobID{"a", "b"}, nil
	}
	s.wait = func() (app.BatchResult, error) {
		// The second job can finish only after the first job_end reaches stdout.
		<-firstEnd
		s.history = append(s.history, app.HistoryRecord{ID: "b", CRC: "ok"})
		s.events <- app.Event{Job: second}
		return app.BatchResult{Done: 2, Jobs: []app.JobSnapshot{first, second}}, nil
	}
	code := Execute(t.Context(), d, []string{"download", "first", "second", "--events", "-f"})
	events := assertEventRun(t, w, code, "download")
	if code != 0 || len(events) != 4 || events[1]["type"] != "job_end" || events[1]["job"] != float64(1) {
		t.Fatal(code, events)
	}
}
