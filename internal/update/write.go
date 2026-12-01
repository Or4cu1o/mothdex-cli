package update

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"

	mlog "github.com/Or4cu1o/mothdex-cli/internal/log"
)

// permissionless marks a folder whose file system keeps no Unix modes. Nothing is chmodded there: the mode asked at
// creation is all that is set.
var permissionless = mlog.Permissionless

// beforeStep is a test seam between creating something and using it again.
var beforeStep = func(_, _ string) {}

// createNew and renameWithin resolve their names beneath an os.Root, so they stay inside that folder.

// createNew writes a file that must not exist yet, in a folder directly under the trusted one. With exact set, the
// mode is applied again through the open file, so the umask does not narrow it.
func createNew(path string, b []byte, mode os.FileMode, exact bool) error {
	parent := filepath.Dir(path)
	root, err := os.OpenRoot(filepath.Dir(parent))
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	beforeStep("create", path)
	f, err := root.OpenFile(filepath.Join(filepath.Base(parent), filepath.Base(path)), os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil && exact {
		beforeStep("mode", path)
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	ce := f.Close()
	if err == nil {
		err = ce
	}
	return err
}

// uniqueName calls create with prefix plus digits until the name is free, as os.CreateTemp does.
func uniqueName(prefix string, create func(string) error) (string, error) {
	for attempt := 0; ; attempt++ {
		name := prefix + strconv.FormatUint(uint64(rand.Uint32()), 10) //nolint:gosec // uniqueness only; creation is exclusive.
		err := create(name)
		if err == nil {
			return name, nil
		}
		if !os.IsExist(err) || attempt >= 100 {
			return "", err
		}
	}
}

// createTemp is os.CreateTemp with the final mode given at creation.
func createTemp(dir, prefix string, mode os.FileMode) (*os.File, error) {
	var f *os.File
	_, err := uniqueName(prefix, func(name string) (err error) {
		f, err = os.OpenFile(filepath.Join(dir, name), os.O_RDWR|os.O_CREATE|os.O_EXCL, mode) //nolint:gosec // fixed prefix in the destination folder, exclusive creation.
		return err
	})
	return f, err
}

// renameWithin moves from over to, both inside dir.
func renameWithin(dir, from, to string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	source, err := filepath.Rel(dir, from)
	if err != nil {
		return err
	}
	target, err := filepath.Rel(dir, to)
	if err != nil {
		return err
	}
	return root.Rename(source, target)
}
