package app

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/Or4cu1o/mothdex-cli/internal/config"
	"github.com/Or4cu1o/mothdex-cli/internal/proxy"
	"github.com/Or4cu1o/mothdex-cli/internal/testutil/fakeproxy"
)

type reloadFile struct {
	mu    sync.Mutex
	data  string
	err   error
	reads int
}

func (f *reloadFile) read(string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reads++
	return []byte(f.data), f.err
}
func (f *reloadFile) set(data string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.data, f.err = data, err
}

func reloadService(t *testing.T, text string, env []string, flags map[string]string, force bool) (*Service, *reloadFile) {
	t.Helper()
	file := &reloadFile{data: text}
	initial, err := config.Load(config.Options{File: "fake.yaml", ReadFile: file.read, Environ: env, Flags: flags, Force: force})
	if err != nil {
		t.Fatal(err)
	}
	s := newSvc(t, &fakeClient{}, func(o *Options) {
		o.Config = ConfigSource{File: "fake.yaml", ReadFile: file.read, Initial: &initial, Environ: env, Flags: flags, Force: force}
	})
	if file.reads != 1 {
		t.Fatal("New reread startup file")
	}
	return s, file
}

func requireSetting(t *testing.T, s *Service, key string, want any, pending bool) {
	t.Helper()
	got, err := s.ConfigGet(key)
	if err != nil || !reflect.DeepEqual(got.Value, want) || got.Pending != pending {
		t.Fatalf("%s: %+v, %v; want %v pending=%v", key, got, err, want, pending)
	}
}

func TestReloadInvalidIsAtomic(t *testing.T) {
	s, file := reloadService(t, "", nil, nil, false)
	before := s.settings.Load()
	list, _ := s.ConfigList()
	for _, tc := range []struct {
		data string
		err  error
	}{
		{"interface:\n  page_size: 25\napi:\n  timeout: broken\n", nil},
		{"interface: [", nil}, {"version: 99", nil}, {"", fs.ErrPermission},
	} {
		file.set(tc.data, tc.err)
		_, err := s.ReloadConfig(context.Background())
		if code(err) != CodeInvalidConfig {
			t.Fatalf("%q: %v", tc.data, err)
		}
		if tc.data == "interface:\n  page_size: 25\napi:\n  timeout: broken\n" {
			var failure *Error
			if !errors.As(err, &failure) || failure.Args["key"] != "api.timeout" || failure.Args["value"] != "broken" || failure.Args["source"] != "file" {
				t.Fatalf("invalid_config detail: %v", err)
			}
		}
		after, _ := s.ConfigList()
		if s.settings.Load() != before || !reflect.DeepEqual(list, after) {
			t.Fatal("failed reload changed snapshot")
		}
	}
}

func TestReloadLiveRestartRevertAndMissingFile(t *testing.T) {
	s, file := reloadService(t, "", nil, nil, false)
	file.set("interface:\n  page_size: 25\ndownload:\n  prefer:\n    formats: [zip]\napi:\n  timeout: 30s\nprofile:\n  folders:\n    snes: Custom\n", nil)
	got, err := s.ReloadConfig(context.Background())
	if err != nil || !slices.Contains(got.Applied, "interface.page_size") || !slices.Contains(got.NeedsRestart, "api.timeout") {
		t.Fatalf("%+v %v", got, err)
	}
	requireSetting(t, s, "interface.page_size", 25, false)
	requireSetting(t, s, "api.timeout", "15s", true)
	requireSetting(t, s, "profile.folders.snes", "", true)
	values, _ := s.ConfigGet("download.prefer.formats")
	values.Value.([]string)[0] = "mutated"
	requireSetting(t, s, "download.prefer.formats", []string{"zip"}, false)
	if pref := s.defaultPreference(); !reflect.DeepEqual(pref.Formats, []string{"zip"}) {
		t.Fatal(pref)
	}
	page, err := s.Search(context.Background(), SearchQuery{Text: "game"})
	if err != nil || page.Query.PageSize != 25 {
		t.Fatalf("live search: %+v %v", page, err)
	}
	file.set("", fs.ErrNotExist)
	got, err = s.ReloadConfig(context.Background())
	if err != nil || len(got.NeedsRestart) != 0 || !slices.Contains(got.Applied, "interface.page_size") {
		t.Fatalf("missing file: %+v %v", got, err)
	}
	requireSetting(t, s, "api.timeout", "15s", false)
	requireSetting(t, s, "profile.folders.snes", "", false)
	requireSetting(t, s, "interface.page_size", 10, false)
}

