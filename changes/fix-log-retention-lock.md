### Fixed

- T-125: log retention and `mothdex logs clear` no longer delete the session log of a process that is still running
  (logs.md section 4). `sessions/` may hold more than `log.sessions_keep` files until those processes end.
- `mothdex logs clear` that cannot delete a file now says how many it did delete, with a hint that fits
  (`error.details.removed` under `--json`).
