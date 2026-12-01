package library

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Or4cu1o/mothdex-cli/internal/config"
)

// The folders ROCKNIX and muOS run scripts from (profiles.md section 2), each in a spelling muOS treats as the same.
var launcherSpellings = []string{
	"heroic", "Moonlight", "MPlayer",
	"scripts", "Script", "PORT", "External - Ports", "external_port", "Ex-Ter+Nal", "Apps", "a p p",
	"Ports_Scripts", "ports-scripts", "Win_dows",
}

func muosEnv(extra ...string) Env {
	files := map[string]string{"etc/os-release": "NAME=MustardOS\nID=muos\n"}
	for _, f := range extra {
		files[f] = ""
	}
	return testEnv(files)
}

func rocknixEnv() Env {
	return testEnv(map[string]string{"etc/os-release": "OS_NAME=\"ROCKNIX\"\n", "storage/roms/.keep": ""})
}

func TestDetectROCKNIXAndMuOS(t *testing.T) {
	tests := []struct {
		name               string
		env                Env
		id, root, launcher string
		bin, hook          string
	}{
		{"rocknix", rocknixEnv(), "rocknix", "/storage/roms", "/storage/roms/ports", "/storage/bin", RefreshHTTPGet},
		{"muos with both cards uses SD2", muosEnv("mnt/mmc/ROMS/.keep", "mnt/sdcard/ROMS/.keep"), "muos",
			"/mnt/sdcard/ROMS", "/mnt/sdcard/ROMS/Ports", "/mnt/mmc/MUOS/application/Mothdex", RefreshNone},
		{"muos with SD1 only", muosEnv("mnt/mmc/ROMS/.keep"), "muos",
			"/mnt/mmc/ROMS", "/mnt/mmc/ROMS/Ports", "/mnt/mmc/MUOS/application/Mothdex", RefreshNone},
		{"jelos is not rocknix", testEnv(map[string]string{"etc/os-release": "OS_NAME=\"JELOS\"\n", "storage/roms/.keep": ""}),
			GenericID, "/home/u/.local/state/mothdex/ROMs", "", "", ""},
		{"muos without a ROM folder", muosEnv(), GenericID, "/home/u/.local/state/mothdex/ROMs", "", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := detect(t, tt.env, Config{})
			p := info.Profile
			if info.ID != tt.id || info.RomRoot != tt.root || p.Launcher.Dir != tt.launcher || p.BinDir.Path != tt.bin {
				t.Fatalf("got %s root %q launcher %q bin %q; warnings %v", info.ID, info.RomRoot, p.Launcher.Dir, p.BinDir.Path, info.Warnings)
			}
			if tt.hook != "" && p.Hook.Kind != tt.hook {
				t.Fatalf("refresh %q, want %q", p.Hook.Kind, tt.hook)
			}
		})
	}
}

// profile show lists what to confirm with the folders of this system, not the templates of the profile.
func TestUnverifiedItemsShowResolvedPaths(t *testing.T) {
	info := detect(t, muosEnv("mnt/mmc/ROMS/.keep"), Config{})
	if want := "launcher: /mnt/mmc/ROMS/Ports"; !slices.Contains(info.Unverified, want) {
		t.Errorf("unverified %q, want %q", info.Unverified, want)
	}
}

func TestLauncherFoldersUnderEveryScannedRoot(t *testing.T) {
	envs := map[string]Env{"rocknix": rocknixEnv(), "muos": muosEnv("mnt/mmc/ROMS/.keep")}
	wantRoots := map[string]string{
		"rocknix": "/storage/roms /storage/games-internal/roms /storage/games-external/roms",
		"muos":    "/mnt/mmc/ROMS /mnt/usb/ROMS /mnt/sdcard/ROMS /mnt/union/ROMS",
	}
	for id, env := range envs {
		p := detect(t, env, Config{}).Profile
		if got := strings.Join(p.ScannedRoots(), " "); got != wantRoots[id] {
			t.Fatalf("%s: scanned roots %q, want %q", id, got, wantRoots[id])
		}
		for _, root := range p.ScannedRoots() {
			for _, name := range launcherSpellings {
				for _, path := range []string{root + "/" + name, root + "/" + name + "/sub"} {
					if !p.IsLauncherPath(path) {
						t.Errorf("%s: %q must be a launcher path", id, path)
					}
				}
			}
			for _, name := range []string{"apps2", "snes", "portmaster", "myapps", "externals"} {
				if p.IsLauncherPath(root + "/" + name) {
					t.Errorf("%s: %q must be allowed", id, root+"/"+name)
				}
			}
			if p.IsLauncherPath(root) || p.IsLauncherPath(root+"/snes/apps") {
				t.Errorf("%s: only a folder directly under %q is a launcher folder", id, root)
			}
		}
	}
}

