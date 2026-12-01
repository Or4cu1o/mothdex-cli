package tui

import (
	"maps"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
)

// "Reload configuration" (ui.md section 6): the command, the report of its result, and the values that are saved
// but still waiting.

type reloadDoneMsg struct {
	res  app.ReloadResult
	list []app.Setting // the running values after the reload
	err  error
}

func reloadCmd(e *env) tea.Cmd {
	return func() tea.Msg {
		res, err := e.svc.ReloadConfig(e.ctx)
		if err != nil {
			return reloadDoneMsg{err: err}
		}
		return reloadDoneMsg{res: res, list: runningSettings(e)}
	}
}

// runningSettings is ConfigList after a successful reload; a failure is only logged, since Settings reads it again.
func runningSettings(e *env) []app.Setting {
	list, err := e.svc.ConfigList()
	if err != nil && e.log != nil {
		e.log.Warn("cannot read the settings", "err", err)
	}
	return list
}

// savedAfter remembers the value of a set that waits for an empty queue or for the next start, and forgets the
// one it replaces (also when the reload after the set failed: the result then names no key).
func savedAfter(saved map[string]string, msg setDoneMsg) map[string]string {
	out := maps.Clone(saved)
	if out == nil {
		out = map[string]string{}
	}
	delete(out, msg.key)
	if !msg.reset && (slices.Contains(msg.res.Pending, msg.key) || slices.Contains(msg.res.NeedsRestart, msg.key)) {
		out[msg.key] = msg.value
	}
	return out
}

// stillPending drops the remembered values the service no longer marks as pending.
func stillPending(saved map[string]string, list []app.Setting) map[string]string {
	out := map[string]string{}
	for _, s := range list {
		if v, ok := saved[s.Key]; ok && s.Pending {
			out[s.Key] = v
		}
	}
	return out
}

// reloadReport is what Settings shows over the list after a reload: the keys of each class, or the failure.
type reloadReport struct {
	res  app.ReloadResult
	fail *failure // nil on success
	top  int      // the first line shown
}

func (s settingsScreen) onReload(msg reloadDoneMsg, rt *shared) (screen, tea.Cmd) {
	s.edit, s.askCache = nil, false
	if msg.err != nil { // the root shows the toast; the running values did not change
		f := rt.failureOf(msg.err)
		s.report = &reloadReport{fail: &f}
		return s, nil
	}
	s.report = &reloadReport{res: msg.res}
	s.applied = map[string]bool{}
	for _, key := range msg.res.Applied {
		s.applied[key] = true
	}
	return s.load(rt)
}

func (s settingsScreen) onReportKey(ev keyEv, rt *shared) (screen, tea.Cmd) {
	r := *s.report
	switch ev.a {
	case actEnter, actBack:
		s.report = nil
		return s, nil
	case actReload:
		return s, reloadCmd(rt.env)
	case actUp:
		r.top = max(r.top-1, 0)
	case actDown:
		width, height := rt.w-4, rt.h-4
		r.top = min(r.top+1, max(len(r.lines(rt, width))-height, 0))
	}
	s.report = &r
	return s, nil
}

// lines are the report, wrapped to w cells.
func (r reloadReport) lines(rt *shared, w int) []string {
	if f := r.fail; f != nil {
		out := []string{render(rt.st.heading, rt.T("ui.reload.failed_title", nil)), ""}
		for _, l := range wrapWords(f.msg, w) {
			out = append(out, render(rt.st.bad, l))
		}
		out = append(out, wrapWords(f.hint, w)...)
		return append(out, "", render(rt.st.dim, f.tag()))
	}
	out := []string{render(rt.st.heading, rt.T("ui.reload.done_title", nil))}
	for _, group := range []struct {
		label string
		keys  []string
	}{
		{"applied", r.res.Applied}, {"pending", r.res.Pending},
		{"needs_restart", r.res.NeedsRestart}, {"overridden", r.res.Overridden},
	} {
		if len(group.keys) == 0 {
			continue
		}
		out = append(out, "")
		out = append(out, wrapWords(rt.T("ui.reload."+group.label, nil), w)...)
		for _, key := range group.keys {
			out = append(out, "  "+clean(key))
		}
	}
	if len(out) == 1 {
		out = append(out, "", rt.T("ui.reload.unchanged", nil))
	}
	return out
}

func (s settingsScreen) reportView(rt *shared, w, h int) screenView {
	lines := s.report.lines(rt, w)
	top := min(s.report.top, max(len(lines)-h, 0))
	return screenView{body: lines[top:], status: rt.T("ui.tui.settings.report_help", nil)}
}
