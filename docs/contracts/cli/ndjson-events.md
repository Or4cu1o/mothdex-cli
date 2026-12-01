# Contract: NDJSON event stream (`--events`)

Status: draft v1 (T-132, issue #117) · Owner: Alicerce · Implementer: Forja (T-137) · Risk: Medium (output projection; no downloader change)
Extends [`cli-output.md`](cli-output.md). Resolves OQ-OUT-1 (the deferred `download --json-events`).

## 1. Flag and scope

- `--events` is a global boolean flag next to `--json`. It is not `--output ndjson`, because `-o/--output` is already
  the destination folder of `download` and `logs`.
- Commands that emit events: `search` and `download` (including `download --search`). Any other command with
  `--events` fails with `usage` (exit 2), reported as a single `error` line (§3).
- `--events` with `--json` fails with `usage` (exit 2): a command writes one format to stdout, never two.
- Like `--json`, `--events` makes the run non-interactive: when a prompt would be needed, the run fails with
  `confirmation_required` unless `-f/--force` is given.
- stderr follows the `--json` rule: warnings and errors only, never progress bars. `-q/--quiet` reduces stderr to
  errors. **It never removes events**: the stream on stdout is the result.
- `-e/--export` still works and writes its file as usual. The stream does not change.

## 2. Framing, ordering and flush

- stdout carries only events: one JSON object per line, UTF-8, `\n`-terminated, no blank lines, no BOM. A line never
  contains a raw newline, because the encoder escapes it.
- Each line is written with a single `write` call under a mutex and flushed at once. stdout is not block-buffered, so a
  pipe reader sees each line as soon as it is written.
- `seq` starts at 1 and goes up by 1 on every line. The last line is exactly one terminal event, `done` or `error`,
  and nothing follows it.
- `start` is the first line of every run that begins: for `search` once the query is validated, for `download` once
  `Enqueue` has returned the job ids. A run that fails earlier writes only the `error` line, with no `start`. This
  covers flag parsing, an unsupported command, `--json` together with `--events`, entry or link resolution, and
  `confirmation_required`. An `error` without a `start` means nothing was downloaded.
- The events of one job keep their own order. Its `job_end` follows all of its `progress` lines. With
  `download.concurrency` > 1, lines of different jobs interleave.
- If writing to stdout fails (a closed pipe, for example), the run is canceled. On Unix, `cmd` registers
  `signal.Notify` for `SIGPIPE`, so the write returns `EPIPE` instead of the process dying with 141; any write error
  counts, on every OS. After the failure: jobs end `Canceled`, history is written,
  the exit code is 130, and nothing more is written to stdout.

## 3. Events (schema v1)

Fields on every line: `schema_version` (1), `seq`, `ts` (RFC 3339 UTC in milliseconds, from the injected clock),
`type` and `command`. Each type adds the fields below.

| `type` | When | Fields |
|---|---|---|
| `start` | first line | `cli_version`. For `search`: `query` (same shape as `data.query`). For `download`: `jobs: [{job, slug, link_index, filename, catalog_size}]`, where `filename` is the planned name (sanitized catalog `link.filename`, same sanitizer as the downloader). The final name can differ (collision, `on_exists`), and `job_end.filename` is the authority. `catalog_size` is `null` when unknown |
| `progress` | `download` only: every state change of a job, plus `transferring` updates throttled to 4/s per job (downloader §7) | `job`, `slug`, `state`, `attempt`, `bytes`, `total`, `rate_bps`, `cause` |
| `job_end` | `download` only: once per job, at its terminal state | `job` plus the object from `data.jobs[]` (cli-output §3) |
| `warning` | each warning also printed on stderr | `message`: the same string as the matching `warnings[]` entry. Warnings have no codes yet. A later `code` field is additive |
| `done` | last line, the run succeeded (exit 0) | `exit_code` (0), `data`, `meta`, `warnings` (same as the `--json` envelope) |
| `error` | last line, the run failed | `exit_code`, `error` (the envelope's error object, `ref` included), `data` (`null`, or partial `{jobs}` for a batch), `meta`, `warnings` |

- `job` is the job's 1-based position in `start.jobs` and `data.jobs`, in **enqueue order** (the order of the ids
  `Enqueue` returned, not `Started`). It stays the same for the whole run. Only the CLI output is reordered;
  `Service.Jobs` and `Wait` keep their order.
- `state` is the downloader state string (`internal/proxy`). Values: `queued`, `preflight`, `connecting`, `warming`,
  `transferring`, `retry_wait`, `verifying`, `finalizing`. The terminal states (`done`, `skipped`, `failed`, `canceled`)
  appear only in `job_end.state`.
- `attempt` starts at 1. A `retry_wait` line comes before the next attempt's `connecting` line, which has
  `attempt + 1`. `bytes` counts the current attempt. `total` is the pinned `Content-Length` once known, else
  `catalog_size`, else `null`. `rate_bps` is an integer, or `null` when the downloader reports 0 (unknown). `total` and `catalog_size` likewise use
  `null`, never 0, for unknown. `cause` is `null` except on `retry_wait`, where it
  is `{code, message}` with an app error code and the app's English message, never the wrapped cause chain (cli-output §4: `network`, `rate_limited`, `upstream`,
  `size_mismatch`, `integrity`…).
