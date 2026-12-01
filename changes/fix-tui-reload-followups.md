### Fixed

- T-139f: in the TUI, the answer of **Reload configuration** no longer closes an editor or a question opened while it
  was on its way; a toast says the result instead, as in the GUI.
- T-139f: while a setting is pending, jobs that end together make the TUI read the settings once, after the last one,
  instead of once for each.
