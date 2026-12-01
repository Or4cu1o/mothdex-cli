package app

import (
	"context"
	"testing"

	"github.com/Or4cu1o/mothdex-cli/internal/history"
	"github.com/Or4cu1o/mothdex-cli/internal/proxy"
	"github.com/Or4cu1o/mothdex-cli/internal/testutil/fakeproxy"
	"github.com/Or4cu1o/mothdex-cli/pkg/mothdex"
)

func TestNDJSONSnapshotProjectionKeepsTerminalFieldsSeparate(t *testing.T) {
	d := &downloads{jobs: map[JobID]*JobSnapshot{}, meta: map[JobID]jobMeta{}, subs: map[int]*subscriber{}}
	d.register("id", plan{entry: mothdex.Entry{Slug: "game"}, job: proxy.Job{Slug: "game", Link: mothdex.Link{Filename: "../bad\u202ename.zip", Size: 10, Format: "zip"}}, meta: jobMeta{expected: 10}})
	j := d.jobs["id"]
	if j.PlannedName != "badname.zip" || j.Name != "" || j.CatalogSize != 10 || j.Err != nil {
		t.Fatalf("planned snapshot: %+v", j)
	}
	service := &Service{dl: d}
	service.dl.onEvent(proxy.Event{JobID: "id", State: StateRetryWait, Attempt: 1, Bytes: 4, Err: &proxy.Error{Code: proxy.CodeNetwork, Message: "connection reset"}})
	if j.RetryCause == nil || j.RetryCause.Code != CodeNetwork || j.Err != nil {
		t.Fatalf("retry snapshot: %+v", j)
	}
	service.dl.onEvent(proxy.Event{JobID: "id", State: StateConnecting, Attempt: 2})
	if j.RetryCause != nil || j.Err != nil {
		t.Fatalf("new attempt: %+v", j)
	}
}

func TestNDJSONProjectionThroughFakeProxyAndHistory(t *testing.T) {
	r := newDLRig(t, DownloadConfig{})
	r.srv.Script("/f/ok", fakeproxy.Truncate(fakeproxy.Pattern(2000), 500), fakeproxy.OK(fakeproxy.Pattern(2000)))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	events := r.svc.Events(ctx)
	ids, err := r.svc.Enqueue(ctx, []DownloadRequest{{Ref: Ref{Slug: "game"}, DestDir: r.out}})
	if err != nil {
		t.Fatal(err)
	}
	// Only the fully collected terminal snapshot has Finished and the final name.
	retrySeen := false
	for ev := range events {
		if ev.Job.ID != ids[0] {
			t.Fatal(ev)
		}
		if ev.Job.PlannedName != "game.zip" || ev.Job.CatalogSize != 2000 {
			t.Fatalf("projection missing: %+v", ev.Job)
		}
		if ev.Job.State == StateRetryWait {
			retrySeen = true
			if ev.Job.RetryCause == nil || ev.Job.RetryCause.Code != CodeNetwork || ev.Job.Err != nil {
				t.Fatalf("retry cause: %+v", ev.Job)
			}
		}
		if ev.Job.Terminal() && !ev.Job.Finished.IsZero() {
			break
		}
	}
	if !retrySeen {
		t.Fatal("missing retry")
	}
	res, err := r.svc.Wait(context.Background())
	if err != nil || res.Done != 1 {
		t.Fatal(res, err)
	}
	records, err := r.hist.List(context.Background(), history.Filter{})
	if err != nil || len(records) != 1 || records[0].Filename != res.Jobs[0].Name {
		t.Fatal(records, err)
	}
}
