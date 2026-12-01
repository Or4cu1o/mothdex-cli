package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
	"github.com/Or4cu1o/mothdex-cli/internal/i18n"
	"github.com/Or4cu1o/mothdex-cli/internal/testutil/fakeclock"
	"github.com/Or4cu1o/mothdex-cli/internal/testutil/fakeproxy"
	"github.com/Or4cu1o/mothdex-cli/internal/ui/cli"
	"github.com/Or4cu1o/mothdex-cli/locales"
)

type closedEventOutput struct {
	bytes.Buffer
	calls int
}

func (w *closedEventOutput) Write(p []byte) (int, error) {
	w.calls++
	if w.calls > 1 {
		return 0, io.ErrClosedPipe
	}
	return w.Buffer.Write(p)
}

func TestNDJSONCommandWithRealAppProxyRetryAndHistory(t *testing.T) {
	for _, broken := range []bool{false, true} {
		t.Run(map[bool]string{false: "retry", true: "closed pipe"}[broken], func(t *testing.T) {
			svc, proxy, dir := app.NewEventCommandFixture(t)
			clock := fakeclock.New(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
			body := fakeproxy.Pattern(2000)
			if broken {
				proxy.Script("/f/ok", fakeproxy.StallBeforeFirstByte(body, time.Hour))
			} else {
				proxy.Script("/f/ok", fakeproxy.Truncate(body, 500), fakeproxy.OK(body))
			}
			bundle, err := i18n.Load(locales.FS)
			if err != nil {
				t.Fatal(err)
			}
			tr := bundle.New("en_us")
			var full bytes.Buffer
			closed := &closedEventOutput{}
			var stdout io.Writer = &full
			if broken {
				stdout = closed
			}
			d := cli.Deps{Now: clock.Now, Stdout: stdout, Stderr: io.Discard, Stdin: strings.NewReader(""), Translator: func(string) *i18n.Translator { return tr }, Open: func(context.Context, cli.Globals) (*cli.Session, error) {
				return &cli.Session{Svc: svc, T: tr, Color: "never"}, nil
			}}
			code := cli.Execute(t.Context(), d, []string{"download", "game", "--slug", "--events", "-o", dir})
			records, err := svc.History(context.Background(), app.HistoryFilter{})
			if err != nil || len(records) != 1 {
				t.Fatal(records, err)
			}
			if broken {
				if code != 130 || closed.calls != 2 || records[0].State != "canceled" {
					t.Fatalf("exit=%d calls=%d history=%+v", code, closed.calls, records)
				}
				var start map[string]any
				if err := json.Unmarshal(closed.Bytes(), &start); err != nil || start["type"] != "start" {
					t.Fatal(start, err)
				}
				return
			}
			if code != 0 || records[0].State != "done" || records[0].Attempts != 2 {
				t.Fatal(code, records)
			}
			lines := strings.Split(strings.TrimSuffix(full.String(), "\n"), "\n")
			ended, retries := 0, 0
			lastType := ""
			for i, line := range lines {
				var event map[string]any
				if err := json.Unmarshal([]byte(line), &event); err != nil {
					t.Fatal(err)
				}
				if event["seq"] != float64(i+1) || event["ts"] != "2026-12-01T12:00:00.000Z" {
					t.Fatal(event)
				}
				if i == 0 && event["type"] != "start" {
					t.Fatal(event)
				}
				if event["type"] == "progress" {
					if ended > 0 {
						t.Fatal("progress after job_end")
					}
					if event["state"] == "retry_wait" {
						retries++
						if event["cause"].(map[string]any)["code"] != "network" {
							t.Fatal(event)
						}
					}
				}
				if event["type"] == "job_end" {
					ended++
					if event["raw_filename"] != records[0].RawName || event["attempts"] != float64(2) {
						t.Fatal(event)
					}
				}
				lastType = event["type"].(string)
				if lastType == "done" && event["exit_code"] != float64(code) {
					t.Fatal(event)
				}
			}
			if ended != 1 || retries != 1 || lastType != "done" {
				t.Fatalf("ends=%d retries=%d last=%s", ended, retries, lastType)
			}
		})
	}
}
