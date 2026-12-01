// Command gen-winres writes the Windows resource object that gives mothdex-gui.exe its icon in Explorer. The Go linker
// links any .syso of the package directory whose name matches the target, so the file only affects windows/amd64
// builds of cmd/mothdex-gui. It holds the icon and nothing else (no manifest, no version information).
//
// The object is a build output and is not committed: GoReleaser runs this command before the builds. Its only input is
// the committed .ico, refused unless it has the pinned SHA-256, and the only imports are the standard library, so the release gains no tool or module.
//
// Usage, from the repository root:
//
//	go run ./scripts/gen-winres                 # write the .syso
//	go run ./scripts/gen-winres -verify x.exe   # fail unless x.exe carries exactly the committed icon
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"os"
)

const (
	iconPath = "cmd/mothdex-gui/winres/mothdex.ico"
	sysoPath = "cmd/mothdex-gui/rsrc_windows_amd64.syso"
	// The reviewed icon (internal/ui/gui/assets/PINS.md). Changing the icon means changing this pin in the same diff.
	iconSHA256 = "bd1490143fb237980f836264eda034972a80d2717ee9893346034bcaaf2a76a1"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("gen-winres: ")
	exe := flag.String("verify", "", "check the icon resources of this windows executable instead of writing the .syso")
	flag.Parse()
	if flag.NArg() > 0 {
		log.Fatalf("unexpected argument %q", flag.Arg(0))
	}
	if err := run(*exe); err != nil {
		log.Fatal(err)
	}
}

func run(exe string) error {
	raw, err := readPinnedIcon()
	if err != nil {
		return err
	}
	images, err := parseICO(raw)
	if err != nil {
		return err
	}
	if exe != "" {
		return verifyExecutable(exe, iconResources(images))
	}
	syso, err := buildSyso(iconResources(images))
	if err != nil {
		return err
	}
	return os.WriteFile(sysoPath, syso, 0o644) //nolint:gosec // Public build input.
}

// readPinnedIcon reads the committed icon and refuses any other content, so a release job neither embeds nor accepts
// an icon that was not pinned, whether or not the tests ran.
func readPinnedIcon() ([]byte, error) {
	raw, err := os.ReadFile(iconPath)
	if err != nil {
		return nil, err
	}
	if sum := sha256.Sum256(raw); hex.EncodeToString(sum[:]) != iconSHA256 {
		return nil, fmt.Errorf("%s: sha256 %x is not the pinned %s", iconPath, sum, iconSHA256)
	}
	return raw, nil
}
