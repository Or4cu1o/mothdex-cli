package proxy

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Or4cu1o/mothdex-cli/internal/library"
)

func codeOf(err error) Code {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func TestConfinerResolve(t *testing.T) {
	base, _ := filepath.EvalSymlinks(t.TempDir())
	root := filepath.Join(base, "roms")
	sibling := filepath.Join(base, "roms-old")
	outsideDir := filepath.Join(base, "elsewhere")
	for _, d := range []string{root, sibling, outsideDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	rfs, err := OpenRootFS(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rfs.Close() })
	isLauncher := func(p string) bool { return strings.Contains(filepath.ToSlash(p), "/ports") }
	c := &Confiner{FS: rfs, IsLauncher: isLauncher}

	ok := map[string]string{root: ".", filepath.Join(root, "snes"): "snes", filepath.Join(root, "a", "b"): "a/b"}
	for dest, want := range ok {
		if got, err := c.Resolve(dest); err != nil || got != want {
			t.Errorf("%s: got %q, %v, want %q", dest, got, err, want)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "a", "b")); err == nil {
		t.Error("Resolve must not create the directory: that happens with the staging file")
	}

	bad := map[string]Code{
		sibling:                           CodePathRejected, // string prefix trap
		filepath.Join(root, "..", "x"):    CodePathRejected,
		base:                              CodePathRejected,
		filepath.Join(root, "ports"):      CodePathRejected,
		filepath.Join(root, "ports", "x"): CodePathRejected,
		"":                                CodePathRejected,
	}
	for dest, want := range bad {
		if _, err := c.Resolve(dest); codeOf(err) != want {
			t.Errorf("%q: want %s, got %v", dest, want, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "ports")); err == nil {
		t.Error("a refused destination must not be created")
	}
	lift := &Confiner{FS: rfs, IsLauncher: isLauncher, AllowExecutable: true}
	if _, err := lift.Resolve(filepath.Join(root, "ports")); err != nil {
		t.Errorf("--allow-executable lifts the launcher refusal: %v", err)
	}
}

func TestConfinerRefusesALinkOutsideTheRoot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory symlinks need privileges on Windows; junctions are covered by realfs tests")
	}
	base, _ := filepath.EvalSymlinks(t.TempDir())
	root, target := filepath.Join(base, "roms"), filepath.Join(base, "victim")
	for _, d := range []string{root, target} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(target, filepath.Join(root, "snes")); err != nil {
		t.Fatal(err)
	}
	rfs, _ := OpenRootFS(root)
	t.Cleanup(func() { _ = rfs.Close() })
	c := &Confiner{FS: rfs}
	for _, dest := range []string{filepath.Join(root, "snes"), filepath.Join(root, "snes", "sub")} {
		if _, err := c.Resolve(dest); codeOf(err) != CodePathRejected {
			t.Errorf("%s: want path_rejected, got %v", dest, err)
		}
	}
	if entries, _ := os.ReadDir(target); len(entries) != 0 {
		t.Fatal("nothing may be created behind the link")
	}
	// -o with the real path makes it the root: allowed.
	real, _ := OpenRootFS(target)
	t.Cleanup(func() { _ = real.Close() })
	if _, err := (&Confiner{FS: real}).Resolve(target); err != nil {
		t.Fatalf("the real path as -o must work: %v", err)
	}
}

// A link must not hide a launcher folder (Sentinela M1): the real Profile.IsLauncherPath is
// lexical, so the Confiner checks the resolved location in the root's own spelling too.
func TestConfinerSeesLaunchersThroughLinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory symlinks need privileges on Windows")
	}
	base, _ := filepath.EvalSymlinks(t.TempDir())
	real := filepath.Join(base, "storage", "roms")
	for _, d := range []string{filepath.Join(real, "ports"), filepath.Join(real, "snes")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	// /roms is a link to /storage/roms, as on EmuELEC; the profile speaks of /roms.
	viaLink := filepath.Join(base, "roms")
	if err := os.Symlink(real, viaLink); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(real, "ports"), filepath.Join(real, "psx")); err != nil { // psx -> ports
		t.Fatal(err)
	}
	prof := library.Profile{Launcher: library.Launcher{Kind: "sh", Dir: filepath.Join(viaLink, "ports")}}
	for name, root := range map[string]string{"root as a real path": real, "root behind a linked parent": viaLink} {
		rfs, err := OpenRootFS(root)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = rfs.Close() })
		c := &Confiner{FS: rfs, IsLauncher: prof.IsLauncherPath, LauncherPaths: []string{prof.Launcher.Dir}}
		if _, err := c.Resolve(filepath.Join(root, "snes")); err != nil {
			t.Errorf("%s: a normal folder must pass: %v", name, err)
		}
		for _, dest := range []string{filepath.Join(root, "ports"), filepath.Join(root, "psx"), filepath.Join(root, "psx", "sub")} {
			if _, err := c.Resolve(dest); codeOf(err) != CodePathRejected {
				t.Errorf("%s: %s must be refused as a launcher location, got %v", name, dest, err)
			}
		}
	}
}

// A link into a launcher folder of any scanned root is refused in every spelling, also when that root is itself
// reached through a link (profiles.md section 2).
func TestConfinerRefusesLauncherSpellingsUnderScannedRoots(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory symlinks need privileges on Windows")
	}
	base, _ := filepath.EvalSymlinks(t.TempDir())
	root, card := filepath.Join(base, "mmc"), filepath.Join(base, "card")
	linkedCard := filepath.Join(base, "sdcard") // the scanned root, a link to the card
	names := []string{"External-Ports", "A P P S", "Heroic", "m_player"}
	for _, d := range []string{filepath.Join(root, "snes"), filepath.Join(card, "apps2")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(card, linkedCard); err != nil {
		t.Fatal(err)
	}
	for i, name := range names {
		for j, parent := range []string{root, card} {
			if err := os.MkdirAll(filepath.Join(parent, name), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(parent, name), filepath.Join(base, fmt.Sprintf("link-%d-%d", i, j))); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := os.Symlink(filepath.Join(card, "apps2"), filepath.Join(base, "near")); err != nil {
		t.Fatal(err)
	}
	prof, _, err := library.Load([]byte("schema: 1\nid: test\nname: Test\nos: linux\nroms: { root: "+root+
		", layout: per_system, scanned_roots: ["+linkedCard+"] }\n"), library.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	info := library.Detect(library.Env{FS: os.DirFS(base), GOOS: "linux"}, []library.Profile{prof}, library.Config{ID: "test"})
	rfs, err := OpenRootFS(base)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rfs.Close() })
	c := &Confiner{FS: rfs, IsLauncher: info.Profile.IsLauncherPath, ScannedRoots: info.Profile.ScannedRoots()}
	for i := range names {
		for j := range 2 {
			dest := filepath.Join(base, fmt.Sprintf("link-%d-%d", i, j))
			if _, err := c.Resolve(dest); codeOf(err) != CodePathRejected {
				t.Errorf("%s (to %s) must be refused, got %v", dest, names[i], err)
			}
		}
	}
	if _, err := c.Resolve(filepath.Join(base, "near")); err != nil {
		t.Errorf("a near name must pass: %v", err)
	}
}
