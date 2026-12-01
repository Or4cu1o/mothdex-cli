package tui

import (
	"context"
	"strings"
	"testing"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
)

type saveOnlySettings struct {
	service
	running            bool
	saved              bool
	calls              []string
	saveErr, reloadErr error
}

func (f *saveOnlySettings) ConfigList() ([]app.Setting, error) {
	return []app.Setting{{Key: "download.boxart", Value: f.running, Source: "file"}}, nil
}
func (f *saveOnlySettings) ConfigSet(string, string) error {
	f.calls = append(f.calls, "set")
	if f.saveErr != nil {
		return f.saveErr
	}
	f.saved = false
	return nil
}
func (f *saveOnlySettings) ConfigReset(string) error {
	f.calls = append(f.calls, "reset")
	if f.saveErr != nil {
		return f.saveErr
	}
	f.saved = false
	return nil
}
func (f *saveOnlySettings) ReloadConfig(context.Context) (app.ReloadResult, error) {
	f.calls = append(f.calls, "reload")
	if f.reloadErr == nil {
		f.running = f.saved
	}
	return app.ReloadResult{}, f.reloadErr
}

func TestSettingsSaveThenReload(t *testing.T) {
	for _, reset := range []bool{false, true} {
		for _, failure := range []string{"", "save", "reload"} {
			t.Run(map[bool]string{false: "set", true: "reset"}[reset]+"/"+failure, func(t *testing.T) {
				err := &app.Error{Code: app.CodeInvalidConfig, Message: "reload refused", Args: map[string]any{"key": "api.timeout", "value": "bad", "source": "file"}}
				fake := settingsSvc()
				svc := &saveOnlySettings{service: fake, running: true}
				h := newHarness(t, fake, func(e *env) { e.svc = svc })
				h.openSettings()
				if failure == "save" {
					svc.saveErr = err
				}
				if failure == "reload" {
					svc.reloadErr = err
				}
				h.send(setCmd(h.m.env, "download.boxart", "false", reset)())
				wantCalls := map[bool]string{false: "set", true: "reset"}[reset]
				if failure != "save" {
					wantCalls += ",reload"
				}
				if got := strings.Join(svc.calls, ","); got != wantCalls {
					t.Fatalf("calls %s, want %s", got, wantCalls)
				}
				switch failure {
				case "":
					if svc.running || h.m.boxart {
						t.Fatal("saved live value did not reach Settings")
					}
				case "reload":
					if !svc.running || svc.saved || !strings.Contains(h.view(), "Saved, but configuration reload failed:") || !strings.Contains(h.view(), "Invalid setting") {
						t.Fatalf("saved/reload failure not shown truthfully: %s", h.view())
					}
				}
			})
		}
	}
}
