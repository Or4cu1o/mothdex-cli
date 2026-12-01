package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const committedIcon = "../../" + iconPath

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // Test paths.
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func committedImages(t *testing.T) []iconImage {
	t.Helper()
	images, err := parseICO(readFile(t, committedIcon))
	if err != nil {
		t.Fatal(err)
	}
	return images
}

func TestTheCommittedIconMatchesItsPinAndSource(t *testing.T) {
	if sum := sha256.Sum256(readFile(t, committedIcon)); hex.EncodeToString(sum[:]) != iconSHA256 {
		t.Errorf("%s: sha256 %x, pinned %s", iconPath, sum, iconSHA256)
	}
	images := committedImages(t)
	if len(images) != 4 {
		t.Fatalf("%d images, want 16, 32, 48 and 256", len(images))
	}
	// the 256 px entry is the same export the window icon embeds
	if !bytes.Equal(images[3].data, readFile(t, "../../internal/ui/gui/assets/mothdex-icon-256.png")) {
		t.Error("the 256 px entry differs from mothdex-icon-256.png")
	}
}

// goVersion is the go line of the repository's go.mod, so the probe module never asks for an older language version
// than the code it stands in for.
func goVersion(t *testing.T) string {
	t.Helper()
	match := regexp.MustCompile(`(?m)^go (\S+)$`).FindSubmatch(readFile(t, "../../go.mod"))
	if match == nil {
		t.Fatal("go.mod has no go line")
	}
	return string(match[1])
}

// Writing and verifying both refuse an icon that is not the pinned one.
func TestRunRefusesAnUnpinnedIcon(t *testing.T) {
	pinned := readFile(t, committedIcon)
	changed := bytes.Clone(pinned)
	changed[len(changed)-1] ^= 1 // still a well formed .ico
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(filepath.Dir(iconPath), 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(icon []byte) {
		if err := os.WriteFile(iconPath, icon, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(changed)
	for _, exe := range []string{"", "any.exe"} {
		if err := run(exe); err == nil || !strings.Contains(err.Error(), "pinned") {
			t.Errorf("run(%q) with a changed icon: %v, want the pin refusal", exe, err)
		}
	}
	if _, err := os.Stat(sysoPath); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a .syso was written from a changed icon: %v", err)
	}
	write(pinned)
	if err := run(""); err != nil {
		t.Fatalf("the pinned icon: %v", err)
	}
	if len(readFile(t, sysoPath)) == 0 {
		t.Error("empty .syso")
	}
}

func TestBuildSysoRejectsUnorderedResources(t *testing.T) {
	r := func(typeID, id uint16) resource { return resource{typeID: typeID, id: id, data: []byte{1}} }
	for name, resources := range map[string][]resource{
		"types out of order": {r(rtGroupIcon, 1), r(rtIcon, 1)},
		"ids out of order":   {r(rtIcon, 2), r(rtIcon, 1)},
		"repeated":           {r(rtIcon, 1), r(rtIcon, 1)},
		"type seen again":    {r(rtIcon, 1), r(rtGroupIcon, 1), r(rtIcon, 2)},
	} {
		if _, err := buildSyso(resources); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := buildSyso([]resource{r(rtIcon, 1), r(rtIcon, 2), r(rtGroupIcon, 1)}); err != nil {
		t.Errorf("ordered resources: %v", err)
	}
}

// buildWindowsProgram links a minimal windows/amd64 program, with the .syso in its package directory when given.
func buildWindowsProgram(t *testing.T, syso []byte) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string][]byte{
		"go.mod":  []byte("module winresprobe\n\ngo " + goVersion(t) + "\n"),
		"main.go": []byte("package main\n\nfunc main() {}\n"),
	}
	if syso != nil {
		files[filepath.Base(sysoPath)] = syso
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	exe := filepath.Join(dir, "probe.exe")
	cmd := exec.CommandContext(t.Context(), "go", "build", "-buildvcs=false", "-trimpath", "-ldflags=-s -w", "-o", exe, ".") //nolint:gosec // Fixed arguments; the output path is a t.TempDir.
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0", "GOWORK=off", "GOFLAGS=")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return exe
}

func TestTheLinkedExecutableCarriesExactlyTheIcon(t *testing.T) {
	want := iconResources(committedImages(t))
	build := func() []byte {
		syso, err := buildSyso(want)
		if err != nil {
			t.Fatal(err)
		}
		return syso
	}
	syso := build()
	if !bytes.Equal(syso, build()) {
		t.Fatal("the .syso is not deterministic")
	}

	exe := buildWindowsProgram(t, syso)
	if err := verifyExecutable(exe, want); err != nil {
		t.Fatal(err)
	}

	changed := committedImages(t)
	changed[0].data = bytes.Clone(changed[0].data)
	changed[0].data[len(changed[0].data)-1] ^= 1
	if err := verifyExecutable(exe, iconResources(changed)); err == nil {
		t.Error("a different icon was accepted")
	}
	if err := verifyExecutable(exe, iconResources(changed[1:])); err == nil {
		t.Error("an executable with an extra resource was accepted")
	}
	if err := verifyExecutable(buildWindowsProgram(t, nil), want); err == nil {
		t.Error("an executable without resources was accepted")
	}
}

func TestParseICORejectsMalformedFiles(t *testing.T) {
	valid := readFile(t, committedIcon)
	patched := func(offset int, value uint32) []byte {
		b := bytes.Clone(valid)
		binary.LittleEndian.PutUint32(b[offset:], value)
		return b
	}
	for name, raw := range map[string][]byte{
		"empty":                     nil,
		"cursor":                    patched(0, 0x00020000),
		"no images":                 {0, 0, 1, 0, 0, 0},
		"too many images":           {0, 0, 1, 0, 0xff, 0xff},
		"truncated directory":       valid[:icoHeaderSize+icoEntrySize],
		"truncated data":            valid[:len(valid)-1],
		"empty image":               patched(icoHeaderSize+8, 0),
		"data inside the directory": patched(icoHeaderSize+12, 0),
		"offset overflow":           patched(icoHeaderSize+12, 0xffffffff),
	} {
		if _, err := parseICO(raw); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
