package tui

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
	"github.com/Or4cu1o/mothdex-cli/internal/config"
	"github.com/Or4cu1o/mothdex-cli/internal/i18n"
	"github.com/Or4cu1o/mothdex-cli/locales"
)

// reloadSvc answers ReloadConfig with result or err, and onReload changes what ConfigList gives afterwards, the way
// the service publishes a new snapshot. A save changes nothing by itself.
type reloadSvc struct {
	service
	list     []app.Setting
	result   app.ReloadResult
	err      error
	onReload func(list []app.Setting)
	sets     []string
	lists    int // ConfigList calls
}

func (f *reloadSvc) ConfigList() ([]app.Setting, error) {
	f.lists++
	return append([]app.Setting(nil), f.list...), nil
}

func (f *reloadSvc) ConfigSet(key, value string) error {
	f.sets = append(f.sets, key+"="+value)
	return nil
}

func (f *reloadSvc) ReloadConfig(context.Context) (app.ReloadResult, error) {
	if f.err == nil && f.onReload != nil {
		f.onReload(f.list)
	}
	return f.result, f.err
}

func (f *reloadSvc) set(key string, change func(*app.Setting)) {
	for i := range f.list {
		if f.list[i].Key == key {
			change(&f.list[i])
		}
	}
}

func reloadHarness(t *testing.T, opts ...harnessOpt) (*harness, *reloadSvc) {
	t.Helper()
	fake := settingsSvc()
	svc := &reloadSvc{service: fake, list: append([]app.Setting(nil), fake.configs...)}
	h := newHarness(t, fake, append([]harnessOpt{func(e *env) { e.svc = svc }}, opts...)...)
	h.openSettings()
	return h, svc
}

func mustShow(t *testing.T, h *harness, want ...string) {
	t.Helper()
	v := h.view()
	for _, w := range want {
		if !strings.Contains(v, w) {
			t.Errorf("the screen lacks %q:\n%s", w, v)
		}
	}
}

// The class each row announces is the one the configuration gives its key (ui.md section 6).
func TestSettingRowsAnnounceTheClassOfTheirKey(t *testing.T) {
	classes := map[applyClass]config.ReloadClass{applyLive: config.ReloadLive, applyIdle: config.ReloadIdle, applyRestart: config.ReloadRestart}
	for _, r := range settingRows() {
		if r.kind == kindCache || r.kind == kindReload {
			continue
		}
		if want, _ := config.ReloadClassFor(r.key); classes[r.when] != want {
			t.Errorf("%s: class %d in the schema, row says %d", r.key, want, classes[r.when])
		}
	}
}

func TestASavedSettingSaysWhenItApplies(t *testing.T) {
	for _, c := range []struct {
		key   string
		downs int
		res   app.ReloadResult
		want  []string
	}{
		{"download.concurrency", 1, app.ReloadResult{Pending: []string{"download.concurrency"}},
			[]string{"4 (pending)", "applies when the queue is empty · in use: 2"}},
		{"download.concurrency", 1, app.ReloadResult{Applied: []string{"download.concurrency"}}, []string{"applied"}},
		{"download.dir", 0, app.ReloadResult{NeedsRestart: []string{"download.dir"}},
			[]string{"4 (pending)", "applies on next start · in use: -"}},
	} {
		h, svc := reloadHarness(t)
		svc.result = c.res
		svc.onReload = func([]app.Setting) {
			svc.set(c.key, func(s *app.Setting) {
				if len(c.res.Applied) > 0 {
					s.Value = 4
				} else {
					s.Pending = true
				}
			})
		}
		for range c.downs {
			h.keys("down")
		}
		h.keys("enter", "ctrl+u")
		h.typeText("4")
		h.keys("enter")
		mustShow(t, h, c.want...)
		if len(c.res.Applied) == 0 { // editing again starts from what was saved, not from the value in use
			h.keys("enter")
			if got := h.m.top().(settingsScreen).edit.in.Value(); got != "4" {
				t.Errorf("%s: the editor starts at %q, want the saved 4", c.key, got)
			}
		}
	}
}

func TestAPendingValueClearsOnceTheQueueEmpties(t *testing.T) {
	h, svc := reloadHarness(t, func(e *env) {
		e.after = func(_ time.Duration, msg tea.Msg) tea.Cmd {
			if _, ok := msg.(settingsRefreshMsg); !ok {
				return nil
			}
			return func() tea.Msg { return msg }
		}
	})
	svc.result = app.ReloadResult{Pending: []string{"download.concurrency"}}
	svc.onReload = func([]app.Setting) { svc.set("download.concurrency", func(s *app.Setting) { s.Pending = true }) }
	h.keys("down", "enter", "ctrl+u")
	h.typeText("4")
	h.keys("enter")
	svc.set("download.concurrency", func(s *app.Setting) { s.Value, s.Pending = 4, false }) // the service applied it
	h.job("1", string(app.StateDone))
	if v := h.view(); strings.Contains(v, "pending") || !strings.Contains(v, "4") || len(h.m.saved) != 0 {
		t.Fatalf("the idle value is in use now (saved %v):\n%s", h.m.saved, v)
	}
}

