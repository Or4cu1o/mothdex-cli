package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

const (
	committedIcon = "../../" + iconPath
	// The pin of internal/ui/gui/assets/PINS.md: the icon must be exactly the reviewed one.
	committedIconSHA = "bd1490143fb237980f836264eda034972a80d2717ee9893346034bcaaf2a76a1"
)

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
	raw := readFile(t, committedIcon)
	if sum := sha256.Sum256(raw); hex.EncodeToString(sum[:]) != committedIconSHA {
		t.Errorf("%s: sha256 %x, pinned %s", iconPath, sum, committedIconSHA)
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

// buildWindowsProgram links a minimal windows/amd64 program, with the .syso in its package directory when given.
func buildWindowsProgram(t *testing.T, syso []byte) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string][]byte{
		"go.mod":  []byte("module winresprobe\n\ngo 1.24\n"),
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
	syso := buildSyso(want)
	if !bytes.Equal(syso, buildSyso(want)) {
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
