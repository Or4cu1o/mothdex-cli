### Fixed

- T-123: a panic in a TUI background command now writes the crash file and its log line, as a panic in the foreground
  does.
- T-123: after a panic the TUI exits 1 and shows the ref that the crash file holds. It used to exit 130, as for an
  interrupt, and showed no ref.
- T-123: the TUI shows the more precise message and hint that an error names, as the command line does, instead of
  only the ones of its code.
- T-123 (#123): the TUI shows the result of a history export wherever you are, also after Esc leaves History while the
  file is being written.
