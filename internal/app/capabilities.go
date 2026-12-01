package app

import (
	"context"
	"errors"

	"github.com/Or4cu1o/mothdex-cli/internal/config"
)

// History lists the transfer history, newest first (history.Filter{Failed} for --failed).
func (s *Service) History(ctx context.Context, f HistoryFilter) ([]HistoryRecord, error) {
	if s.hist == nil {
		return nil, newError(CodeInternal, "history is not enabled")
	}
	recs, err := s.hist.List(ctx, f)
	return recs, wrap(err)
}

// CacheStats reports items and bytes per namespace.
func (s *Service) CacheStats() (CacheStats, error) {
	st, err := s.o.Cache.Stats()
	return st, wrap(err)
}

// CacheClear empties the given namespaces; none means all evictable ones (never session or state).
func (s *Service) CacheClear(ns ...string) error {
	if err := s.o.Cache.Clear(ns...); err != nil {
		return &Error{Code: CodeInvalidRequest, Message: "cannot clear the cache namespace", Cause: err}
	}
	return nil
}

// ConfigSource says where settings come from.
type ConfigSource struct {
	File       string                       // config file path ("" = none)
	Environ    []string                     // KEY=VALUE, as os.Environ()
	Flags      map[string]string            // config key -> raw value from command flags
	Selections config.StartupSelections     // captured raw startup selectors
	Force      bool                         // startup overwrite grant, never promoted by reload
	ReadFile   func(string) ([]byte, error) // optional file reader for tests
	Initial    *config.Result               // exact validated startup result from composition
}

// configSnapshot initializes repair-only services with Force so a stored overwrite can
// still be shown and fixed. Normal composition supplies the exact startup result.
func (s *Service) configSnapshot() (*settingsSnapshot, error) {
	if snap := s.settings.Load(); snap != nil {
		return snap, nil
	}
	s.reloadMu.Lock()
	defer s.reloadMu.Unlock()
	return s.configSnapshotLocked()
}

func (s *Service) configSnapshotLocked() (*settingsSnapshot, error) {
	if snap := s.settings.Load(); snap != nil {
		return snap, nil
	}
	snap, err := s.readConfigSnapshot()
	if err != nil {
		return nil, err
	}
	s.settings.Store(snap)
	return snap, nil
}

func (s *Service) readConfigSnapshot() (*settingsSnapshot, error) {
	res, err := config.Load(config.Options{File: s.cfg.File, ReadFile: s.cfg.ReadFile, Environ: s.cfg.Environ, Flags: s.cfg.Flags, Force: true})
	if err != nil {
		return nil, ConfigError(err)
	}
	return newSettingsSnapshot(res.WithStartupSelections(s.cfg.Selections)), nil
}

// ConfigGet returns the running value, source and computed pending status.
func (s *Service) ConfigGet(key string) (Setting, error) {
	snap, err := s.configSnapshot()
	if err != nil {
		return Setting{}, err
	}
	return snap.setting(key)
}

// ConfigList returns the running values, including pending dynamic folder keys.
func (s *Service) ConfigList() ([]Setting, error) {
	snap, err := s.configSnapshot()
	if err != nil {
		return nil, err
	}
	out := make([]Setting, 0)
	for _, key := range snapshotKeys(snap.running, snap.desired) {
		value, err := snap.setting(key)
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}

// ConfigSchema lists every key with its kind, allowed values, range and environment variable, in
// `config list` order. It reads no file, so it works with a broken configuration.
func (s *Service) ConfigSchema() []SettingSpec { return config.Specs() }

// ConfigSet validates and writes key=value to the config file atomically.
func (s *Service) ConfigSet(key, value string) error {
	if s.cfg.File == "" {
		return newError(CodeInvalidConfig, "there is no config file path")
	}
	return ConfigError(config.Set(s.cfg.File, key, value))
}

// ConfigReset removes a key (or "all") from the config file.
func (s *Service) ConfigReset(key string) error {
	if s.cfg.File == "" {
		return newError(CodeInvalidConfig, "there is no config file path")
	}
	return ConfigError(config.Reset(s.cfg.File, key))
}

// ConfigError maps a config.Error to the stable codes: an unknown key is a usage error, any other
// bad value or file is invalid_config (both exit 2).
func ConfigError(err error) error {
	if err == nil {
		return nil
	}
	var ce *config.Error
	if errors.As(err, &ce) {
		e := &Error{Code: ce.Code(), Message: ce.Reason, Cause: err, Args: map[string]any{"key": ce.Key, "value": ce.Value, "source": firstNonEmpty(string(ce.Source), "config set"), "detail": ce.Reason}}
		if ce.Kind == config.KindUnreadable {
			e.Message = "The configuration file could not be read, parsed or written."
			e.Args["message_key"] = "errors.invalid_config.file_message"
			e.Args["hint_key"] = "errors.invalid_config.file_hint"
			delete(e.Args, "detail")
			switch ce.FileOperation {
			case config.FileRead:
				e.Message = "The configuration file could not be read."
				e.Args["message_key"] = "errors.invalid_config.file_read_message"
				e.Args["hint_key"] = "errors.invalid_config.file_read_hint"
			case config.FileParse:
				e.Message = "The configuration file contains invalid YAML."
				e.Args["message_key"] = "errors.invalid_config.file_parse_message"
				e.Args["hint_key"] = "errors.invalid_config.file_parse_hint"
			case config.FileWrite:
				e.Message = "The configuration file could not be written."
				e.Args["message_key"] = "errors.invalid_config.file_write_message"
				e.Args["hint_key"] = "errors.invalid_config.file_write_hint"
			}
		}
		if ce.Kind == config.KindNewerSchema {
			e.Message = "The configuration file requires a newer version of Mothdex."
			e.Args["message_key"] = "errors.invalid_config.newer_schema_message"
			e.Args["hint_key"] = "errors.invalid_config.newer_schema_hint"
			e.Args["install_command"] = InstallCommand()
		}
		if ce.Kind == config.KindUnknownKey {
			e.Args["message_key"] = "errors.usage.unknown_setting"
		}
		return e
	}
	return wrap(err)
}

// ActiveProfile is the profile resolved at startup.
func (s *Service) ActiveProfile() ProfileInfo {
	s.profMu.RLock()
	defer s.profMu.RUnlock()
	return s.profile
}

// DetectProfile re-runs detection for `profile detect`.
func (s *Service) DetectProfile(ctx context.Context) (ProfileInfo, error) {
	if s.detect == nil {
		return s.ActiveProfile(), nil
	}
	info, err := s.detect(ctx)
	if err != nil {
		return ProfileInfo{}, wrap(err)
	}
	s.profMu.Lock()
	s.profile = info
	s.profMu.Unlock()
	return info, nil
}
