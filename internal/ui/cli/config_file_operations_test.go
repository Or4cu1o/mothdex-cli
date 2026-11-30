package cli

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
	"github.com/Or4cu1o/mothdex-cli/internal/config"
	mlog "github.com/Or4cu1o/mothdex-cli/internal/log"
	"github.com/Or4cu1o/mothdex-cli/internal/update"
)

func TestFiveConfigFileOriginsKeepOperationAndPrivacy(t *testing.T) {
	for _, tc := range []struct{ name, operation string }{
		{"load read", "read"}, {"load parse", "parse"}, {"set read", "read"}, {"set parse", "parse"}, {"set write", "write"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			path := filepath.Join(home, "private-config.yaml")
			var cause error
			switch tc.name {
			case "load read":
				_, cause = config.Load(config.Options{File: path, ReadFile: func(string) ([]byte, error) { return nil, fs.ErrPermission }})
			case "load parse":
				_, cause = config.Load(config.Options{File: path, ReadFile: func(string) ([]byte, error) { return []byte("private-value: ["), nil }})
			case "set read":
				cause = config.Set(home, "interface.language", "en_us")
			case "set parse":
				if err := os.WriteFile(path, []byte("private-value: ["), 0600); err != nil {
					t.Fatal(err)
				}
				cause = config.Set(path, "interface.language", "en_us")
			case "set write":
				t.Chdir(home)
				cause = config.Set("", "interface.language", "en_us") // Empty destination fails the final atomic rename inside the private cwd.
			}
			if cause == nil {
				t.Fatal("expected file failure")
			}
			e := asAppError(app.ConfigError(cause))
			if e.Args["message_key"] != "errors.invalid_config.file_"+tc.operation+"_message" || e.Args["hint_key"] != "errors.invalid_config.file_"+tc.operation+"_hint" {
				t.Fatalf("wrong operation: %+v", e)
			}
			if _, ok := e.Args["detail"]; ok {
				t.Fatal("raw reason in Args.detail")
			}
			var console bytes.Buffer
			dir := filepath.Join(home, "logs")
			logger, closer, err := mlog.New(mlog.Options{Level: "debug", File: true, Console: true, Dir: dir, Stderr: &console, MaxSizeMB: 1, MaxFiles: 1})
			if err != nil {
				t.Fatal(err)
			}
			logger.Error("configuration failed", "cause", cause)
			if err := closer.Close(); err != nil {
				t.Fatal(err)
			}
			log, err := os.ReadFile(filepath.Join(dir, mlog.FileName)) //nolint:gosec // Private log fixture under t.TempDir.
			if err != nil {
				t.Fatal(err)
			}
			d, _ := helpDeps(t)
			var human bytes.Buffer
			d.Stderr = &human
			p := newPrinter(d, &Globals{}, d.Translator("pt_br"))
			p.renderError(e)
			for _, text := range []string{cause.Error(), string(log), console.String(), human.String(), p.envelope("config", nil, e).Error.Message} {
				for _, private := range []string{home, "private-config.yaml", "private-value"} {
					if strings.Contains(text, private) {
						t.Fatalf("private file data leaked: %q", text)
					}
				}
			}
			var ce *config.Error
			if !errors.As(cause, &ce) || ce.Err == nil {
				t.Fatal("lost underlying error")
			}
		})
	}
	// Missing config files are accepted by Load; the concrete error still preserves
	// errors.Is when a caller supplies a missing-file cause.
	e := &config.Error{Kind: config.KindUnreadable, FileOperation: config.FileRead, Reason: "cannot read the config file", Err: fs.ErrNotExist}
	if !errors.Is(app.ConfigError(e), fs.ErrNotExist) {
		t.Fatal("lost missing-file cause")
	}
}

func TestNewerConfigSchemaKeepsTheFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "private.yaml")
	original := []byte("version: 999\n")
	if err := os.WriteFile(file, original, 0600); err != nil {
		t.Fatal(err)
	}
	_, cause := config.Load(config.Options{File: file})
	e := asAppError(app.ConfigError(cause))
	for _, locale := range []string{"en_us", "pt_br", "es_es", "ru_ru"} {
		d, _ := helpDeps(t)
		var human bytes.Buffer
		d.Stderr = &human
		p := newPrinter(d, &Globals{}, d.Translator(locale))
		p.renderError(e)
		if e.Args["hint_key"] != "errors.invalid_config.newer_schema_hint" || !strings.Contains(human.String(), update.InstallCommand()) || strings.Contains(human.String(), "config reset") || strings.Contains(human.String(), "mothdex upgrade") || strings.Contains(human.String(), "{install_command}") {
			t.Fatal(human.String())
		}
	}
	after, err := os.ReadFile(file) //nolint:gosec // Private configuration fixture under t.TempDir.
	if err != nil || !bytes.Equal(after, original) {
		t.Fatal("unsupported config file changed")
	}
}
