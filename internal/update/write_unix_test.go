//go:build !windows

package update

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func seams(t *testing.T, noModes bool, hook func(step, path string)) {
	t.Helper()
	oldFS, oldHook := permissionless, beforeStep
	permissionless = func(string) bool { return noModes }
	if hook != nil {
		beforeStep = hook
	}
	t.Cleanup(func() { permissionless, beforeStep = oldFS, oldHook })
}

func modeOf(t *testing.T, path string) os.FileMode {
	t.Helper()
	st, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return st.Mode().Perm()
}

// A name that turns into a link between two steps of the notice write changes nothing outside.
func TestNoticeWriteStaysInsideTheInstallFolder(t *testing.T) {
	const notice = "go-modules-mothdex.txt"
	for _, tc := range []struct {
		name, step string
		folder     bool // swap the new notices folder instead of the file
	}{
		{"file before its mode", "mode", false},
		{"folder before its mode", "mode", true},
		{"folder before a file is created", "create", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, s := fixture(t)
			outside := t.TempDir()
			private := filepath.Join(outside, "private")
			if err := os.WriteFile(private, []byte("mine"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(outside, 0700); err != nil { //nolint:gosec // private folder outside the installation.
				t.Fatal(err)
			}
			swapped := false
			seams(t, false, func(step, path string) {
				isFolder := strings.HasPrefix(filepath.Base(path), ".mothdex-licenses.new.")
				// The folder's own mode step names the folder; its "create" step names a file inside it.
				if swapped || step != tc.step || (step == "mode" && isFolder != tc.folder) {
					return
				}
				target := private
				if tc.folder {
					target = outside
					if !isFolder {
						path = filepath.Dir(path)
					}
				}
				if err := os.Rename(path, path+".moved"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(target, path); err != nil {
					t.Fatal(err)
				}
				swapped = true
			})
			u.writeNotices(s.Dir, map[string][]byte{notice: []byte("new")})
			if !swapped {
				t.Fatal("the step was not reached")
			}
			if got := modeOf(t, private); got != 0600 {
				t.Fatalf("outside file mode %o", got)
			}
			if got := modeOf(t, outside); got != 0700 {
				t.Fatalf("outside folder mode %o", got)
			}
			entries, err := os.ReadDir(outside)
			if err != nil || len(entries) != 1 {
				t.Fatalf("wrote outside the installation: %v %v", entries, err)
			}
		})
	}
}

// A narrow umask shows who chmods: normal folders get the contract modes, folders without modes are left alone.
func TestWriteModesAreRepeatedOnlyWhereTheyExist(t *testing.T) {
	for _, tc := range []struct {
		name                string
		noModes             bool
		folder, file, state os.FileMode
	}{
		{"normal", false, 0755, 0644, 0644},
		{"no modes", true, 0700, 0600, 0600},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, s := fixture(t)
			seams(t, tc.noModes, nil)
			old := syscall.Umask(0077)
			defer syscall.Umask(old)
			u.writeNotices(s.Dir, map[string][]byte{"go-modules-mothdex.txt": []byte("new")})
			state := filepath.Join(s.Dir, "other.json")
			if err := atomicJSON(state, map[string]int{"a": 1}, 0644); err != nil {
				t.Fatal(err)
			}
			dest := filepath.Join(s.Dir, "mothdex-licenses")
			folder, file, got := modeOf(t, dest), modeOf(t, filepath.Join(dest, "go-modules-mothdex.txt")), modeOf(t, state)
			if folder != tc.folder || file != tc.file || got != tc.state {
				t.Fatalf("modes folder %o file %o state %o", folder, file, got)
			}
		})
	}
}

func TestStagedSwapStaysInsideTheInstallFolder(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	foreign := filepath.Join(outside, "mothdex")
	if err := os.WriteFile(foreign, []byte("foreign"), 0600); err != nil {
		t.Fatal(err)
	}
	stage := filepath.Join(dir, ".mothdex-update-1")
	if err := os.Symlink(outside, stage); err != nil {
		t.Fatal(err)
	}
	if err := replaceFile(filepath.Join(stage, "mothdex"), filepath.Join(dir, "mothdex")); err == nil {
		t.Fatal("moved a file through the link")
	}
	if _, err := os.Stat(foreign); err != nil {
		t.Fatal(err)
	}
}

func TestBackupCopyReadsOnlyTheFileItself(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	private := filepath.Join(outside, "private")
	if err := os.WriteFile(private, []byte("mine"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "mothdex")
	if err := os.Symlink(private, path); err != nil {
		t.Fatal(err)
	}
	old := hardLink
	hardLink = func(string, string) error { return syscall.EPERM } // a file system without hard links
	t.Cleanup(func() { hardLink = old })
	if err := backup(path); err == nil {
		t.Fatal("copied through the link")
	}
	if _, err := os.Lstat(path + ".old"); !os.IsNotExist(err) {
		t.Fatalf("backup created: %v", err)
	}
}
