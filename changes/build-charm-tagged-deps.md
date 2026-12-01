### Changed

- T-133b: `charm.land/bubbletea/v2` v2.1.2 to v2.2.0 and `charmbracelet/x/ansi` v0.11.10 to v0.12.0 (#127). From
  upstream's fixes: if a write to the terminal failed, the TUI now reports it when it ends and exits with code 1
  (before: code 0, no message), and a quit shortly after a terminal query may wait up to half a second for the reply.
  `--help` output is unchanged.
