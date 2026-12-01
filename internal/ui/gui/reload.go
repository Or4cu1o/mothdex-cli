package gui

import (
	"maps"
	"slices"
	"time"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
)

// "Reload configuration" (docs/contracts/cli/ui.md section 6): the call, its result, the values that are saved but
// still waiting, and the language that changes while the GUI runs.

const (
	// idleRecheck is how long after a job ends the settings are read again while a value is pending.
	idleRecheck = 250 * time.Millisecond
	// reloadDialogLines holds the message, the hint and the code with the ref.
	reloadDialogLines = 8
)

type reloadDoneMsg struct {
	res  app.ReloadResult
	list []app.Setting // the running values after the reload; nil when they could not be read
	err  error
}

func (m Model) reloadCmd() Cmd {
	svc, ctx, log := m.o.Service, m.o.Context, m.o.Log
	return func() Msg {
		res, err := svc.ReloadConfig(ctx)
		if err != nil {
			return reloadDoneMsg{err: err}
		}
		list, err := svc.ConfigList()
		if err != nil {
			log.Warn("gui: ConfigList", "err", err)
		}
		return reloadDoneMsg{res: res, list: list}
	}
}

// onReload applies the running values and shows the classes of what changed, or the error in a dialog.
func (m Model) onReload(msg reloadDoneMsg, now time.Time) (Model, []Cmd) {
	m.settings.reloading = false
	if m.screen == screenExit {
		return m, nil
	}
	if msg.err != nil {
		if canceled(msg.err) {
			return m, nil
		}
		f := m.report(msg.err, "reload")
		return m.showReloadFailure(f, f.msg, now), nil
	}
	m.saved = nil // the file was read again: what was saved before may not be what it holds now
	var cmds []Cmd
	if msg.list != nil {
		m = m.onConfig(configMsg{list: msg.list})
		m = m.applyLanguage(msg.list, now)
	} else {
		cmds = []Cmd{configCmd(m.o.Service)}
	}
	applied := map[string]bool{}
	for _, key := range msg.res.Applied {
		applied[key] = true
	}
	m.settings.applied, m.settings.errs = applied, map[string]string{}
	if m.screen != screenSettings || m.overlay != overlayNone || m.settings.ed != nil {
		return m.withToast(m.tr("ui.reload.done_title", nil), toastOK, now), cmds
	}
	m.reloaded = msg.res
	m.settings.ed = &settingsEditor{kind: edInfo, row: "reload"}
	return m, cmds
}

// showReloadFailure is the dialog with the error and its hint. With something else open, a toast says it instead of
// covering that.
func (m Model) showReloadFailure(f failure, message string, now time.Time) Model {
	if m.overlay != overlayNone || m.screen == screenExit {
		return m.withToastFor(f.tagged(message), toastError, noticeFor, now)
	}
	detail := message
	if f.hint != "" {
		detail += "\n" + f.hint
	}
	detail += "\n" + m.tr("ui.gui.error.code_ref", map[string]any{"code": f.code, "ref": f.ref})
	return m.openDialog(dialogState{
		kind: dialogReloadFailed, title: m.tr("ui.reload.failed_title", nil), detail: detail, lines: reloadDialogLines,
		buttons: []dialogButton{{btnOK, m.tr("ui.gui.logs.ok", nil)}},
	}, now)
}

// reloadLines are the lines of the result panel: each class that has keys, with them under it.
func (m Model) reloadLines() []infoLine {
	var lines []infoLine
	for _, group := range []struct {
		label string
		keys  []string
	}{
		{"applied", m.reloaded.Applied}, {"pending", m.reloaded.Pending},
		{"needs_restart", m.reloaded.NeedsRestart}, {"overridden", m.reloaded.Overridden},
	} {
		if len(group.keys) == 0 {
			continue
		}
		lines = append(lines, infoLine{text: m.tr("ui.reload."+group.label, nil), gap: len(lines) > 0})
		for _, key := range group.keys {
			lines = append(lines, infoLine{text: app.SanitizeText(key), indent: 1})
		}
	}
	if len(lines) == 0 {
		return []infoLine{{text: m.tr("ui.reload.unchanged", nil)}}
	}
	return lines
}

// savedAfter remembers the value of a set that waits for an empty queue or for the next start, and forgets the one
// it replaces (also when the reload after the set failed: the result then names no key).
func savedAfter(saved map[string]string, msg configSetMsg) map[string]string {
	out := maps.Clone(saved)
	if out == nil {
		out = map[string]string{}
	}
	delete(out, msg.row)
	if !msg.reset && (slices.Contains(msg.res.Pending, msg.row) || slices.Contains(msg.res.NeedsRestart, msg.row)) {
		out[msg.row] = msg.value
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

// withKey is m with key set or removed.
func withKey(m map[string]bool, key string, on bool) map[string]bool {
	out := maps.Clone(m)
	if out == nil {
		out = map[string]bool{}
	}
	delete(out, key)
	if on {
		out[key] = true
	}
	return out
}

func (m Model) anyPending() bool {
	return slices.ContainsFunc(m.config, func(s app.Setting) bool { return s.Pending })
}

// applyLanguage reloads the catalog when interface.language changed; the next frame is drawn with it.
func (m Model) applyLanguage(list []app.Setting, now time.Time) Model {
	at := slices.IndexFunc(list, func(s app.Setting) bool { return s.Key == "interface.language" })
	value := ""
	if at >= 0 {
		value, _ = list[at].Value.(string)
	}
	if m.o.Translate == nil || at < 0 {
		return m
	}
	t, fallback := m.o.Translate(value)
	if t.Locale() == m.o.T.Locale() && fallback == m.o.LocaleFallback {
		return m
	}
	started := fallback && !m.o.LocaleFallback
	m.o.T, m.o.LocaleFallback = t, fallback
	if m.db == dbLoaded {
		m.entriesText = formatCount(t, m.entries)
	}
	m.settings.errs = map[string]string{} // written in the language before
	if started && m.screen != screenSplash {
		m = m.withToastFor(m.tr("ui.gui.locale_fallback", nil), toastWarn, noticeFor, now)
	}
	return m
}
