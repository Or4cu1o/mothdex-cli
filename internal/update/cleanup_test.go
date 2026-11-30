package update

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCleanupKeepsForeignFilesAndActiveStaging(t *testing.T) {
	u, s := fixture(t)
	old := filepath.Join(s.Dir, binaryName(false)+".old")
	foreign := filepath.Join(s.Dir, "foo.old")
	fakeStage := filepath.Join(s.Dir, ".mothdex-update-personal")
	for _, p := range []string{old, foreign} {
		if err := os.WriteFile(p, []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(fakeStage, 0700); err != nil {
		t.Fatal(err)
	}
	stage, err := os.MkdirTemp(s.Dir, ".mothdex-update-")
	if err != nil {
		t.Fatal(err)
	}
	payload := filepath.Join(stage, binaryName(false))
	if err = os.WriteFile(payload, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	past := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	if err = os.Chtimes(stage, past, past); err != nil {
		t.Fatal(err)
	}
	unlock, err := acquireLock(s.Dir)
	if err != nil {
		t.Fatal(err)
	}
	cleanupOld(s.Dir, nil, time.Date(2026, 11, 26, 15, 0, 0, 0, time.UTC))
	if _, err = os.Stat(old); err != nil {
		t.Fatal("cleanup touched active update backup")
	}
	unlock()
	cleanupOld(s.Dir, nil, time.Date(2026, 11, 26, 15, 0, 0, 0, time.UTC))
	for _, p := range []string{old, stage} {
		if _, err = os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("did not clean %s: %v", p, err)
		}
	}
	for _, p := range []string{foreign, fakeStage} {
		if _, err = os.Stat(p); err != nil {
			t.Fatalf("foreign entry touched: %s", p)
		}
	}
	_ = u
}
func TestApplyHonorsCancelBoundary(t *testing.T) {
	u, _ := fixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := u.Apply(ctx, ApplyOptions{Confirm: func(Staged) bool { t.Error("confirmation after cancellation"); return true }})
	errorCode(t, err, "canceled", "canceled")
}

func TestCleanupChecksExistingStageLockWithoutCreatingOne(t *testing.T) {
	_, s := fixture(t)
	stage, err := os.MkdirTemp(s.Dir, ".mothdex-update-")
	if err != nil {
		t.Fatal(err)
	}
	unlock, err := acquireLock(stage)
	if err != nil {
		t.Fatal(err)
	}
	past := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	if err = os.Chtimes(stage, past, past); err != nil {
		t.Fatal(err)
	}
	cleanupOld(s.Dir, nil, time.Date(2026, 11, 26, 15, 0, 0, 0, time.UTC))
	if _, err = os.Stat(stage); err != nil {
		t.Fatal("removed active staging")
	}
	unlock()
	cleanupOld(s.Dir, nil, time.Date(2026, 11, 26, 15, 0, 0, 0, time.UTC))
	if _, err = os.Stat(stage); !os.IsNotExist(err) {
		t.Fatalf("stale unlocked stage retained: %v", err)
	}
	absent := t.TempDir()
	if fn, err := acquireExistingLock(absent); err == nil {
		fn()
		t.Fatal("created missing lock")
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(absent)
	if err != nil || len(entries) != 0 {
		t.Fatal("existing-lock check wrote a file")
	}
}

func TestCleanupOnlyStaleNumericTemporaryFiles(t *testing.T) {
	_, s := fixture(t)
	now := time.Date(2026, 11, 26, 15, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name    string
		age     time.Duration
		removed bool
	}{
		{".mothdex-write-probe-1234", 2 * time.Hour, true},
		{".mothdex-json-1234", 2 * time.Hour, true},
		{".mothdex-json-4321", time.Minute, false},
		{".mothdex-json-personal", 2 * time.Hour, false},
	} {
		p := filepath.Join(s.Dir, tc.name)
		if err := os.WriteFile(p, []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
		then := now.Add(-tc.age)
		if err := os.Chtimes(p, then, then); err != nil {
			t.Fatal(err)
		}
		cleanupOld(s.Dir, nil, now)
		_, err := os.Lstat(p)
		if os.IsNotExist(err) != tc.removed {
			t.Fatalf("cleanup %s err=%v", tc.name, err)
		}
	}
}

func TestCleanupStaleNoticeDirectories(t *testing.T) {
	for _, tc := range []struct {
		name, member    string
		age             time.Duration
		linked, removed bool
	}{
		{".mothdex-licenses.new.123", "README.md", 2 * time.Hour, false, true},
		{".mothdex-licenses.old.123", "README.md", 2 * time.Hour, false, true},
		{".mothdex-licenses.new.456", "README.md", time.Hour, false, false},
		{".mothdex-licenses.old.456", "personal", 2 * time.Hour, false, false},
		{".mothdex-licenses.new.789", "README.md", 2 * time.Hour, true, false},
		{".mothdex-licenses.old.personal", "README.md", 2 * time.Hour, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, s := fixture(t)
			if err := os.Mkdir(filepath.Join(s.Dir, "mothdex-licenses"), 0700); err != nil {
				t.Fatal(err)
			}
			now := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
			dir := filepath.Join(s.Dir, tc.name)
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("keep if unsafe"), 0600); err != nil {
				t.Fatal(err)
			}
			member := filepath.Join(dir, tc.member)
			if tc.linked {
				if err := os.Remove(member); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(s.Dir, binaryName(false)), member); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
			} else if err := os.WriteFile(member, []byte("fixture"), 0600); err != nil {
				t.Fatal(err)
			}
			then := now.Add(-tc.age)
			if err := os.Chtimes(dir, then, then); err != nil {
				t.Fatal(err)
			}
			unlock, err := acquireLock(s.Dir)
			if err != nil {
				t.Fatal(err)
			}
			cleanupOld(s.Dir, nil, now)
			if _, err := os.Lstat(dir); err != nil {
				t.Fatal("cleanup ignored held lock")
			}
			unlock()
			cleanupOld(s.Dir, nil, now)
			_, err = os.Lstat(dir)
			if os.IsNotExist(err) != tc.removed {
				t.Fatalf("removed=%v, err=%v", tc.removed, err)
			}
			if !tc.removed {
				if _, err := os.Lstat(filepath.Join(dir, "README.md")); err != nil {
					t.Fatal("partially removed unsafe folder")
				}
			}
		})
	}
}

func TestCleanupRecoversNoticeBackupBeforeDeleting(t *testing.T) {
	_, s := fixture(t)
	now := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name, content string
		age           time.Duration
	}{
		{".mothdex-licenses.old.100", "older", 4 * time.Hour},
		{".mothdex-licenses.old.200", "latest", 2 * time.Hour},
		{".mothdex-licenses.new.300", "new", 3 * time.Hour},
		{".mothdex-licenses.old.400", "foreign", time.Hour},
	} {
		dir := filepath.Join(s.Dir, tc.name)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		name := "README.md"
		if tc.content == "foreign" {
			name = "personal"
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(tc.content), 0600); err != nil {
			t.Fatal(err)
		}
		past := now.Add(-tc.age)
		if err := os.Chtimes(dir, past, past); err != nil {
			t.Fatal(err)
		}
	}
	cleanupOld(s.Dir, nil, now)
	b, err := os.ReadFile(filepath.Join(s.Dir, "mothdex-licenses", "README.md"))
	if err != nil || string(b) != "latest" {
		t.Fatalf("notice backup not restored: %q %v", b, err)
	}
}

func TestCleanupPreservesNoticesWithoutValidDestination(t *testing.T) {
	for _, invalid := range []bool{false, true} {
		t.Run(fmt.Sprint(invalid), func(t *testing.T) {
			_, s := fixture(t)
			if invalid {
				dest := filepath.Join(s.Dir, "mothdex-licenses")
				if err := os.Mkdir(dest, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dest, "personal"), []byte("keep"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			dir := filepath.Join(s.Dir, ".mothdex-licenses.new.123")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(dir, "README.md")
			if err := os.WriteFile(file, []byte("keep"), 0600); err != nil {
				t.Fatal(err)
			}
			now := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
			past := now.Add(-2 * time.Hour)
			if err := os.Chtimes(dir, past, past); err != nil {
				t.Fatal(err)
			}
			cleanupOld(s.Dir, nil, now)
			if _, err := os.Stat(file); err != nil {
				t.Fatal("removed notices without valid installed folder", err)
			}
		})
	}
}
