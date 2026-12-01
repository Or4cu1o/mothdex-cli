package update

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
)

// noticeDirectory validates the entire folder before any known file can be removed.
func noticeDirectory(dir string) ([]os.DirEntry, error) {
	st, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !st.IsDir() || isReparse(st) || st.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("unsafe licence folder")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if !slices.Contains(guiNotices, e.Name()) {
			return nil, fmt.Errorf("unknown licence entry")
		}
		if _, err = regular(filepath.Join(dir, e.Name())); err != nil {
			return nil, err
		}
	}
	return entries, nil
}
func removeNoticeDirectory(dir string) error {
	entries, err := noticeDirectory(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	parent, err := os.OpenRoot(filepath.Dir(dir))
	if err != nil {
		return err
	}
	defer func() { _ = parent.Close() }()
	base := filepath.Base(dir)
	beforeStep("remove", dir)
	for _, e := range entries {
		name := filepath.Join(base, e.Name())
		// Windows refuses to delete a read-only file.
		if runtime.GOOS == "windows" {
			if err = parent.Chmod(name, 0600); err != nil {
				return err
			}
		}
		if err = parent.Remove(name); err != nil {
			return err
		}
	}
	return parent.Remove(base)
}
func replaceNotices(dir string, notices map[string][]byte) error {
	if len(notices) == 0 {
		return nil
	}
	dest := filepath.Join(dir, "mothdex-licenses")
	_, err := noticeDirectory(dest)
	exists := err == nil
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	tmp, err := buildNotices(dir, notices)
	if tmp != "" {
		defer func() { _ = removeNoticeDirectory(tmp) }()
	}
	if err != nil {
		return err
	}
	backup := ""
	if exists {
		// Revalidate before renaming: a foreign entry preserves the entire original folder.
		if _, err = noticeDirectory(dest); err != nil {
			return err
		}
		backup, err = os.MkdirTemp(dir, ".mothdex-licenses.old.")
		if err != nil {
			return err
		}
		if err = os.Remove(backup); err != nil {
			return err
		}
		if err = os.Rename(dest, backup); err != nil {
			return err
		}
	}
	if err = os.Rename(tmp, dest); err != nil {
		if backup != "" {
			_ = os.Rename(backup, dest)
		}
		return err
	}
	if backup != "" {
		return removeNoticeDirectory(backup)
	}
	return nil
}

// buildNotices writes the complete set into a new folder of dir and returns its path, also on a failure after the
// folder exists. Installer contract: folder 0755, files 0644, read-only on Windows.
func buildNotices(dir string, notices map[string][]byte) (string, error) {
	parent, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer func() { _ = parent.Close() }()
	// Windows has no mode to repeat: the read-only attribute is set when the file is created.
	noModes := permissionless(dir)
	exact := runtime.GOOS != "windows" && !noModes
	folderMode, fileMode := os.FileMode(0700), os.FileMode(0644)
	if noModes {
		folderMode = 0755 // never chmodded, so this is the only chance to ask for it
	}
	if runtime.GOOS == "windows" {
		fileMode = 0444
	}
	name, err := uniqueName(".mothdex-licenses.new.", func(name string) error { return parent.Mkdir(name, folderMode) })
	if err != nil {
		return "", err
	}
	tmp := filepath.Join(dir, name)
	// Everything below goes through this handle, so the name may change without moving the writes.
	sub, err := openNewFolder(parent, name, folderMode, noModes)
	if err != nil {
		return "", err // what is at the name may not be ours to remove; an old leftover goes at a later start
	}
	defer func() { _ = sub.Close() }()
	var folder *os.File
	if exact {
		if folder, err = sub.Open("."); err != nil {
			return tmp, err
		}
		defer func() { _ = folder.Close() }()
	}
	for file, data := range notices {
		if !slices.Contains(guiNotices, file) {
			return tmp, fmt.Errorf("unknown licence name")
		}
		if err = createIn(sub, file, filepath.Join(tmp, file), data, fileMode, exact); err != nil {
			return tmp, err
		}
	}
	if exact {
		beforeStep("mode", tmp)
		//nolint:gosec // Installer contract: licence directory 0755.
		err = folder.Chmod(0755)
	}
	return tmp, err
}

// openNewFolder opens the folder just made at name with mode. It refuses a link, and a folder that does not look
// like that one: it must be empty, belong to the effective user and have that mode. Without permission bits the mode
// says nothing and is not compared. A folder that passes all of this cannot be told apart from the new one.
func openNewFolder(parent *os.Root, name string, mode os.FileMode, noModes bool) (*os.Root, error) {
	beforeStep("open", filepath.Join(parent.Name(), name))
	sub, err := parent.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	named, err := parent.Lstat(name)
	if err == nil {
		var opened os.FileInfo
		if opened, err = sub.Stat("."); err == nil &&
			(!named.IsDir() || !os.SameFile(named, opened) || !madeAs(opened, mode, noModes)) {
			err = fmt.Errorf("unsafe licence folder")
		}
	}
	if err == nil {
		err = requireEmpty(sub)
	}
	if err != nil {
		_ = sub.Close()
		return nil, err
	}
	return sub, nil
}
func requireEmpty(root *os.Root) error {
	f, err := root.Open(".")
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	switch _, err = f.ReadDir(1); {
	case errors.Is(err, io.EOF):
		return nil
	case err != nil:
		return err
	}
	return fmt.Errorf("unsafe licence folder")
}
func (u *Updater) writeNotices(dir string, notices map[string][]byte) {
	if err := replaceNotices(dir, notices); err != nil {
		u.o.Log.Warn("update licence write failed", "cause", err)
	}
}
