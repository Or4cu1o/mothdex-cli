package cli

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
	"github.com/Or4cu1o/mothdex-cli/internal/i18n"
	"github.com/Or4cu1o/mothdex-cli/locales"
)

func TestUsageDetailLocalized(t *testing.T) {
	for _, tc := range []struct {
		args         []string
		want, absent string
	}{
		{[]string{"gui"}, "não está instalado", "is missing"},
		{[]string{"download", "1", "--link", "2", "--prefer", "lang=Pt"}, "não podem ser usados juntos", "cannot be used together"},
		{[]string{"download", "1", "--prefer", "size=tiny"}, "aceita apenas", "takes exactly"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			d, _ := helpDeps(t)
			var out bytes.Buffer
			d.Stdout, d.Stderr = &out, &out
			d.Open = func(context.Context, Globals) (*Session, error) { return &Session{T: d.Translator("pt_br")}, nil }
			d.Executable = func() (string, error) { return filepath.Join(t.TempDir(), "mothdex"), nil }
			if code := Execute(context.Background(), d, append([]string{"--lang", "pt_br"}, tc.args...)); code != 2 {
				t.Fatalf("exit %d: %s", code, out.String())
			}
			if !strings.Contains(out.String(), tc.want) || strings.Contains(out.String(), tc.absent) {
				t.Fatal(out.String())
			}
		})
	}
}

func TestJSONKindErrorHasHumanEnglishMessage(t *testing.T) {
	b, err := i18n.Load(locales.FS)
	if err != nil {
		t.Fatal(err)
	}
	p := newPrinter(Deps{}, &Globals{}, b.New("pt_br"))
	e := p.envelope("search", nil, &app.Error{Code: app.CodeNetwork, Message: "network", Retryable: true})
	if e.Error.Message != "Cannot reach the Mothdex server." || e.Error.Code != "network" || !e.Error.Retryable {
		t.Fatalf("%+v", e.Error)
	}
}

func TestConfigHelpPrivacyAfterTable(t *testing.T) {
	b, err := i18n.Load(locales.FS)
	if err != nil {
		t.Fatal(err)
	}
	for _, locale := range []string{"en_us", "pt_br"} {
		tr := b.New(locale)
		help := configHelp(tr)
		privacy := "Automatic update checks"
		if locale == "pt_br" {
			privacy = "As verificações de atualização"
		}
		start := strings.Index(help, privacy)
		last := strings.Index(help, "profile.folders.")
		if start < last || !strings.Contains(help[last:start], "\n\n") {
			t.Fatalf("privacy interrupts table: %s", help)
		}
	}
}
