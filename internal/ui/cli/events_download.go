package cli

import (
	"context"
	"sync"
	"time"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
	"github.com/Or4cu1o/mothdex-cli/internal/i18n"
)

const eventProgressInterval = time.Second / 4

// transferNDJSON subscribes before Enqueue, then frames the buffered state changes after start.
// The subscription survives cancellation until the authoritative terminal snapshots arrive.
func (r *runtime) transferNDJSON(ctx context.Context, s *Session, reqs []app.DownloadRequest, f downloadFlags) (outcome, error) {
	p := r.printer()
	eventsCtx, stopEvents := context.WithCancel(context.WithoutCancel(ctx))
	defer stopEvents()
	events := s.Svc.Events(eventsCtx)
	ids, err := s.Svc.Enqueue(ctx, reqs)
	if err != nil {
		return outcome{}, err
	}
	positions := make(map[app.JobID]int, len(ids))
	for i, id := range ids {
		positions[id] = i + 1
	}
	starts := make([]map[string]any, len(ids))
	for _, j := range s.Svc.Jobs() {
		if n := positions[j.ID]; n > 0 {
			starts[n-1] = map[string]any{"job": n, "slug": j.Slug, "link_index": j.LinkIndex, "filename": j.PlannedName, "catalog_size": knownPositive(j.CatalogSize)}
		}
	}
	startErr := r.startEvents(map[string]any{"jobs": starts})
	// Even a failed start must settle the jobs and their history records.
	stopCancel := context.AfterFunc(ctx, func() {
		for _, id := range ids {
			_ = s.Svc.Cancel(id)
		}
	})
	defer stopCancel()
	var wg sync.WaitGroup
	wg.Go(func() { r.downloadEventLines(ctx, s, events, positions) })
	res, werr := s.Svc.Wait(context.WithoutCancel(ctx))
	if werr != nil {
		stopEvents()
	}
	wg.Wait()
	if startErr != nil {
		return outcome{}, startErr
	}
	if failure := r.events().failure(); failure != nil {
		return outcome{}, eventWriteError(failure)
	}
	if werr != nil {
		return outcome{}, werr
	}
	// Enqueue order is the event contract; Jobs and Wait retain their existing order.
	ordered := make([]app.JobSnapshot, len(ids))
	for _, j := range res.Jobs {
		if n := positions[j.ID]; n > 0 {
			ordered[n-1] = j
		}
	}
	res.Jobs = ordered
	if (s.Boxart || f.boxart) && !f.noBoxart {
		r.saveBoxarts(ctx, p, s, res)
	}
	if res.RefreshWarning != "" {
		p.warning(res.RefreshWarning)
	}
	recs := r.recordsFor(ctx, s, res.Jobs)
	rows := jobsJSON(res.Jobs, recs, p.ref)
	return outcome{data: map[string]any{"jobs": rows}, warn: func(p *printer) {
		for _, j := range res.Jobs {
			if j.SizeDrift {
				p.warning(p.T("ui.cli.download.size_drift", i18n.Args{"title": clean(firstNonEmpty(j.Title, j.Slug)), "real": humanSize(j.Expected), "catalog": humanSize(j.CatalogSize)}))
			}
		}
	}}, batchError(res)
}

func knownPositive(value int64) any {
	if value <= 0 {
		return nil
	}
	return value
}

func (r *runtime) downloadEventLines(ctx context.Context, s *Session, events <-chan app.Event, positions map[app.JobID]int) {
	ended := make(map[app.JobID]bool, len(positions))
	last := make(map[app.JobID]app.State, len(positions))
	ticks := make(map[app.JobID]time.Time, len(positions))
	// Reuse already-finished records in a burst; a missing record is fetched without waiting.
	records := make(map[string]app.HistoryRecord, len(positions))
	historyJobs := make([]app.JobSnapshot, 0, len(positions))
	for id := range positions {
		historyJobs = append(historyJobs, app.JobSnapshot{ID: id})
	}
	for ev := range events {
		j := ev.Job
		n := positions[j.ID]
		if n == 0 || ended[j.ID] {
			continue
		}
		if j.Terminal() {
			// The downloader's terminal event precedes collection. Wait for the richer app snapshot.
			if j.Finished.IsZero() {
				continue
			}
			ended[j.ID] = true
			if _, cached := records[string(j.ID)]; !cached {
				for id, record := range r.recordsFor(ctx, s, historyJobs) {
					records[id] = record
				}
			}
			row := jobsJSON([]app.JobSnapshot{j}, records, r.printer().ref)[0]
			row["job"] = n
			_ = r.events().write("job_end", row)
			if len(ended) == len(positions) {
				return
			}
			continue
		}
		now := r.printer().now()
		if j.State == app.StateTransferring && last[j.ID] == j.State && now.Sub(ticks[j.ID]) < eventProgressInterval {
			continue
		}
		if j.State == app.StateTransferring {
			ticks[j.ID] = now
		}
		last[j.ID] = j.State
		var cause any
		if j.State == app.StateRetryWait && j.RetryCause != nil {
			cause = map[string]any{"code": j.RetryCause.Code, "message": englishMessage(j.RetryCause)}
		}
		total := j.Expected
		if total <= 0 {
			total = j.CatalogSize
		}
		_ = r.events().write("progress", map[string]any{"job": n, "slug": j.Slug, "state": j.State, "attempt": max(j.Attempt, 1), "bytes": j.Bytes, "total": knownPositive(total), "rate_bps": knownPositive(j.RateBps), "cause": cause})
	}
}