func TestReloadOverridesAndCanonicalEquality(t *testing.T) {
	env := []string{"MOTHDEX_INTERFACE_PAGE_SIZE=30"}
	flags := map[string]string{"download.concurrency": "4"}
	s, file := reloadService(t, "api:\n  timeout: 15s\n", env, flags, false)
	env[0] = "MOTHDEX_INTERFACE_PAGE_SIZE=99"
	flags["download.concurrency"] = "6"
	file.set("api:\n  timeout: 15000ms\ninterface:\n  page_size: 20\ndownload:\n  concurrency: 3\n", nil)
	got, err := s.ReloadConfig(context.Background())
	if err != nil || !slices.Contains(got.Overridden, "interface.page_size") || !slices.Contains(got.Overridden, "download.concurrency") || len(got.Applied)+len(got.Pending)+len(got.NeedsRestart) != 0 {
		t.Fatalf("%+v %v", got, err)
	}
	requireSetting(t, s, "interface.page_size", 30, false)
	requireSetting(t, s, "download.concurrency", 4, false)
	got, err = s.ReloadConfig(context.Background())
	if err != nil || len(got.Overridden) != 0 {
		t.Fatalf("unchanged shadowed value: %+v %v", got, err)
	}
	file.set("interface:\n  page_size: 30\ndownload:\n  concurrency: 4\n", nil)
	got, err = s.ReloadConfig(context.Background())
	if err != nil || len(got.Overridden) != 0 {
		t.Fatalf("file equals effective: %+v %v", got, err)
	}
}

type reloadCloser struct{ closed bool }

func (c *reloadCloser) Close() error { c.closed = true; return nil }

