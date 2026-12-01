package compose

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
	"github.com/Or4cu1o/mothdex-cli/internal/config"
	"github.com/Or4cu1o/mothdex-cli/profiles"
)

func TestReloadRetainsStartupSelectorFlags(t *testing.T) {
	for _, tc := range []struct {
		name, key, body string
		options         Options
		raw             string
	}{
		{"language", "interface.language", "interface:\n  language: es_es\n", Options{Lang: "pt_br"}, "pt_br"},
		{"no color", "interface.color", "interface:\n  color: always\n", Options{NoColor: true}, "never"},
		{"profile", "profile.id", "profile:\n  id: batocera\n", Options{Profile: "generic"}, "generic"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			isolated(t)
			file := writeConfig(t, "")
			options := tc.options
			options.ConfigFile = file
			session, err := Open(context.Background(), options)
			if err != nil {
				t.Fatal(err)
			}
			defer session.Close()
			if err := os.WriteFile(file, []byte(tc.body), 0o600); err != nil {
				t.Fatal(err)
			}
			result, err := session.Svc.ReloadConfig(context.Background())
			if err != nil || !slices.Contains(result.Overridden, tc.key) || len(result.Applied)+len(result.NeedsRestart)+len(result.Pending) != 0 {
				t.Fatalf("%+v %v", result, err)
			}
			list, err := session.Svc.ConfigList()
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, value := range list {
				if value.Key == tc.key {
					found = true
					if value.Value != tc.raw || value.Source != config.SourceFlag || value.Pending {
						t.Fatalf("%+v", value)
					}
				}
			}
			if !found {
				t.Fatal("missing flag setting")
			}
			if tc.options.Lang != "" && session.T.Locale() != "pt_br" {
				t.Fatal("language changed")
			}
			if tc.options.NoColor && (!session.NoColor || session.Color != "never") {
				t.Fatal("color changed")
			}
			if tc.options.Profile != "" && session.Svc.ActiveProfile().ID != "generic" {
				t.Fatal("profile changed")
			}
		})
	}
}

func TestReloadPreservesPermissiveSelectorsAndValidatesFile(t *testing.T) {
	for _, tc := range []struct {
		name     string
		options  Options
		key, raw string
	}{
		{"POSIX language", Options{Lang: "pt-BR.UTF-8"}, "interface.language", "pt-BR.UTF-8"},
		{"arbitrary language", Options{Lang: "unusable language"}, "interface.language", "unusable language"},
		{"custom profile", Options{Profile: "custom-reload"}, "profile.id", "custom-reload"},
		{"unknown profile", Options{Profile: "unknown-reload"}, "profile.id", "unknown-reload"},
		{"auto profile", Options{Profile: "auto"}, "profile.id", "auto"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			isolated(t)
			file := writeConfig(t, "profile:\n  id: generic\n")
			options := tc.options
			options.ConfigFile = file
			if tc.name == "custom profile" {
				body, err := profiles.FS.ReadFile("generic.yaml")
				if err != nil {
					t.Fatal(err)
				}
				dir := filepath.Join(filepath.Dir(file), "profiles")
				if err := os.Mkdir(dir, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "custom-reload.yaml"), []byte(strings.Replace(strings.Replace(string(body), "id: generic", "id: custom-reload", 1), "roms:\n", "roms:\n  root: ${HOME}\n", 1)), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			session, err := Open(context.Background(), options)
			if err != nil {
				t.Fatal(err)
			}
			defer session.Close()
			result, err := session.Svc.ReloadConfig(context.Background())
			if err != nil {
				t.Fatalf("%+v %v", result, err)
			}
			value, err := session.Svc.ConfigGet(tc.key)
			if err != nil || value.Value != tc.raw || value.Source != config.SourceFlag {
				t.Fatalf("%+v %v", value, err)
			}
			if tc.name == "POSIX language" && session.T.Locale() != "pt_br" {
				t.Fatal(session.T.Locale())
			}
			if tc.name == "arbitrary language" && session.T.Locale() != "en_us" {
				t.Fatal(session.T.Locale())
			}
			if tc.name == "custom profile" && session.Svc.ActiveProfile().ID != "custom-reload" {
				t.Fatal(session.Svc.ActiveProfile())
			}
			if tc.name == "auto profile" && session.Svc.ActiveProfile().Source != "config" {
				t.Fatalf("--profile auto changed existing selection: %+v", session.Svc.ActiveProfile())
			}
			if tc.options.Lang != "" {
				if err := os.WriteFile(file, []byte("interface:\n  language: invalid!\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				if _, err := session.Svc.ReloadConfig(context.Background()); errCode(err) != app.CodeInvalidConfig {
					t.Fatalf("masked invalid file: %v", err)
				}
			}
		})
	}
}
