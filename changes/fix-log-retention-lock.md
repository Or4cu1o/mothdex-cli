### Fixed

- T-125: log retention and `mothdex logs clear` no longer delete the session log of a process that is still running
  (logs.md section 4). `sessions/` may hold more than `log.sessions_keep` files until those processes end.