func TestReloadIdleAndAdmissionBeforePendingApply(t *testing.T) {
	s, file := reloadService(t, "interface:\n  confirm_downloads: false\n", nil, nil, false)
	closed := &reloadCloser{}
	d := &downloads{roots: map[string]*rootEntry{"fake": {closers: []io.Closer{closed}}}, jobs: map[JobID]*JobSnapshot{"old": {ID: "old", State: StateQueued}}, meta: map[JobID]jobMeta{}, active: 1, settings: s.settings.Load}
	s.dl = d
	file.set("download:\n  concurrency: 3\ninterface:\n  confirm_downloads: true\n", nil)
	got, err := s.ReloadConfig(context.Background())
	if err != nil || !slices.Contains(got.Pending, "download.concurrency") || !slices.Contains(got.Applied, "interface.confirm_downloads") {
		t.Fatalf("%+v %v", got, err)
	}
	requireSetting(t, s, "download.concurrency", 2, true)
	requireSetting(t, s, "interface.confirm_downloads", true, false)
	if d.downloadConfigLocked().Confirm || closed.closed {
		t.Fatal("changed cached downloader while active")
	}
	// Reverting clears pending state; it is derived from desired versus running.
	file.set("interface:\n  confirm_downloads: false\n", nil)
	reverted, err := s.ReloadConfig(context.Background())
	if err != nil || len(reverted.Pending) != 0 {
		t.Fatalf("revert: %+v %v", reverted, err)
	}
	requireSetting(t, s, "download.concurrency", 2, false)
	file.set("download:\n  concurrency: 3\ninterface:\n  confirm_downloads: true\n", nil)
	if _, err := s.ReloadConfig(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Simulate collect having released d.mu before its idle callback. Admission
	// wins reloadMu in that window and registers another queued job with old values.
	collected, release := make(chan struct{}), make(chan struct{})
	d.onIdle = func() { close(collected); <-release; s.applyPendingIdle() }
	results := make(chan proxy.Result, 1)
	results <- proxy.Result{State: StateCanceled}
	finished := make(chan struct{})
	go func() { d.collect("old", results); close(finished) }()
	<-collected
	s.reloadMu.Lock()
	d.mu.Lock()
	d.active++
	d.jobs["new"] = &JobSnapshot{ID: "new", State: StateQueued}
	d.mu.Unlock()
	s.reloadMu.Unlock()
	close(release)
	<-finished
	requireSetting(t, s, "download.concurrency", 2, true)
	if closed.closed {
		t.Fatal("closed root with newly admitted job")
	}
	d.mu.Lock()
	d.active--
	d.mu.Unlock()
	s.applyPendingIdle()
	requireSetting(t, s, "download.concurrency", 3, false)
	if !closed.closed || len(d.roots) != 0 || !d.downloadConfigLocked().Confirm {
		t.Fatal("idle swap did not rebuild cached downloader config")
	}
}

func TestReloadOverwriteRequiresStartupForce(t *testing.T) {
	t.Run("first repair reload rejects overwrite atomically", func(t *testing.T) {
		file := &reloadFile{data: "download:\n  on_exists: overwrite\n"}
		s := newSvc(t, &fakeClient{}, func(o *Options) { o.Config = ConfigSource{File: "fake.yaml", ReadFile: file.read} })
		if _, err := s.ReloadConfig(context.Background()); code(err) != CodeInvalidConfig || s.settings.Load() != nil {
			t.Fatalf("first failed reload published a snapshot: %v", err)
		}
	})
	for _, force := range []bool{false, true} {
		t.Run(map[bool]string{false: "no force", true: "force"}[force], func(t *testing.T) {
			s, file := reloadService(t, "", nil, nil, force)
			before := s.settings.Load()
			file.set("download:\n  on_exists: overwrite\n", nil)
			result, err := s.ReloadConfig(context.Background())
			if !force {
				if code(err) != CodeInvalidConfig || s.settings.Load() != before {
					t.Fatalf("unsafe overwrite: %+v %v", result, err)
				}
			} else {
				if err != nil || !slices.Contains(result.Applied, "download.on_exists") {
					t.Fatalf("%+v %v", result, err)
				}
			}
		})
	}
}

// Regression: these startup limits previously disappeared between compose and proxy.New.
func TestStartupDownloadFileSizeIsHonored(t *testing.T) {
	for _, snapshot := range []bool{false, true} {
		t.Run(map[bool]string{false: "env", true: "startup snapshot"}[snapshot], func(t *testing.T) {
			dc := DownloadConfig{MaxFileSize: 1024, MaxAttempts: 2}
			var options []func(*Options)
			if snapshot {
				file := filepath.Join(t.TempDir(), "config.yaml")
				if err := os.WriteFile(file, []byte("download:\n  max_file_size: 1KiB\n  max_attempts: 2\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				initial, err := config.Load(config.Options{File: file})
				if err != nil {
					t.Fatal(err)
				}
				dc = DownloadConfig{MaxFileSize: 4096, MaxAttempts: 5}
				options = append(options, func(o *Options) { o.Config = ConfigSource{File: file, Initial: &initial} })
			}
			r := newDLRigEnv(t, dc, nil, options...)
			// A retryable server error exercises max_attempts; 404 has its own budget.
			r.srv.Script("/f/missing", fakeproxy.ServerError(503))
			batch := r.run(t, "game", "bad")
			if batch.Failed != 2 || len(batch.Jobs) != 2 {
				t.Fatalf("startup limits ignored: %+v", batch)
			}
			for _, job := range batch.Jobs {
				wantCode, wantAttempts := string(proxy.CodeSizeMismatch), 0
				if job.Slug == "bad" {
					wantCode, wantAttempts = string(proxy.CodeUpstream), 2
				}
				if job.Err == nil || job.Err.Code != wantCode || job.Attempt != wantAttempts {
					t.Fatalf("%s: %+v, want %s after %d attempts", job.Slug, job, wantCode, wantAttempts)
				}
			}
		})
	}
}

func TestReloadRaceReaders(t *testing.T) {
	s, file := reloadService(t, "", nil, nil, false)
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			for range 40 {
				if _, err := s.ConfigList(); err != nil {
					t.Error(err)
				}
				if _, err := s.ConfigGet("download.prefer.formats"); err != nil {
					t.Error(err)
				}
			}
		})
	}
	for i := range 30 {
		if i%2 == 0 {
			file.set("download:\n  prefer:\n    formats: [zip]\ninterface:\n  page_size: 20\n", nil)
		} else {
			file.set("", nil)
		}
		if _, err := s.ReloadConfig(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	wg.Wait()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	before := s.settings.Load()
	if _, err := s.ReloadConfig(ctx); !errors.Is(err, context.Canceled) || s.settings.Load() != before {
		t.Fatalf("canceled reload: %v", err)
	}
}