func TestReloadConfigurationShowsEachClass(t *testing.T) {
	h, svc := reloadHarness(t)
	svc.result = app.ReloadResult{
		Applied: []string{"interface.page_size"}, Pending: []string{"download.concurrency"},
		NeedsRestart: []string{"api.timeout"}, Overridden: []string{"interface.color"},
	}
	svc.onReload = func([]app.Setting) { svc.set("interface.page_size", func(s *app.Setting) { s.Value = 25 }) }
	h.keys("r")
	mustShow(t, h, "Configuration reloaded", "Applied", "interface.page_size", "Applies when the queue is empty",
		"download.concurrency", "Applies on next start", "api.timeout", "Set by the environment or a flag", "interface.color")
	if h.m.pageSize != 25 {
		t.Errorf("a live key applies at once: page size %d", h.m.pageSize)
	}
	h.keys("esc", "G", "enter") // the row does the same as r
	mustShow(t, h, "Configuration reloaded")
}

func TestAFailedReloadShowsTheErrorAndItsHint(t *testing.T) {
	h, svc := reloadHarness(t)
	svc.err = &app.Error{Code: app.CodeInvalidConfig, Message: "refused", Args: map[string]any{"key": "api.timeout", "value": "bad", "source": "file"}}
	h.keys("r")
	mustShow(t, h, "Configuration not reloaded", "Invalid setting api.timeout=bad (from file).", `config reset api.timeout`, "[invalid_config]")
	if h.m.toast.kind != toastError || !strings.Contains(h.m.toast.text, "Invalid setting") {
		t.Errorf("toast %+v", h.m.toast)
	}
	if h.m.pageSize != 10 {
		t.Errorf("the old values stay: page size %d", h.m.pageSize)
	}
}

func TestAReloadedLanguageRedrawsTheScreen(t *testing.T) {
	bundle, err := i18n.Load(locales.FS)
	if err != nil {
		t.Fatal(err)
	}
	h, svc := reloadHarness(t, func(e *env) { e.translate = bundle.New })
	svc.result = app.ReloadResult{Applied: []string{"interface.language"}}
	svc.onReload = func([]app.Setting) { svc.set("interface.language", func(s *app.Setting) { s.Value = "pt_br" }) }
	h.keys("r")
	mustShow(t, h, "Configuração recarregada", "Aplicado")
	h.keys("esc")
	mustShow(t, h, "Recarregar configuração", "Downloads simultâneos")
}

// Review R-192 S1: the answer of a reload must not close what the person opened while it was in flight.
func TestAReloadThatAnswersLateKeepsWhatWasOpened(t *testing.T) {
	refused := &app.Error{Code: app.CodeInvalidConfig, Message: "refused", Args: map[string]any{"key": "api.timeout", "value": "bad", "source": "file"}}
	for _, c := range []struct {
		name  string
		open  []string
		err   error
		toast string
	}{
		{"a field", []string{"down", "enter", "ctrl+u", "5"}, nil, "Configuration reloaded"},
		{"a list", []string{"down", "down", "enter", "down"}, nil, "Configuration reloaded"},
		{"the cache question", []string{"G", "up", "enter"}, nil, "Configuration reloaded"},
		{"a field, and the file is refused", []string{"down", "enter", "ctrl+u", "5"}, refused, "Invalid setting"},
	} {
		h, svc := reloadHarness(t)
		svc.err = c.err
		answer := reloadCmd(h.m.env) // asked for, not answered yet
		h.keys(c.open...)
		before := h.m.top().(settingsScreen)
		h.send(answer())
		after := h.m.top().(settingsScreen)
		if after.report != nil || after.askCache != before.askCache || (after.edit == nil) != (before.edit == nil) {
			t.Errorf("%s: the answer replaced what was open (report %v, question %v, editor %v)", c.name, after.report, after.askCache, after.edit)
			continue
		}
		if e := after.edit; e != nil && (e.in.Value() != before.edit.in.Value() || e.enumAt != before.edit.enumAt) {
			t.Errorf("%s: the editor changed: %q, %d", c.name, e.in.Value(), e.enumAt)
		}
		if !strings.Contains(h.m.toast.text, c.toast) {
			t.Errorf("%s: toast %q, want %q", c.name, h.m.toast.text, c.toast)
		}
	}
}

// Review R-192 S2: a batch of jobs that end together reads the settings once, after the last one.
func TestJobsThatEndTogetherReadTheSettingsOnce(t *testing.T) {
	var timers []tea.Msg
	h, svc := reloadHarness(t, func(e *env) {
		e.after = func(_ time.Duration, msg tea.Msg) tea.Cmd {
			if _, ok := msg.(settingsRefreshMsg); ok {
				timers = append(timers, msg)
			}
			return nil
		}
	})
	svc.set("download.concurrency", func(s *app.Setting) { s.Pending = true })
	h.keys("r")
	h.keys("esc")
	for _, id := range []string{"1", "2", "3"} {
		h.job(id, string(app.StateDone))
	}
	read := svc.lists
	for _, msg := range timers[:len(timers)-1] {
		h.send(msg)
	}
	if svc.lists != read {
		t.Fatalf("%d reads before the last deadline", svc.lists-read)
	}
	h.send(timers[len(timers)-1])
	if len(timers) != 3 || svc.lists != read+1 {
		t.Errorf("%d timers, %d reads, want 3 and 1", len(timers), svc.lists-read)
	}
}