// A profile.rom_root of the user's is a scanned root too: the list applies under it in every spelling.
func TestLauncherFoldersUnderTheUsersROMRoot(t *testing.T) {
	for id, env := range map[string]Env{"rocknix": rocknixEnv(), "muos": muosEnv("mnt/mmc/ROMS/.keep")} {
		info := detect(t, env, Config{ROMRoot: "/media/x"})
		if info.RomRoot != "/media/x" {
			t.Fatalf("%s: root %q", id, info.RomRoot)
		}
		own := info.Profile.ScannedRoots()[0]
		for _, path := range []string{"/media/x/Apps", "/media/x/Ports", "/media/x/External - Ports", "/media/x/external-ports", "/media/x/external-ports/sub", own + "/apps"} {
			if !info.Profile.IsLauncherPath(path) {
				t.Errorf("%s: %s must be a launcher path", id, path)
			}
		}
		if info.Profile.IsLauncherPath("/media/x/apps2") {
			t.Errorf("%s: a near name must pass", id)
		}
	}
}

func TestEveryEmbeddedProfileAppliesTheList(t *testing.T) {
	for _, p := range loadEmbedded(t) {
		p.ownRoot = "/roms"
		for _, name := range launcherSpellings {
			if !p.IsLauncherPath("/roms/" + name) {
				t.Errorf("%s: /roms/%s must be a launcher path", p.ID, name)
			}
		}
	}
}

func TestLoaderRejectsNormalizedLauncherFolders(t *testing.T) {
	for _, name := range launcherSpellings {
		doc := strings.Replace(validBase, "nes: nes", "nes: '"+name+"'", 1)
		if _, _, err := Load([]byte(doc), LoadOptions{}); !errors.Is(err, ErrInvalidProfile) {
			t.Errorf("folder %q must be rejected, got %v", name, err)
		}
		if config.ValidateFolderName(name) == nil {
			t.Errorf("a profile.folders override %q must be rejected", name)
		}
	}
	// the profile's own launcher folder name, compared the same way
	doc := strings.Replace(strings.Replace(validBase, "dir: /roms/ports", "dir: /roms/My-Launchers", 1), "nes: nes", "nes: my_launchers", 1)
	if _, _, err := Load([]byte(doc), LoadOptions{}); !errors.Is(err, ErrInvalidProfile) {
		t.Errorf("the launcher dir name must be rejected, got %v", err)
	}
	if _, _, err := Load([]byte(strings.Replace(validBase, "nes: nes", "nes: apps2", 1)), LoadOptions{}); err != nil {
		t.Errorf("a near name must load: %v", err)
	}
	for name, value := range map[string]string{"relative": "[roms]", "empty": "['']", "unknown variable": "['${WHERE}/roms']", "match without a path probe": "['${MATCH}']"} {
		doc := strings.Replace(validBase, "folders:", "scanned_roots: "+value+", folders:", 1)
		if _, _, err := Load([]byte(doc), LoadOptions{}); !errors.Is(err, ErrInvalidProfile) {
			t.Errorf("scanned_roots %s must be rejected, got %v", name, err)
		}
	}
}

// A profile or a user override that sets scanned_roots without roms.root still has the root checked.
func TestTheROMRootIsAlwaysScanned(t *testing.T) {
	doc := strings.Replace(validBase, "folders:", "scanned_roots: [/other/roms], folders:", 1)
	p, _, err := Load([]byte(doc), LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, cfg := range []Config{{ID: "test"}, {ID: "test", ROMRoot: "/override"}} {
		info := Detect(testEnv(map[string]string{"roms/.keep": ""}), []Profile{p}, cfg)
		for _, path := range []string{"/roms/apps", "/other/roms/apps"} {
			if !info.Profile.IsLauncherPath(path) {
				t.Errorf("%+v: %s must be a launcher path", cfg, path)
			}
		}
	}
	// the same check applies to profile.rom_root itself
	info := Detect(testEnv(map[string]string{"roms/.keep": ""}), []Profile{p}, Config{ID: "test", ROMRoot: "/other/roms/External-Ports"})
	if info.RomRoot != "/roms" {
		t.Errorf("a rom_root inside a launcher folder of a scanned root must be ignored, got %q", info.RomRoot)
	}
}
