### Added

- T-139b: Add explicit service configuration reloads with atomic settings snapshots, live and idle application,
  restart and override reporting, and computed pending settings. Configuration setters remain save-only.

### Fixed

- T-139b: Honor startup download retry, timeout and file-size settings when building downloaders.

- T-139c: Reload saved settings in the Shell, TUI and GUI, and distinguish a saved value whose reload failed.
