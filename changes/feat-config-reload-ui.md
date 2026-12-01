### Added

- T-139e: **Reload configuration** in the TUI Settings (row or `r`) and the GUI Settings reads the file again and lists
  what applied now, what applies when the queue is empty, what applies on next start and what the environment or a
  flag overrides; a refused file shows the error and its hint, and the running values stay (cli#121).

### Changed

- T-139e: Settings in the TUI and the GUI marks a value that still waits as pending and says when it applies, in place
  of the old "applies on next start" notes. The language, the color, the link preference and the other live settings
  apply in the running session.

### Fixed

- T-139e: the GUI reloads with the session context, and takes changes to the preferred formats and sources without a
  restart.
