### Fixed

- T-122b: Keep logs, Shell and TUI usage errors in stable English JSON while translating human output; missing translation keys fall back cleanly.
- T-122b: Show readable API error messages with failing HTTP status (not an application error at HTTP 200) and safe redirect target metadata, suppressing configured API hosts and related domains, including siblings.
- T-122b: Keep read, YAML and write failures distinct without exposing paths; give unsupported config versions a preservation/official-installer hint and localize repair warnings. Translate unknown setting errors.
