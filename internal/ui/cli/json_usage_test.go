package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
	"github.com/Or4cu1o/mothdex-cli/internal/config"
)

func TestMissingUsageKeyHasReadableFallback(t *testing.T) {
	e := usageKey("logs", "missing_future_key", nil)
	if e.Message != "invalid command options" {
		t.Fatalf("message %q", e.Message)
	}
}

func TestLogsJSONUsageRemainsEnglish(t *testing.T) {
	d, _ := helpDeps(t)
	logFixture(t, &d)
	var out, stderr bytes.Buffer
	d.Stdout, d.Stderr = &out, &stderr
	code := Execute(context.Background(), d, []string{"--lang", "pt_br", "logs", "last", "--tail", "-1", "--json"})
	var e envelope
	if err := json.Unmarshal(out.Bytes(), &e); err != nil {
		t.Fatal(err)
	}
	if code != 2 || e.Error == nil || !strings.Contains(e.Error.Message, "--tail must be") || !strings.Contains(stderr.String(), "--tail deve estar") {
		t.Fatalf("exit=%d out=%s stderr=%s", code, out.String(), stderr.String())
	}
}

func TestSessionUsageHasStableMessage(t *testing.T) {
	for _, key := range []string{"ui.shell.flag_startup_only", "ui.tui.needs_terminal"} {
		d, _ := helpDeps(t)
		p := newPrinter(d, &Globals{}, d.Translator("pt_br"))
		e := usageDetail("tui", key, map[string]any{"flag": "--config"})
		english := p.envelope("tui", nil, e).Error.Message
		localized := p.localizedMessage(e, errorArgs(e))
		if strings.Contains(english, "não") || strings.Contains(english, "precisa") || english == localized || strings.Contains(english, "ui.") {
			t.Fatalf("English=%q localized=%q", english, localized)
		}
	}
}

func TestConfigurationErrorsHaveSpecificGuidance(t *testing.T) {
	for _, fileFailure := range []bool{false, true} {
		d, _ := helpDeps(t)
		var out bytes.Buffer
		d.Stderr = &out
		p := newPrinter(d, &Globals{}, d.Translator("pt_br"))
		var cause error
		if fileFailure {
			_, cause = config.Load(config.Options{File: "fixture.yaml", ReadFile: func(string) ([]byte, error) { return []byte("bad: ["), nil }})
		} else {
			cause = config.Set(filepath.Join(t.TempDir(), "config.yaml"), "unknown.setting", "x")
		}
		if cause == nil {
			t.Fatal("expected invalid config fixture")
		}
		e := asAppError(app.ConfigError(cause))
		p.renderError(e)
		english := p.envelope("config", nil, e).Error.Message
		if fileFailure {
			if !strings.Contains(out.String(), "arquivo de configuração") || strings.Contains(out.String(), "config reset") || strings.Contains(english, "setting =") {
				t.Fatal(out.String(), english)
			}
		} else if !strings.Contains(out.String(), "Configuração desconhecida: unknown.setting") || strings.Contains(english, "Configuração") {
			t.Fatal(out.String(), english)
		}
	}
}
