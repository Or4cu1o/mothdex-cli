package cli_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
	"github.com/Or4cu1o/mothdex-cli/internal/i18n"
	"github.com/Or4cu1o/mothdex-cli/internal/ui/cli"
	"github.com/Or4cu1o/mothdex-cli/locales"
)

type saveOnlyConfig struct {
	cli.Service
	value              int
	saved              int
	reloads            int
	fresh              bool
	saveErr, reloadErr error
}

func (f *saveOnlyConfig) ConfigSet(string, string) error {
	if f.saveErr == nil {
		f.saved = 33
	}
	return f.saveErr
}
func (f *saveOnlyConfig) ConfigReset(string) error {
	if f.saveErr == nil {
		f.saved = 10
	}
	return f.saveErr
}
func (f *saveOnlyConfig) ConfigGet(string) (app.Setting, error) {
	value := f.value
	if f.fresh {
		value = f.saved
	}
	return app.Setting{Key: "interface.page_size", Value: value, Source: "file"}, nil
}
func (f *saveOnlyConfig) ConfigList() ([]app.Setting, error) {
	value, _ := f.ConfigGet("")
	return []app.Setting{value}, nil
}
func (f *saveOnlyConfig) ReloadConfig(context.Context) (app.ReloadResult, error) {
	f.reloads++
	if f.reloadErr == nil {
		f.value = f.saved
	}
	return app.ReloadResult{}, f.reloadErr
}

func TestShellConfigSavesReloadAndKeepErrorsDistinct(t *testing.T) {
	for _, shell := range []bool{true, false} {
		for _, reset := range []bool{false, true} {
			for _, failure := range []string{"", "save", "reload"} {
				if !shell && failure != "" {
					continue
				}
				t.Run(map[bool]string{true: "shell/", false: "one-shot/"}[shell]+map[bool]string{false: "set", true: "reset"}[reset]+"/"+failure, func(t *testing.T) {
					rig := &shellRig{}
					svc := &saveOnlyConfig{Service: &fake{}, value: 20, saved: 20, fresh: !shell}
					// Use the same dependencies and translator as the normal Shell runner rig.
					bundle, loadErr := i18n.Load(locales.FS)
					if loadErr != nil {
						t.Fatal(loadErr)
					}
					tr := bundle.New("en_us")
					deps := cli.Deps{Stdout: &rig.out, Stderr: &rig.err, Stdin: strings.NewReader(""), Getenv: func(string) string { return "" }, IsTerminal: func(any) bool { return false }, Width: func() int { return 80 }, Translator: func(string) *i18n.Translator { return tr }}
					session := &cli.Session{Svc: svc, T: tr, PageSize: 10, Color: "never"}
					deps.Open = func(context.Context, cli.Globals) (*cli.Session, error) { return session, nil }
					rig.r = cli.NewRunner(deps, session, false)
					run := func(args []string) int {
						if shell {
							return rig.r.Run(context.Background(), args)
						}
						return cli.Execute(context.Background(), deps, args)
					}
					err := &app.Error{Code: app.CodeInvalidConfig, Message: "reload refused", Args: map[string]any{"key": "api.timeout", "value": "bad", "source": "file"}}
					if failure == "save" {
						svc.saveErr = err
					}
					if failure == "reload" {
						svc.reloadErr = err
					}
					args := []string{"config", "set", "interface.page_size", "33"}
					want := 33
					if reset {
						args = []string{"config", "reset", "interface.page_size"}
						want = 10
					}
					exit := run(args)
					if failure == "save" {
						if exit != 2 || svc.reloads != 0 {
							t.Fatalf("save failure: exit %d, reloads %d", exit, svc.reloads)
						}
					} else if svc.reloads != map[bool]int{true: 1, false: 0}[shell] {
						t.Fatalf("reloads %d", svc.reloads)
					}
					switch failure {
					case "":
						got, _ := svc.ConfigGet("")
						if exit != 0 || got.Value != want {
							t.Fatalf("exit %d value %d", exit, svc.value)
						}
						rig.out.Reset()
						if run([]string{"config", "get", "interface.page_size"}) != 0 || !strings.Contains(rig.out.String(), fmt.Sprint(want)) {
							t.Fatal(rig.out.String())
						}
					case "reload":
						if exit != 2 || svc.value != 20 || svc.saved != want || !strings.Contains(rig.err.String(), "Saved, but configuration reload failed:") || !strings.Contains(rig.err.String(), "Invalid setting") {
							t.Fatalf("saved error: %s", rig.err.String())
						}
					}
				})
			}
		}
	}
}
