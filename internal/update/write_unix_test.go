//go:build !windows

package update

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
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

// swapFolder moves path away and puts a link to target in its place.
func swapFolder(t *testing.T, path, target string) {
	t.Helper()
	if err := os.Rename(path, path+".moved"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
}

// The link may also point to another folder of the install folder, which must be left alone too.
func TestNoticeWriteStaysInTheNewFolder(t *testing.T) {
	for _, step := range []string{"open", "create", "mode"} {
		t.Run(step, func(t *testing.T) {
			u, s := fixture(t)
			other := filepath.Join(s.Dir, "other")
			if err := os.Mkdir(other, 0700); err != nil {
				t.Fatal(err)
			}
			swapped := false
			seams(t, false, func(at, path string) {
				if at == "create" {
					path = filepath.Dir(path)
				}
				// Only the folder's own "mode" step counts, not the one of a file in it.
				if swapped || at != step || !strings.HasPrefix(filepath.Base(path), ".mothdex-licenses.new.") {
					return
				}
				swapFolder(t, path, "other")
				swapped = true
			})
			u.writeNotices(s.Dir, map[string][]byte{"go-modules-mothdex.txt": []byte("new")})
			if !swapped {
				t.Fatal("the step was not reached")
			}
			entries, err := os.ReadDir(other)
			if err != nil || len(entries) != 0 {
				t.Fatalf("wrote into another folder: %v %v", entries, err)
			}
			if got := modeOf(t, other); got != 0700 {
				t.Fatalf("other folder mode %o", got)
			}
		})
	}
}

// A real folder renamed into the name before it is opened is not the new one: it is left as it was.
func TestNoticeWriteRefusesAnotherFolderAtTheNewName(t *testing.T) {
	for _, tc := range []struct {
		name    string
		noModes bool
		mode    os.FileMode
		content string // a file already in that folder
		foreign bool   // the folder belongs to another user
	}{
		{name: "other mode", mode: 0755},
		{name: "not empty", mode: 0700, content: "kept"},
		{name: "not empty without modes", noModes: true, mode: 0700, content: "kept"},
		{name: "other owner", mode: 0700, foreign: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, s := fixture(t)
			other := filepath.Join(s.Dir, "other")
			if err := os.Mkdir(other, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(other, tc.mode); err != nil { //nolint:gosec // a folder unlike the new one.
				t.Fatal(err)
			}
			want := 0
			if tc.content != "" {
				want = 1
				if err := os.WriteFile(filepath.Join(other, tc.content), []byte("mine"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			oldUID := effectiveUID
			t.Cleanup(func() { effectiveUID = oldUID })
			swapped := ""
			seams(t, tc.noModes, func(step, path string) {
				if swapped != "" || step != "open" {
					return
				}
				if err := os.Rename(path, path+".moved"); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(other, path); err != nil {
					t.Fatal(err)
				}
				if tc.foreign {
					effectiveUID = func() int { return os.Geteuid() + 1 }
				}
				swapped = path
			})
			u.writeNotices(s.Dir, map[string][]byte{"go-modules-mothdex.txt": []byte("new")})
			if swapped == "" {
				t.Fatal("the step was not reached")
			}
			entries, err := os.ReadDir(swapped)
			if err != nil || len(entries) != want {
				t.Fatalf("other folder changed: %v %v", entries, err)
			}
			if got := modeOf(t, swapped); got != tc.mode {
				t.Fatalf("other folder mode %o", got)
			}
			if _, err = os.Lstat(filepath.Join(s.Dir, "mothdex-licenses")); !os.IsNotExist(err) {
				t.Fatalf("installed the other folder: %v", err)
			}
		})
	}
}

func TestRemovalsStayInsideTheInstallFolder(t *testing.T) {
	const notice, lock = "go-modules-mothdex.txt", ".mothdex-update.lock"
	for _, tc := range []struct {
		name, folder string
		files        []string
		remove       func(t *testing.T, path string)
	}{
		{"staging member", ".mothdex-update-1", []string{"mothdex", lock}, func(_ *testing.T, path string) { cleanupStage(path, nil) }},
		{"staging lock", ".mothdex-update-1", []string{lock}, func(_ *testing.T, path string) { cleanupStage(path, nil) }},
		{"notice", ".mothdex-licenses.old.1", []string{notice}, func(t *testing.T, path string) {
			if err := removeNoticeDirectory(path); err == nil {
				t.Fatal("removed through the link")
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, outside := t.TempDir(), t.TempDir()
			path := filepath.Join(dir, tc.folder)
			if err := os.Mkdir(path, 0700); err != nil {
				t.Fatal(err)
			}
			for _, folder := range []string{path, outside} {
				for _, name := range tc.files {
					if err := os.WriteFile(filepath.Join(folder, name), []byte("kept"), 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			swapped := false
			seams(t, false, func(step, at string) {
				if !swapped && step == "remove" && at == path {
					swapFolder(t, path, outside)
					swapped = true
				}
			})
			tc.remove(t, path)
			if !swapped {
				t.Fatal("the step was not reached")
			}
			for _, name := range tc.files {
				if _, err := os.Lstat(filepath.Join(outside, name)); err != nil {
					t.Fatalf("removed outside the install folder: %v", err)
				}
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
	old := hardLink
	hardLink = func(string, string) error { return syscall.EPERM } // a file system without hard links
	t.Cleanup(func() { hardLink = old })
	for _, tc := range []struct {
		name  string
		place func(path, private string) error
	}{
		{"link", func(path, private string) error { return os.Symlink(private, path) }},
		{"named pipe", func(path, _ string) error { return unix.Mkfifo(path, 0600) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, private := t.TempDir(), filepath.Join(t.TempDir(), "private")
			if err := os.WriteFile(private, []byte("mine"), 0600); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "mothdex")
			if err := tc.place(path, private); err != nil {
				t.Fatal(err)
			}
			if err := backup(path); err == nil {
				t.Fatal("copied something other than the file")
			}
			if _, err := os.Lstat(path + ".old"); !os.IsNotExist(err) {
				t.Fatalf("backup created: %v", err)
			}
		})
	}
}
