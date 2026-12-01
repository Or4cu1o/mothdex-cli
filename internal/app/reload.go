package app

import (
	"context"
	"reflect"
	"slices"

	"github.com/Or4cu1o/mothdex-cli/internal/config"
)

// ReloadResult separates applied changes, deferred idle changes, restart changes,
// and edited file values shadowed by the startup environment or flags.
type ReloadResult struct {
	Applied, Pending, NeedsRestart, Overridden []string
}

type settingsSnapshot struct {
	running, desired, file config.Result
	downloaderConfirm      bool // cached downloaders adopt this live key only at idle
}

func newSettingsSnapshot(res config.Result) *settingsSnapshot {
	return &settingsSnapshot{running: res.Clone(), desired: res.Clone(), file: res.FileLayer(), downloaderConfirm: res.Config.Interface.ConfirmDownloads}
}

func snapshotKeys(a, b config.Result) []string {
	keys := make([]string, 0)
	seen := make(map[string]bool)
	for _, res := range []config.Result{a, b} {
		for _, value := range res.Settings() {
			if !seen[value.Key] {
				keys = append(keys, value.Key)
				seen[value.Key] = true
			}
		}
	}
	// Both Results begin with the schema keys; pending folder additions retain
	// the existing ConfigList ordering among dynamic keys.
	slices.Sort(keys[len(config.Specs()):])
	return keys
}

func sameSetting(a, b config.Result, key string) bool {
	av, _ := a.Get(key)
	bv, _ := b.Get(key)
	return reflect.DeepEqual(av.Value, bv.Value)
}

func (snap *settingsSnapshot) setting(key string) (Setting, error) {
	value, err := snap.running.Get(key)
	if err != nil {
		return value, ConfigError(err)
	}
	desired, _ := snap.desired.Get(key)
	value.Pending = desired.Source != config.SourceEnv && desired.Source != config.SourceFlag && !sameSetting(snap.running, snap.desired, key)
	return value, nil
}

// ReloadConfig validates every layer before publishing any change. The captured
// startup environment, flags and overwrite grant remain authoritative.
func (s *Service) ReloadConfig(ctx context.Context) (ReloadResult, error) {
	s.reloadMu.Lock()
	defer s.reloadMu.Unlock()
	if err := ctx.Err(); err != nil {
		return ReloadResult{}, wrap(err)
	}
	old := s.settings.Load()
	if old == nil {
		// Repair-only services have no startup snapshot. Build a candidate without
		// publishing it: even a first, rejected reload must leave the pointer alone.
		var err error
		old, err = s.readConfigSnapshot()
		if err != nil {
			return ReloadResult{}, err
		}
	}
	desired, err := config.Load(config.Options{File: s.cfg.File, ReadFile: s.cfg.ReadFile, Environ: s.cfg.Environ, Flags: s.cfg.Flags, Force: s.cfg.Force})
	if err != nil {
		return ReloadResult{}, ConfigError(err)
	}
	if err := ctx.Err(); err != nil {
		return ReloadResult{}, wrap(err)
	}
	desired = desired.WithStartupSelections(s.cfg.Selections)
	next := &settingsSnapshot{running: old.running, desired: desired, file: desired.FileLayer(), downloaderConfirm: old.downloaderConfirm}
	var result ReloadResult
	var live, unchanged []string
	for _, key := range snapshotKeys(old.running, desired) {
		value, _ := desired.Get(key)
		if value.Source == config.SourceEnv || value.Source == config.SourceFlag {
			if !sameSetting(old.file, next.file, key) && !sameSetting(next.file, old.running, key) {
				result.Overridden = append(result.Overridden, key)
			}
			continue
		}
		if sameSetting(old.running, desired, key) {
			unchanged = append(unchanged, key)
			continue
		}
		class, _ := config.ReloadClassFor(key)
		switch class {
		case config.ReloadLive:
			live = append(live, key)
			result.Applied = append(result.Applied, key)
		case config.ReloadIdle:
			result.Pending = append(result.Pending, key)
		case config.ReloadRestart:
			result.NeedsRestart = append(result.NeedsRestart, key)
		}
	}
	next.running = old.running.MergeKeys(desired, append(live, unchanged...))
	if s.dl != nil {
		s.dl.mu.Lock()
		defer s.dl.mu.Unlock()
	}
	if s.dl == nil || s.dl.active == 0 {
		next = s.applyIdleLocked(next)
		result.Applied = append(result.Applied, result.Pending...)
		result.Pending = nil
	}
	s.settings.Store(next)
	return result, nil
}

// applyIdleLocked requires reloadMu and, when enabled, downloads.mu. It only
// closes cached roots after rechecking that queued and active jobs are absent.
func (s *Service) applyIdleLocked(snap *settingsSnapshot) *settingsSnapshot {
	var keys []string
	for _, key := range snapshotKeys(snap.running, snap.desired) {
		class, _ := config.ReloadClassFor(key)
		if class == config.ReloadIdle && !sameSetting(snap.running, snap.desired, key) {
			keys = append(keys, key)
		}
	}
	confirm := snap.running.Config.Interface.ConfirmDownloads
	if len(keys) == 0 && confirm == snap.downloaderConfirm {
		return snap
	}
	if s.dl != nil {
		for _, entry := range s.dl.roots {
			for _, closer := range entry.closers {
				_ = closer.Close()
			}
		}
		clear(s.dl.roots)
	}
	next := *snap
	next.running = snap.running.MergeKeys(snap.desired, keys)
	next.downloaderConfirm = confirm
	return &next
}

func (s *Service) applyPendingIdle() {
	s.reloadMu.Lock()
	defer s.reloadMu.Unlock()
	s.applyPendingIdleLocked()
}

func (s *Service) applyPendingIdleLocked() {
	snap := s.settings.Load()
	if snap == nil || s.dl == nil {
		return
	}
	s.dl.mu.Lock()
	defer s.dl.mu.Unlock()
	if s.dl.active != 0 {
		return
	}
	next := s.applyIdleLocked(snap)
	if next != snap {
		s.settings.Store(next)
	}
}

func (s *Service) defaultPreference() Preference {
	if snap := s.settings.Load(); snap != nil {
		pref := snap.running.Config.Download.Prefer
		if pref.Size == "none" {
			pref.Size = ""
		}
		return Preference{Languages: slices.Clone(pref.Languages), Formats: slices.Clone(pref.Formats), Sources: slices.Clone(pref.Sources), Size: SizePref(pref.Size)}
	}
	return s.o.Prefer
}

// downloadConfigLocked combines process-lifetime grants and paths with the
// running idle settings. Caller holds downloads.mu.
func (d *downloads) downloadConfigLocked() DownloadConfig {
	out := d.env.Download
	if d.settings == nil {
		return out
	}
	snap := d.settings()
	if snap == nil {
		return out
	}
	cfg := snap.running.Config.Download
	out.Concurrency = cfg.Concurrency
	out.MaxAttempts = cfg.MaxAttempts
	retries := cfg.NotFoundRetries
	out.NotFoundRetries = &retries
	out.FirstByteTimeout = cfg.FirstByteTimeout
	out.IdleTimeout = cfg.IdleTimeout
	out.MaxFileSize = cfg.MaxFileSize
	out.OnExists = cfg.OnExists
	out.SkipVerify = !cfg.Verify
	out.Confirm = snap.downloaderConfirm
	return out
}

func retryLimit(value *int) int {
	if value == nil {
		return -1
	}
	return *value
}