- A partial batch ends with `error`: `exit_code` 7, and `error.code` is the first failure's code. An interruption ends
  with `error`, code `canceled`, exit 130 (it wins over 7). A `skipped` job counts as success.
- The process exit code always equals the terminal line's `exit_code`.

```json
{"schema_version":1,"seq":4,"ts":"2026-12-01T12:00:03.250Z","type":"progress","command":"download","job":1,"slug":"abc","state":"retry_wait","attempt":1,"bytes":1048576,"total":73400320,"rate_bps":null,"cause":{"code":"network","message":"connection reset"}}
```

## 4. Untrusted catalog text

Titles, filenames, source names, extras and every other API string reach the stream raw, as in `--json`. They are
escaped so that a line is safe to print on a terminal **and** decodes back to the exact value:

- The encoder escapes C0 (by JSON rules), C1 (U+0080–U+009F) and every `Cf` rune (bidi controls, zero-width, BOM)
  as `\uXXXX`, plus U+2028 and U+2029. This is the `--json` encoder with `Cf` added.
- `filename` is always the sanitized name. `raw_filename` appears only in `job_end`, as in `data.jobs[]`.
- `type`, `state`, `code` and the keys are fixed ASCII. `message` is English and never repeats catalog text unescaped.
  Consumers that display catalog fields must still strip controls themselves (cli-output §1).

## 5. Compatibility

Additive changes keep `schema_version: 1`: new fields, new event types, new states, new commands. Consumers must
ignore unknown fields and unknown `type` values. Renaming, removing or retyping a field, or changing the framing and
ordering rules of §2, bumps the version.

## 6. App projection (T-137)

The CLI needs three fields that the app snapshot (`internal/app/downloads.go`) does not carry today. They are added as
**new** `JobSnapshot` fields, so `Name` and `Err` keep their meaning for the TUI and GUI:

- `PlannedName` and `CatalogSize`, set in `register`. `PlannedName` comes from the downloader's shared sanitizer. It is
  never inferred.
- `RetryCause *Error`, set in `onEvent` from `proxy.Event.Err` (through `wrap`) when the state is `retry_wait`, and
  cleared on the next state. `Err` stays terminal-only.

None of this changes `internal/proxy`, the write, reservation or URL-policy paths, or the order of `Jobs`/`Wait`. A
change there turns this into High risk and goes back to Alicerce and Regente.

## 7. Test plan (Bigorna)

Tests decode each line and assert properties, never compare the whole stream to a stored copy. They use the fake
proxy and the injected clock and sleeper, never real time.

1. Framing (search and download, success and failure): every line decodes; `seq` is 1..n with no gaps; the first line
   is `start` (or the only line is `error` for a run that never began); exactly one terminal line, and it is last; the process exit code equals its `exit_code`.
2. Retry path: a reset after some bytes gives `connecting → warming → transferring → retry_wait (cause network) →
   connecting (attempt 2) → … → job_end done`.
3. Throttle: with the fake clock, `transferring` lines of one job are ≤ 4/s, and every state change still appears.
4. Batch: concurrency 2, one job fails. Per-job order holds, there is one `job_end` per job, and the run ends in
   `error` with exit 7. A SIGINT mid-batch ends in `error canceled` with exit 130.
5. Untrusted text: a title with ESC, U+0085, U+202E and U+200B. The raw line contains no such byte sequence, and the
   decoded value equals the input.
6. Flags: `--events --json` gives exit 2 and one `error usage` line; `--events info` does the same. With `-q`, stdout
   stays the same and stderr has errors only. A needed prompt without `-f` gives `confirmation_required`.
7. Broken pipe: stdout closed after `start` cancels the run, history records are written, and the exit code is 130.

## Implementation notes (T-137b)

- `job_end` remains immediate for each job; it is never deferred until `Wait`. A burst of completed jobs may share
  records from one history read. Backlog (Crivo S1): per-job history scan O(jobs x history) in `--events job_end`;
  fix by carrying crc and hash in `proxy.Result` (High) or a history tail reader.
- On Unix, closing stdout before launching the CLI (for example, `>&-`) differs from closing a pipe while the CLI
  runs. The pinned Go 1.27 runtime checks descriptors 0, 1 and 2 before package initialization and opens any closed
  descriptor on `/dev/null` (`runtime/fds_unix.go`, `checkfds`). Writes then succeed and may exit 0; the descriptor
  cannot be reused by a log, history or lock file opened later. A closed pipe still produces a write error and exit
  130 in event mode. The T-137b Linux reproduction found no protocol output in the isolated log, lock or cache files.
- Backlog — Ensaio S1: U+007F (DEL) currently remains literal in both event and `--json` output. This compatibility
  gap is recorded for a separate escaping-contract decision; T-137b does not change DEL encoding.
