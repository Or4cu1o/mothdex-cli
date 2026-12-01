package gui

import (
	"context"
	"testing"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
	"github.com/Or4cu1o/mothdex-cli/internal/config"
	"github.com/Or4cu1o/mothdex-cli/internal/i18n"
	"github.com/Or4cu1o/mothdex-cli/internal/ui/gui/guitest"
	"github.com/Or4cu1o/mothdex-cli/internal/ui/gui/input"
	"github.com/Or4cu1o/mothdex-cli/locales"
)

type sessionKey struct{}

// reloadSvc answers ReloadConfig with result or err, and onReload changes what ConfigList gives afterwards, the way
// the service publishes a new snapshot. A save changes nothing by itself.
type reloadSvc struct {
	*guitest.Fake
	list     []app.Setting
	result   app.ReloadResult
	err      error
	onReload func()
	sets     []string
	session  []any // the session value of the context of each reload
}

func (f *reloadSvc) ConfigList() ([]app.Setting, error) {
	return append([]app.Setting(nil), f.list...), nil
}

func (f *reloadSvc) ConfigSet(key, value string) error {
	f.sets = append(f.sets, key+"="+value)
	return nil
}

func (f *reloadSvc) ReloadConfig(ctx context.Context) (app.ReloadResult, error) {
	f.session = append(f.session, ctx.Value(sessionKey{}))
	if f.err == nil && f.onReload != nil {
		f.onReload()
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
	fake := settingsFixture()
	svc := &reloadSvc{Fake: fake, list: fake.Settings}
	h := started(t, fake, 1280, 720, append([]harnessOpt{func(o *Options) {
		o.Service, o.Context = svc, context.WithValue(context.Background(), sessionKey{}, "session")
	}}, opts...)...)
	openTile(t, h, tileSettings)
	return h, svc
}

func focusRow(t *testing.T, h *harness, id string) {
	t.Helper()
	for i := 0; i < 20 && h.m.settings.focus != id; i++ {
		h.press(input.Down)
	}
	if h.m.settings.focus != id {
		t.Fatalf("no row %q", id)
	}
}

// The class each row announces is the one the configuration gives its key (ui.md section 6).
func TestSettingRowsAnnounceTheClassOfTheirKey(t *testing.T) {
	classes := map[applyClass]config.ReloadClass{applyLive: config.ReloadLive, applyIdle: config.ReloadIdle, applyRestart: config.ReloadRestart}
	for _, r := range settingRows {
		if r.kind == kindCache || r.kind == kindReload || r.kind == kindInfo {
			continue
		}
		if want, _ := config.ReloadClassFor(r.id); classes[r.when] != want {
			t.Errorf("%s: class %d in the schema, row says %d", r.id, want, classes[r.when])
		}
	}
}

func TestAnIdleSettingSavedDuringADownloadShowsPending(t *testing.T) {
	h, svc := reloadHarness(t)
	svc.result = app.ReloadResult{Pending: []string{"download.concurrency"}}
	svc.onReload = func() { svc.set("download.concurrency", func(s *app.Setting) { s.Pending = true }) }
	h.send(JobMsg{Job: app.JobSnapshot{ID: "1", Title: "Game", State: app.StateQueued}})
	h.press(input.Right)
	h.mustHave("‹ 3 ›", "Pending · Applies when the queue is empty · in use: 2")
	h.press(input.Right) // the next change starts from what was saved
	if last := svc.sets[len(svc.sets)-1]; last != "download.concurrency=4" {
		t.Fatalf("sets %v", svc.sets)
	}
	svc.set("download.concurrency", func(s *app.Setting) { s.Value, s.Pending = 4, false }) // the service applied it
	h.send(JobMsg{Job: app.JobSnapshot{ID: "1", Title: "Game", State: app.StateDone}})
	h.advance(idleRecheck)
	h.mustHave("‹ 4 ›")
	h.mustNotMatch(`Pending`)
}

func TestReloadConfigurationShowsEachClassAndAppliesTheLiveKeys(t *testing.T) {
	h, svc := reloadHarness(t)
	svc.result = app.ReloadResult{
		Applied: []string{"gui.confirm_button"}, Pending: []string{"download.concurrency"},
		NeedsRestart: []string{"api.timeout"}, Overridden: []string{"download.dir"},
	}
	svc.onReload = func() {
		svc.set("gui.confirm_button", func(s *app.Setting) { s.Value = "east" })
		svc.set("download.prefer.size", func(s *app.Setting) { s.Value = "smallest" })
	}
	focusRow(t, h, "reload")
	h.press(input.Confirm)
	h.mustHave("Configuration reloaded", "Applied", "gui.confirm_button", "Applies when the queue is empty", "download.concurrency",
		"Applies on next start", "api.timeout", "Set by the environment or a flag (file value not used)", "download.dir")
	if !h.m.InputConfig().ConfirmEast || h.m.o.Prefer.Size != app.SizeSmallest {
		t.Errorf("live keys apply in the session: %+v, %q", h.m.InputConfig(), h.m.o.Prefer.Size)
	}
	if len(svc.session) != 1 || svc.session[0] != "session" {
		t.Errorf("the reload uses the session context: %v", svc.session)
	}
	h.press(input.Back)
	if h.m.settings.ed != nil {
		t.Error("B closes the result")
	}
}

func TestAFailedReloadOpensADialogWithTheHint(t *testing.T) {
	h, svc := reloadHarness(t)
	svc.err = &app.Error{Code: app.CodeInvalidConfig, Message: "refused", Args: map[string]any{"key": "api.timeout", "value": "bad", "source": "file"}}
	focusRow(t, h, "reload")
	h.press(input.Confirm)
	h.mustHave("Configuration not reloaded", "Invalid setting api.timeout=bad (from file).", "OK")
	h.mustMatch(`config reset`) // the hint, which wraps
	h.mustMatch(`^code: invalid_config · ref: [0-9A-Z]{6}$`)
	h.advance(dialogIgnore)
	h.press(input.Confirm)
	if h.m.overlay != overlayNone || h.m.screen != screenSettings {
		t.Errorf("OK returns to Settings: overlay %d, screen %d", h.m.overlay, h.m.screen)
	}
}

func TestAReloadedLanguageRedrawsTheScreen(t *testing.T) {
	bundle, err := i18n.Load(locales.FS)
	if err != nil {
		t.Fatal(err)
	}
	h, svc := reloadHarness(t, func(o *Options) {
		o.Translate = func(language string) (*i18n.Translator, bool) { return bundle.New(language), false }
	})
	svc.onReload = func() { svc.set("interface.language", func(s *app.Setting) { s.Value = "pt_br" }) }
	svc.result = app.ReloadResult{Applied: []string{"interface.language"}}
	focusRow(t, h, "reload")
	h.press(input.Confirm)
	h.mustHave("Configuração recarregada", "Aplicado")
	h.press(input.Back)
	h.mustHave("Recarregar configuração")
}
