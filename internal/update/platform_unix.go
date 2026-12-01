//go:build !windows

package update

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

var effectiveUID = os.Geteuid
var hardLink = os.Link

func isReparse(_ os.FileInfo) bool { return false }

// madeAs says whether a folder has the owner and, where modes exist, the mode of one this process just made.
func madeAs(st os.FileInfo, mode os.FileMode, noModes bool) bool {
	sys, ok := st.Sys().(*syscall.Stat_t)
	return ok && int64(sys.Uid) == int64(effectiveUID()) && (noModes || st.Mode().Perm() == mode)
}
func trustedDir(dir string) (string, error) {
	st, err := os.Lstat(dir)
	if err != nil {
		return "untrusted_dir", err
	}
	if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 || (st.Mode().Perm()&0002 != 0 && !permissionless(dir)) {
		return "untrusted_dir", fmt.Errorf("unsafe install directory")
	}
	sys, ok := st.Sys().(*syscall.Stat_t)
	if !ok || int64(sys.Uid) != int64(effectiveUID()) {
		return "not_owner", fmt.Errorf("install directory owner differs")
	}
	for parent := filepath.Dir(dir); ; parent = filepath.Dir(parent) {
		p, err := os.Stat(parent)
		if err != nil {
			return "untrusted_dir", err
		}
		if p.Mode().Perm()&0002 != 0 && p.Mode()&os.ModeSticky == 0 && !permissionless(parent) {
			return "untrusted_dir", fmt.Errorf("writable install ancestor")
		}
		if parent == filepath.Dir(parent) {
			break
		}
	}
	return "", nil
}
func acquireLock(dir string) (func(), error)         { return lockFile(dir, true) }
func acquireExistingLock(dir string) (func(), error) { return lockFile(dir, false) }
func lockFile(dir string, create bool) (func(), error) {
	path := dir + "/.mothdex-update.lock"
	flags := unix.O_RDWR | unix.O_NOFOLLOW | unix.O_CLOEXEC
	if create {
		flags |= unix.O_CREAT
	}
	fd, err := unix.Open(path, flags, 0600)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), path)
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		_ = f.Close()
		return nil, fmt.Errorf("unsafe lock file")
	}
	if err = unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		_ = f.Close()
		return nil, err
	}
	return func() { _ = unix.Flock(fd, unix.LOCK_UN); _ = f.Close() }, nil
}
func backup(path string) error {
	if err := hardLink(path, path+".old"); err == nil {
		return nil
	}
	// O_NOFOLLOW: the source must be the file itself, as regular() checked.
	source, err := os.OpenFile(path, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0) //nolint:gosec // fixed installed binary name.
	if err != nil {
		return err
	}
	defer func() { _ = source.Close() }()
	st, err := source.Stat()
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("unsafe backup source")
	}
	dest, err := os.OpenFile(path+".old", os.O_CREATE|os.O_EXCL|os.O_WRONLY, st.Mode().Perm()) //nolint:gosec // fixed backup name, exclusive creation.
	if err != nil {
		return err
	}
	_, err = io.Copy(dest, source)
	if err == nil {
		err = dest.Sync()
	}
	ce := dest.Close()
	if err == nil {
		err = ce
	}
	if err != nil {
		_ = os.Remove(path + ".old")
	}
	return err
}
func replaceFile(staged, path string) error { return renameWithin(filepath.Dir(path), staged, path) }
func restore(path string) error             { return os.Rename(path+".old", path) }

func aliasFileID(_ string) (string, error) { return "", nil }
