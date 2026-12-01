// Command gen-winres writes the Windows resource object that gives mothdex-gui.exe its icon in Explorer. The Go linker
// links any .syso of the package directory whose name matches the target, so the file only affects windows/amd64
// builds of cmd/mothdex-gui. It holds the icon and nothing else (no manifest, no version information).
//
// The object is a build output and is not committed: GoReleaser runs this command before the builds. Its only input is
// the committed .ico, and the only imports are the standard library, so the release gains no tool or module.
//
// Usage, from the repository root:
//
//	go run ./scripts/gen-winres                 # write the .syso
//	go run ./scripts/gen-winres -verify x.exe   # fail unless x.exe carries exactly the committed icon
package main

import (
	"flag"
	"log"
	"os"
)

const (
	iconPath = "cmd/mothdex-gui/winres/mothdex.ico"
	sysoPath = "cmd/mothdex-gui/rsrc_windows_amd64.syso"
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
	raw, err := os.ReadFile(iconPath)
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
	return os.WriteFile(sysoPath, buildSyso(iconResources(images)), 0o644) //nolint:gosec // Public build input.
}
