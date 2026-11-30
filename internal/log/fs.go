package log

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Names under paths.logs (docs/contracts/cli/logs.md section 1).
const (
	LatestName  = "latest.log"
	lockName    = "latest.lock"
	SessionsDir = "sessions"
	CrashDir    = "crash"
	BundlesDir  = "bundles"
)

// Retention of the files this package creates.
const (
	keepCrashes = 10
	keepBundles = 5
)

const sessionIDExpr = `\d{8}-\d{6}-(?:cli|gui)-\d+(?:-\d+)?`

var (
	sessionIDPattern   = regexp.MustCompile(`^` + sessionIDExpr + `$`)
	sessionFilePattern = regexp.MustCompile(`^` + sessionIDExpr + `\.log$`)
	crashFilePattern   = regexp.MustCompile(`^` + sessionIDExpr + `\.txt$`)
	bundleFilePattern  = regexp.MustCompile(`^mothdex-logs-\d{8}-\d{6}(?:-\d+)?\.zip$`)
	generalFilePattern = regexp.MustCompile(`^mothdex\.log(?:\.\d{1,3})?$`)
)

var errUnsafeDir = errors.New("the log folder is not safe to write to")

// safeDir creates dir when missing and refuses one another user could use to redirect or read the
// logs: a link, a folder of another owner, or one others can write to without the sticky bit
// (TM-20).
func safeDir(dir string) error {
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%w: %s is a link or not a folder", errUnsafeDir, dir)
	}
	return checkOwner(dir, info)
}

// matching lists the regular files of dir whose names match pattern, oldest name first. Links,
// folders and other names are not listed, so nothing else can ever be read or deleted (TM-22).
// A dir that is a link is not entered.
func matching(dir string, pattern *regexp.Regexp) []string {
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
		return nil
	}
	entries, err := os.ReadDir(dir) // sorted by name, and the names start with the time
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if e.Type().IsRegular() && pattern.MatchString(e.Name()) {
			names = append(names, e.Name())
		}
	}
	return sortByStem(names)
}

// sortByStem orders by the name without its extension, so "x-2.log" comes after "x.log".
func sortByStem(names []string) []string {
	stem := func(s string) string { return strings.TrimSuffix(s, filepath.Ext(s)) }
	for i := 1; i < len(names); i++ {
		for j := i; j > 0 && stem(names[j]) < stem(names[j-1]); j-- {
			names[j], names[j-1] = names[j-1], names[j]
		}
	}
	return names
}

// prune removes all but the newest keep matching files, never the one named own nor a session a
// running process holds: that one stays beyond keep until a later prune. Best effort.
func prune(dir string, pattern *regexp.Regexp, keep int, own string) {
	names := matching(dir, pattern)
	excess := len(names) - keep
	remove := remover(pattern)
	for _, n := range names {
		if excess <= 0 {
			return
		}
		if n != own {
			_, _ = remove(filepath.Join(dir, n))
			excess--
		}
	}
}

// remover is how the files matching pattern are deleted. Only sessions are ever locked, so crash
// files and bundles are simply removed. removed is false without an error when the file stays
// because it is held, or is already gone.
func remover(pattern *regexp.Regexp) func(path string) (removed bool, err error) {
	if pattern == sessionFilePattern {
		return removeIdle
	}
	return removeFile
}

func removeFile(path string) (bool, error) {
	err := os.Remove(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// lockCandidate tries the lock of a session about to be deleted. Tests replace it.
var lockCandidate = tryLock

// removeIdle deletes path unless a process holds its lock, as every running session does on its own
// file (logs.md section 4). It holds that lock while deleting. Where the file system has no locks,
// no session can hold one and the file is deleted; any other failure to try the lock keeps it, with
// the error.
func removeIdle(path string) (bool, error) {
	f, err := openForLock(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer func() { _ = f.Close() }() // closing releases the lock
	if free, err := lockCandidate(f); !lockUnsupported(err) && (!free || err != nil) {
		return false, err
	}
	return removeFile(path)
}

// createSession creates the file of a session and locks it for as long as it stays open. Another
// process may delete the file between the two steps; it is then created again. unlocked says why
// the file returned is not held, nil when it is.
func createSession(dir, base string) (f *os.File, id string, unlocked, err error) {
	for range 3 {
		f, id, err = createNew(dir, base, ".log")
		if err != nil {
			return nil, "", nil, err
		}
		named, unlocked := holdFile(f, filepath.Join(dir, id+".log"))
		if named {
			return f, id, unlocked, nil
		}
		_ = f.Close()
	}
	return nil, "", nil, fmt.Errorf("the session file in %s keeps being removed", dir)
}

// holdFile locks f, waiting out a process that is looking at the new file, and reports whether path
// still names it. A lock that cannot be taken never stops a session; its cause is returned.
func holdFile(f *os.File, path string) (named bool, unlocked error) {
	unlocked = lockWithin(f, writeWait)
	open, openErr := f.Stat()
	at, atErr := os.Lstat(path)
	return openErr == nil && atErr == nil && os.SameFile(open, at), unlocked
}

// createNew creates a file that did not exist, as base+ext or base-2+ext and so on, and returns it
// with the name used (without the extension).
func createNew(dir, base, ext string) (*os.File, string, error) {
	const attempts = 100
	name := base
	for i := 2; i <= attempts; i++ {
		f, err := openFile(filepath.Join(dir, name+ext), os.O_CREATE|os.O_EXCL|os.O_APPEND|os.O_WRONLY)
		if err == nil {
			return f, name, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, "", err
		}
		name = fmt.Sprintf("%s-%d", base, i)
	}
	return nil, "", fmt.Errorf("no free name for %s%s in %s", base, ext, dir)
}
