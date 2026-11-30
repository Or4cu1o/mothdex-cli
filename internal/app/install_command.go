package app

import "runtime"

// InstallCommand is the official recovery command for this operating system.
func InstallCommand() string {
	if runtime.GOOS == "windows" {
		return "irm https://github.com/Or4cu1o/mothdex-cli/releases/latest/download/install.ps1 | iex"
	}
	return "curl -fsSL https://github.com/Or4cu1o/mothdex-cli/releases/latest/download/install.sh | sh"
}
