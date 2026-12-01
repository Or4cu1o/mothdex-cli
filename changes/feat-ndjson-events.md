### Added

- T-137 (#117): `--events` streams schema v1 NDJSON for search and download, including progress,
  per-job results, warnings and the terminal JSON result; closed output pipes cancel with exit 130.

### Fixed

- T-137b: invalid boolean values for `--events` and `--json` still produce machine-readable usage errors;
  event headers begin with schema version, sequence, timestamp and type. Completed-job bursts reuse a history
  read while keeping each `job_end` immediate.
- T-137c: `--json` applies to every flag error, including when the invalid flag comes before `--json`
  on the command line.
