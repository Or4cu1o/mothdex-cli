# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.0] - 2026-12-01

### Added

- T-135: `mothdex-gui.exe` shows the Mothdex icon in Windows Explorer (#132). The release build embeds it as a Windows
  resource, and the release check fails if the executable does not carry the committed icon.
- T-139b: Add explicit service configuration reloads with atomic settings snapshots, live and idle application,
  restart and override reporting, and computed pending settings. Configuration setters remain save-only.
- T-139e: **Reload configuration** in the TUI Settings (row or `r`) and the GUI Settings reads the file again and lists
  what applied now, what applies when the queue is empty, what applies on next start and what the environment or a
  flag overrides; a refused file shows the error and its hint, and the running values stay (cli#121).
- T-137 (#117): `--events` streams schema v1 NDJSON for search and download, including progress,
  per-job results, warnings and the terminal JSON result; closed output pipes cancel with exit 130.
- T-138: ROCKNIX and muOS profiles and installer support (#115). Both are unconfirmed: built from the systems'
  sources, not tried on a device. On ROCKNIX the installer writes the Port into `/storage/roms/ports`, which the system
  keeps world-writable, only as root and after its checks pass, and warns that whoever can write there can replace it.
- T-138: the profile field `roms.scanned_roots` lists further ROM roots where launcher folders are refused.

### Changed

- T-133b: `charm.land/bubbletea/v2` v2.1.2 to v2.2.0 and `charmbracelet/x/ansi` v0.11.10 to v0.12.0 (#127). From
  upstream's fixes: if a write to the terminal failed, the TUI now reports it when it ends and exits with code 1
  (before: code 0, no message), and a quit shortly after a terminal query may wait up to half a second for the reply.
  `--help` output is unchanged.
- T-139e: Settings in the TUI and the GUI marks a value that still waits as pending and says when it applies, in place
  of the old "applies on next start" notes. The language, the color, the link preference and the other live settings
  apply in the running session.
- T-138: the folders that never receive downloads now include `heroic`, `moonlight`, `mplayer`, `scripts`, `script`,
  `port`, `apps`, `app`, `external` and `external ports`, compared ignoring case, spaces, `-`, `_` and `+`. A
  `profile.folders` override or `-o` into one of them under a ROM root now needs another folder or
  `--allow-executable`. An existing `profile.folders` override that uses one of the newly denied names is skipped with a
  warning.
- T-134: `mothdex-gui` wakes up much less while idle on Linux handhelds and with video drivers that cannot block
  (cli#125), where SDL2 was polling every millisecond: KMSDRM, offscreen and dummy, and x11 or wayland with a game
  pad open. It now looks for events every 16 ms while in use and every 50 ms after 5 seconds without one, so the
  first press after a pause can wait up to 50 ms. Windows is unchanged.

### Fixed

- T-139b: Honor startup download retry, timeout and file-size settings when building downloaders.
- T-139c: Reload saved settings in the Shell, TUI and GUI, and distinguish a saved value whose reload failed.
- T-139e: the GUI reloads with the session context, and takes changes to the preferred formats and sources without a
  restart.
- T-137b: invalid boolean values for `--events` and `--json` still produce machine-readable usage errors;
  event headers begin with schema version, sequence, timestamp and type. Completed-job bursts reuse a history
  read while keeping each `job_end` immediate.
- T-137c: `--json` applies to every flag error, including when the invalid flag comes before `--json`
  on the command line.
- T-142: `mothdex-gui` no longer exits with a panic when it asks for the cover of an entry that has none (no cover in
  the catalog, or a cover that could not be fetched); the placeholder is shown.
- T-139f: in the TUI, the answer of **Reload configuration** no longer closes an editor or a question opened while it
  was on its way; a toast says the result instead, as in the GUI.
- T-139f: while a setting is pending, jobs that end together make the TUI read the settings once, after the last one,
  instead of once for each.

### Security

- T-135e: the release build refuses a Windows icon whose SHA-256 differs from the pinned one, both when it generates
  the resource and when it verifies `mothdex-gui.exe`.
- T-140: hardening of `install.sh` on share partitions without file permissions (exFAT, FAT, NTFS): files are written
  there under random temporary names, never overwriting what already holds the name, and renamed into place. On a
  system without a working `mv -T` or `/dev/urandom` such a folder is now refused with the reason. Nothing is
  chmodded there (the mount gives the mode). A share whose mount does not make new files executable is handled as
  before: the default folder falls back to `$HOME/.local/bin`, and a `--bin-dir` is refused, now with the reason. On muOS, a `Ports`
  folder that is a symbolic link is no longer searched for old launchers.
- T-141: hardened the file writes of `mothdex upgrade`. Notices are written with their final mode: any mode is applied
  through the open file, never by path, and no mode is changed on file systems without permission bits. Writes and
  moves stay inside the install folder.

## [0.2.1] - 2026-11-30

### Changed

- T-124: CI lints the Windows files with the `gui` tag and runs the `gui` tagged tests on Linux and Windows.
- T-124: a generic release checklist for 0.2.x and later (`docs/release-checklist.md`).
- T-125b: the hint of a partial `mothdex logs clear`, and `mothdex help logs`, mention that a run with sudo can leave
  log files the user cannot open.

### Fixed

- T-122: Translate CLI usage details into Portuguese, retain readable English JSON error messages, and place update privacy guidance after the configuration table.
- T-122: Use the invoked program name in CLI help and update notices; share configuration error mapping so composition preserves the error detail and source.
- T-123: a `mothdex-gui` that exits 8 no longer reports the code `internal`: it says `sdl_unavailable` or
  `no_display`, with what to do. SDL starting with another driver than `--driver` asked for, and a failure after the
  window and its renderer exist, now exit 1 (`internal`) instead of 8. A driver that SDL cannot start still exits 8
  (`no_display`).
- T-123: `SDL_VIDEO_DRIVER` (the SDL3 name) no longer turns the no-display check off when SDL2 did not read it, so the
  GUI does not run unseen. `SDL_VIDEODRIVER` and `SDL_VIDEO_DRIVER` count when they name the driver SDL chose.
- T-124: uninstall removes the `.mothdex-update.lock` file that `mothdex upgrade` leaves in the install folder.
- T-124: without a valid install state, a reinstall adopts the shortcut that is provably its own instead of creating
  `mthd` beside it, removes any other default shortcut of its own once the new state is written, and uninstall removes
  them (never a PATH entry).
- T-124: a reinstall that installs the GUI no longer removes notices from a `mothdex-licenses` folder that holds an
  entry the installer did not write: the whole folder stays as it is, with a warning. `--no-gui`, a release the machine
  is not eligible for and uninstall still remove the known notices and keep the other entries, with a warning.
- T-124: when the install state cannot be written, the installers remove the shortcut that run created and keep the
  previous one.
- T-122b: Keep logs, Shell and TUI usage errors in stable English JSON while translating human output; missing translation keys fall back cleanly.
- T-122b: Show readable API error messages with failing HTTP status (not an application error at HTTP 200) and safe redirect target metadata, suppressing configured API hosts and related domains, including siblings.
- T-122b: Keep read, YAML and write failures distinct without exposing paths; give unsupported config versions a preservation/official-installer hint and localize repair warnings. Translate unknown setting errors.
- T-125: log retention and `mothdex logs clear` no longer delete the session log of a process that is still running
  (logs.md section 4). `sessions/` may hold more than `log.sessions_keep` files until those processes end.
- `mothdex logs clear` that cannot delete a file now says how many it did delete, with a hint that fits
  (`error.details.removed` under `--json`).
- T-123: in the Shell, `help <command> <subcommand>` such as `help cache clear` shows the help of the subcommand
  instead of the help of the command.
- T-123: a panic in a TUI background command now writes the crash file and its log line, as a panic in the foreground
  does.
- T-123: after a panic the TUI exits 1 and shows the ref that the crash file holds. It used to exit 130, as for an
  interrupt, and showed no ref.
- T-123: the TUI shows the more precise message and hint that an error names, as the command line does, instead of
  only the ones of its code.
- T-123 (#123): the TUI shows the result of a history export wherever you are, also after Esc leaves History while the
  file is being written.
- T-121: Treat cancellation during update checks as canceled, and safely clean stale licence staging folders under the update lock, recovering a valid backup if installed notices are missing.
- T-121: Report invalid versions and channels and unmanaged installs before requiring noninteractive upgrade confirmation; clarify that a missing GUI release leaves the previous version installed.
- T-121: Cover the ownership gate for FAT and exFAT installs.
- T-129: Restore compact boolean flags and column alignment in CLI and Shell help with pflag 1.1.0, preserving explicit values such as --json=false.

### Security

- Dependencies: github.com/spf13/pflag 1.1.0, github.com/charmbracelet/x/ansi 0.11.10 (bounds CSI parameter parsing against crafted terminal text) and go.yaml.in/yaml/v3 3.0.6 (quotes a literal `<<` key); licence notices refreshed.
- T-127: Update golang.org/x/net to v0.62.0 and golang.org/x/crypto to v0.59.0 to clear GO-2026-6866, GO-2026-6860 and GO-2026-5932; retain Sigstore 1.4.0 and refresh CLI/GUI licence notices.

## [0.2.0] - 2026-11-27

### Added

- T-115: `mothdex-gui --help` lists every flag, the exit codes and the environment variables, in the interface language
  (en_us and pt_br, also es_es and ru_ru).
- T-115: `mothdex-gui --log-level debug` is a shortcut for `MOTHDEX_LOG_LEVEL`.
- T-115: `mothdex-gui` writes a session log and `latest.log`. A bad command line or a configuration that does not load
  is logged in the default log folder, so a Port with no terminal still leaves something to send.
- T-115: every error the GUI shows has a `ref`, on screen and in the log, next to its code and the log path.
- T-115: after a panic, `crash/` holds the stack and the GUI shows a screen with the ref, "Export logs" and "Quit".
- T-115: "Export logs" in Settings > About writes the zip to attach to a report and says where it is.
- T-117: `mothdex-gui` tells you when a newer version exists and, from Settings > About, updates by gamepad: it
  downloads and verifies, installs only after you confirm, and asks you to close and open it again. Nothing starts on its own, and with
  `update.check: false`, `MOTHDEX_NO_UPDATE_CHECK`, `CI` or an installation the installer does not manage there is no
  check at all.
- T-114: every error shown by the command line, the shell and the terminal UI carries a 6-character `ref` and names the log file; `--json` has it as `error.ref` and `data.jobs[].error.ref`. A panic writes a crash file under `logs/crash/`.
- T-114: `mothdex logs` (`path`, `last`, `list`, `show`, `open`, `bundle`, `clear`) and `mothdex help logs`. The bundle is a zip of at most 10 MB without tokens, the API address or the home folder.
- T-114: `docs/beta-testing.md` explains how to send an error, and the bug report form asks for the ref and the bundle.
- T-114: `version`, `completion` and the commands that read the logs keep no session; their errors go to `mothdex.log`, where `logs show --ref` finds them.
- T-114: every run of `mothdex` writes its own log under `logs/sessions/`, and the newest one also as `logs/latest.log`, at the level of the new `log.session_level` setting (`debug` by default during the beta). `log.sessions_keep` (20) sets how many sessions are kept.
- T-114: the core behind error refs, crash files and the diagnostic bundle (`docs/contracts/cli/logs.md`), ready for the command line, the terminal interfaces and the GUI.
- T-116: shared managed-install updater with pinned release discovery, archive checksums, replaceable origin verification,
  staging, version probes and rollback; shared constructor for CLI and GUI.
- T-116: `upgrade` (alias `update`) supports explicit version and channel selection, check-only and JSON output;
  background version checks have a private daily cache and opt-outs, with terminal-only CLI, shell and TUI notices.
  Failed upgrades report exit 9 with a reinstall hint; all interfaces share progress, confirmation and restart semantics.
- T-116: reject malformed state and trailing archive payloads; keep installer probes read-only. Windows updates
  accept the installer's trusted owners and record alias file IDs after both commit and rollback.
- T-116 review: keep checks read-only; accept installer-trusted FAT/exFAT mounts; bound staging and stalled downloads;
  preserve unknown state fields; retain the previous version status on staging errors. Refresh GUI notices only in
  mothdex-licenses, preserve foreign entries, and accept bounded future notices without writing or executing them.
  Forced downgrades warn before replacement, and automatic notices follow command errors.

- Install with one line: `curl ... | sh` on Linux, macOS and WSL, `irm ... | iex` in PowerShell, and a new `install.cmd` for the Command Prompt (the commands are in the README). The installers are now release assets, signed and attested with the rest, and each one installs its own release. Downloading and reading the script first still works.
- The installers create a short name for `mothdex`: `mdex`, or `mthd` when `mdex` is already taken on the machine (a hard link on Windows, a symbolic link elsewhere). They never overwrite a command or file that is not theirs. `-Alias <name>` / `--alias <name>` chooses another name, `-NoAlias` / `--no-alias` creates none, an upgrade keeps it working, and uninstall removes only the one the installer created. A shortcut left on an older binary by an interrupted upgrade is recognised and fixed, and asking for a name that is taken keeps the shortcut you have.
- The installers add the install folder to your PATH, without administrator rights. On Windows it goes into the user `Path` (nothing else in it is rewritten) and into the current PowerShell window. On Linux and macOS it is one line marked `# mothdex` in the startup file of your shell (bash, zsh, fish or `~/.profile`; on macOS bash it is the login file, `~/.bash_profile`). `-NoModifyPath` / `--no-modify-path` prints the command to copy instead. Uninstall removes only the entry the installer added.
- The installers record what they did in `.mothdex-install.json` in the install folder, and end with a short summary, in Portuguese on a Portuguese system.
- English and Brazilian Portuguese command help, examples, flag descriptions and help headings now follow --lang or interface.language. Other locales fall back to English per key; tests reject commands or flags without English keys.
- Grouped command help, full descriptions and executable examples, usage modes, separate global flags, and config/exit-code/error reference topics. `docs/errors.md` is generated from the error locale keys. Shell help includes its navigation commands.
- `mothdex gui` launches the sibling GUI and forwards configuration, profile and language. Usage follows the invoked binary name; completion scripts register both mothdex and mdex.

### Changed

- T-115: **the exit codes of `mothdex-gui` changed**, to line up with the CLI: 1 internal error (was 3), 2 configuration
  error, now also for a bad flag (was 3), 8 SDL2 missing or too old, or no display (was 1). `mothdex-gui --probe` exits 8
  when the machine is not eligible (was 1). A script that tests for 1 or 3 must be updated.
- T-115: `mothdex-gui --help` and `-h` print to stdout, and a bad command line gets a translated message.
- The bug report form moved from `bug_report.yml` to `bug.yml`.

- `install.ps1` is safe to run as text in your PowerShell session: it never closes the window, sets `$LASTEXITCODE` on failure and leaves no settings, functions or variables behind. `install.sh` is safe to run from a pipe: a truncated download runs nothing, and no program it starts can read the script.
- Linux installer: `mothdex-gui --probe` exit 8 means the GUI cannot run here. Exit 1 means the same only for releases 0.1.x and older; from 0.2.0 on it is reported as an error.

### Fixed

- T-115: an internal error (panic) of `mothdex-gui` is logged with its stack trace.
- T-115: when SDL2 cannot open the window (no display, an unknown `--driver`), `mothdex-gui` says why and exits with
  the SDL code instead of crashing.
- T-115: with no display, `mothdex-gui` exits 8 instead of running unseen on SDL's `offscreen` driver. Asking for that
  driver with `--driver` or `SDL_VIDEODRIVER` still works.
- T-115: a positional argument is a command line error (exit 2); before, it was ignored together with the flags after
  it.
- T-118: updater failures use shared localized update messages and recovery hints instead of raw reasons or game
  download guidance. Errors before replacement say the previous installation is intact; signature failures retain
  the tampering or trusted-root advice. Preserve explicit installer hints for unmanaged installs, missing GUI assets
  and incomplete rollback. Remove the documentation-text test and document the Windows ACE SID pointer conversion.
- T-118 review: retain actionable force/help hints and retry guidance, centralize unavailable-install errors, and
  verify the manifest signature before reporting a missing GUI asset or recommending the installer.

### Security

- T-115: the panic value and stack of `mothdex-gui` are written only through the log redactor, and stderr no longer
  prints the value.
- Every log is redacted as it is written: the API address, credentials in URLs and authentication headers never reach `mothdex.log`, the session files or the console copy. A log folder that is a link or that other users can write to is replaced by the default one, or not used; folders on FAT, exFAT and NTFS, which have no permission bits, are used with a warning. Log files and folders of another user (on Windows too, where Administrators and the system accounts are trusted) or with a second hard link are refused, and secrets written as `key=value` are removed.
- T-116, D35: upgrades verify release origin natively with sigstore-go and an embedded, TUF-verified Public Good root;
  require the exact official release workflow identity and tag. Missing tools no longer permit SHA-256-only upgrades,
  and an invalid bundle never falls back to a weaker verifier.
- T-116b: the verifier also requires a certificate transparency proof (SCT); the trusted root is pinned by SHA-256; the
  reinstall hint appears only when the embedded root may be out of date, and any other failure warns of possible
  tampering.
- T-116 review integration: retain the restored-state, read-only gate, bounded archive/download and GUI-notice fixes;
  refresh normalized module licence notices and remove the obsolete checksum-only signature label.

## [0.1.1] - 2026-11-23

**Upgrading from v0.1.0:** the installers of v0.1.0 refuse this release and install nothing, not even the CLI. Download `install.sh` or `install.ps1` from the v0.1.1 tag and run that one, or pass `--no-gui` (`-NoGui` on Windows) to the old installer to update only the CLI.

### Added

- Licence notices for the Go modules linked into the programs. Every CLI archive now has `THIRD_PARTY/go-modules-mothdex.txt` (37 modules) and the GUI archives have `THIRD_PARTY/go-modules-mothdex-gui.txt` (14 modules), each with the full licence text of every module. The release build fails if a linked module has no notice, and it checks every module of each built program against the file in its archive.
- `mothdex-gui --version` prints the same version line as `mothdex version` (name, version, short commit and date) and exits 0, without loading SDL2 or reading the configuration.
- The GUI window shows the moth app icon on drivers that support window icons (X11 and Windows; Wayland and the dummy driver ignore it). With an SDL2 older than 2.0.5 the window keeps the default icon, and the minimum SDL2 version does not change.
- A new install report form (`device_report.yml`) for the CLI and the installer on any system. The Ports beta report stays the form for the GUI and the Port, and gains the `device-report` and `needs-triage` labels. `docs/beta-testing.md` explains what to test on each system, how to install from the release tag and how to report. The README links to both and to the issue forms of both repositories.

### Changed

- The installers accept the two new notice files. When an archive has a `THIRD_PARTY` member the installer does not know, it now says that the installer may be older than the release and to fetch it from the release tag.
- The bug report form asks for the component, how it was installed, the version, the system and device, the `mothdex-gui --probe` output and logs, and adds the `needs-triage` label. Blank issues stay off, and the form links Discussions (Q&A), the private security advisory page and https://mothdex.net.
- Documentation: the deliberate choice of falling back from the POSIX to the C locale is written down, the checklist uses `search --page-size`, and the terminal finding from the first acceptance review is closed because it was already fixed.

### Fixed

- RAM-disk warnings follow the selected language in startup warnings, in the CLI profile output and in the GUI System card, in all seven locales.
- A ROM root or data folder that does not exist yet now inherits the RAM-disk warning of its nearest existing parent folder. Regression tests cover how this is wired into the app.

## [0.1.0] - 2026-11-22

### Added

- T-67 (Medium, test and CI only), GUI render harness: `TestRenderScenes` (`internal/ui/gui/sdl`, tag `gui`, skipped unless `GUI_RENDER_DIR`
  is set) draws 16 screens (Home and its menu, Search, Results, Entry, the Queue with its sheet and details, the "Download anyway"
  row, sheet, dialogs and toast of T-56, the busy quit dialog) at 640x480, 1280x720 and 1920x1080 with the real SDL2 software renderer
  and the pinned Noto Sans, and writes them as PNG files with an `index.txt`. It compares nothing with a stored image. Each scene lists
  texts its screen must show (`expect`), so a focus or an order that drifts, or a build without the feature, fails the test instead of
  writing a PNG of the wrong screen; it also fails when SDL cannot draw or a frame is blank. The new workflow `gui-render.yml` runs it on every pull request (no `paths:` filter, job
  `render (linux/amd64, SDL2 software renderer, Noto Sans)`, so it can be a required check) and uploads the folder as the artifact
  `gui-renders`. Run it by hand: `GUI_RENDER_DIR=/dir SDL_VIDEODRIVER=dummy go test -tags gui -run TestRenderScenes ./internal/ui/gui/sdl`.
- T-81 (Bússola): `DESIGN.md` sets the GUI visual identity "Night moth arcade" (D28 8b, D29). It takes the
  mothdex.net night palette with a retro-game layer: a pixel grid, stepped corners, the Handjet display face (OFL,
  Latin and Cyrillic) for short labels, a menu cursor, framed windows, a segmented progress bar, a pixel spinner, a
  still night sky on Home, and an original moth sprite. Contrast is measured, and four mocks are in
  `docs/ux/mocks/`. `PRODUCT.md` holds the product record. The owner approved both (D30). gui.md §1.3 and §1.5 point to
  `DESIGN.md`. Nothing is implemented yet.
- T-79: the release (and the snapshot check) builds `mothdex-gui_<version>_<os>_<arch>` archives for linux amd64, arm64, armv7, armv6 and windows amd64 (gui tag,
  `CGO_ENABLED=0`, the armhf loader on arm), with SBOMs, in `checksums.txt` and covered by the same cosign signature and attestation. Members are exactly what the installers
  extract: the binary, `LICENSE`, `README.md`, `CHANGELOG.md`, the files of `THIRD_PARTY/` and, on Windows, the pinned `SDL2.dll` (`scripts/fetch-sdl2-windows.sh`: exact URL,
  SHA-256 checked before extraction, never cached). `scripts/verify-dist.sh` checks members, loader and build flags; `scripts/check-gui-archives.sh` runs `install.sh`
  (real install on amd64, dry runs on the arm archives) and the member rules of `install.ps1` against the snapshot archives and, in the release workflow, the real tag archives; `verify-dist.sh` also refuses non-regular members by type. Not built: GUI for 386, macOS and Windows on Arm.
- T-80 (Medium, GUI): the controller notices of `docs/ux/gui.md` 2.3 and the controller name and GUID in Settings › About (copy by Bússola in four
  languages; spec in cli#102).
  - The SDL backend now tracks every joystick, mapped or not (`SDL_JOYDEVICEADDED` and `REMOVED`, `SDL_JoystickNameForIndex`,
    `SDL_JoystickGetDeviceInstanceID`, `SDL_JoystickGetDeviceGUID`), and reports the whole list at start (also when it is empty) and on each plug or
    unplug (`input.IncomingPadList`, `gui.PadsMsg`). The two new events are in the constants check. The GUID is a 16-byte struct that purego can
    return only on amd64 and arm64, so on 32-bit ARM and x86 it stays unbound and About says `GUID: Unavailable on this system`. It is declared as two 64-bit words, not as the C
    struct with an array (purego panics on that one), and a failure of the call never takes the GUI down; a test attaches a virtual joystick to the real
    SDL and checks the GUID against `SDL_JoystickGetGUIDString`.
  - With no controller SDL can use, a warn toast says `Connect a controller. On a keyboard: arrows, Enter, Esc.` once when that state appears
    (after the first report, and when the last pad goes away), and the top bar keeps the badge `No controller` (never cut) for as long as it lasts.
  - A joystick SDL has no mapping for gets a warn toast once per device per session that names it and points to Settings › About; a long name is the
    only thing cut. Notices show one at a time; one that comes during the Splash or while another toast is on screen waits.
  - About lists each joystick as a group (`Controller: <name>`, under it, indented, the whole path of the `gamecontrollerdb.txt` to add a mapping to
    for an unknown one in the warn color, and `GUID: <guid>`), or `None connected`; with more joysticks than fit, Up and Down scroll it.
  - 8 render scenes (the toast and badge, in ru_ru, a long device name, About with one, four and eight controllers, and without).
  - The Home title no longer panics when the right side of the top bar leaves it too little room (the new badge exposed it).
  - Top bar fit (decided by Bússola): when the bar does not fit even with the short forms, items are hidden in this order until it fits: the pending-quit
    notice (the Start menu keeps Don't quit), the screen's dim extra (History count, Results page), then the queue badge, on every screen. Offline, No
    controller and the screen name in the title are never cut or hidden; the test covers Home, History, Settings and Results in four languages.
- T-78 (Medium, GUI PR 3): the History and Settings screens and the Buttons overlay of `docs/ux/gui.md` 5.9 to 5.11 (copy by Bússola in
  four languages; the other locales fall back to English).
  - **History** (Home tile or Start menu): every record newest first, from `History{}` read on open and after each terminal event; `Y` toggles
    All and Failed only; `A` opens Details with Download again and Close. Download again queues the same entry and link, or says
    `Already queued again.` when it is already in the Queue. A record that stopped on its real size (`confirmation_required`, with the
    Content-Length the history keeps) offers Download anyway instead and opens the T-56 dialog with the size shown, so it asks again
    rather than going out with no consent (backlog `history-retry-consent`); the TUI History does the same with a `[y/N]` question. A reason
    that does not fit the row wraps to a second line, and Details has the full text.
  - **Settings** through the config contract (`ConfigList`, `ConfigSchema`, `ConfigSet`, `ConfigReset`, `CacheStats`, `CacheClear`): every row
    of the table, with Left/Right to change a stepper or a list in place, `A` to open a list or flip a toggle, `X` to reset a value that
    comes from the file, the ordered editor of the preferred languages, the calibration view of the screen margin (corner brackets, live
    percent, `A` saves, `B` cancels), Clear cache with Keep as the default, and read-only System and About. A value set by the environment or a
    flag is read-only with `Set by <variable>` in the hint bar; `overwrite` is shown read-only and never offered or written; a service error
    shows under its row and the old value stays; values that apply on the next start say so. The settings the GUI consumes (confirm button,
    text size, margin, cover art, confirm large downloads, preferred languages and size) apply at once. A test keeps the table in step with
    the schema (keys, ranges, values).
  - **Buttons** overlay: the buttons of the screen underneath with the labels of the pad in hand and the words of that screen's hint bar.
  - Review (Bússola, Crivo): a history reason is in the interface language for every code (a short `ui.gui.history.why.<code>` for the eleven
    whose message needs values a record does not keep, `Failed` for an unknown code); Details of a record that wrote nothing has no size line and
    shows the reason first, then what the service stored with its code; the hint bar of an empty History offers only the filter and Back; the lists
    of Settings are titled with the setting (the language for its item sheet); long Settings labels get a wider column or wrap instead of being
    cut; `A` in a sheet or list reads `Select` as `Escolher`/`Elegir`/`Выбрать` (`ui.gui.hint.choose`); a service error under a row reads
    `Not saved: ...`; the inline Clear is a pill; Buttons lists Start after A and B; Download anyway from the history asks nothing and queues
    nothing for a file that is already queued.
  - The D-pad hints (`Left`/`Right`, the Move row) are drawn as triangles: the font has no arrows.
  - 23 render scenes of these screens in the T-67 harness (five of them in pt_br, es_es and ru_ru), each listing the texts it must show.
  - Not in this change: the controller notices of 2.3 and the controller name and GUID in About (they need two more SDL calls).
- T-73 (High, PRT-G3 of `ports.md`; Sentinela T-70 IC-10 and IC-13): `mothdex-gui --probe` is the eligibility check the installer runs. It
  loads SDL2 as a normal start does and checks the version; it opens no window, starts no video or input subsystem, reads no
  configuration and writes no file or log (nothing runs before it but flag parsing). It prints `sdl X.Y.Z` and exits 0, or one line of
  reason on stderr (control characters removed, at most 200 bytes) and exits 1; it also gives up by itself after 15 s, so a library that
  blocks does not hang the installer. The old full check of the binding is now `-spike` (an executable named `mothdex-gui-probe` still
  does it with no flag, so the CI legs are unchanged). The start-up log has one `gui: diagnostics` line: the SDL version and the video
  driver, `LD_LIBRARY_PATH`, `SDL_VIDEODRIVER`, the two `SDL_GAMECONTROLLERCONFIG*` variables, `LD_PRELOAD` and `SDL_DYNAMIC_API` as `set` or
  `unset` on every system, the values of `SDL_VIDEODRIVER`, `LANG` and `LC_ALL` only when they are plain words, the mapping lines added from
  each source and the type of each controller; no path and no other value. The spike jobs check `--probe` with and without SDL2 on Linux
  (scrubbed environment, `timeout 20`) and on Windows (the environment `install.ps1` gives it).
- `mothdex-gui --probe` and the start-up diagnostics line say where SDL2 was loaded from, as one word and never a path: `system`
  (a standard library directory), `ld_library_path` (a directory named in `LD_LIBRARY_PATH`), `other` or `unknown`; on Windows the
  word is absent (`n/a` in the diagnostics line). `--probe` prints `sdl 2.32.10 system` in one sanitized line of at most 200 bytes.
  On EmuELEC the Port inherits `/emuelec/lib` first while the probe runs scrubbed, so the two can load different libraries; the word
  makes that visible (PRT-G9, B12). The word comes from the process's own memory map, with no file written.
- The diagnostics line logs `LANGUAGE` as its first colon-separated entry only, as a word (PRT-G10, for the locale resolver).
- Settings > System shows the storage warnings of the profile (PRT-G11) as lines of their own in the warn color, with no
  "Not verified" prefix: a RAM disk is not a verification problem, and the Verified line does not depend on it. They are the
  plain texts that profile detection gives (`Games folder is on a RAM disk: ...`, `Data folder is on a RAM disk: ...`).
  A render scene (`settings-system-ram`) shows it at the three sizes.
- T-90 (ports.md PRT-G11): when the games folder or the data folder is on a RAM disk (Batocera falls back to a 256 MiB
  tmpfs when its storage does not mount), the CLI says so at the start of every command and in `profile show` and
  `profile detect` (text and the `warnings` list of `--json`). The profile result has a new `StorageWarnings` field, kept
  apart from `Warnings` so a RAM disk does not make the profile "not verified"; the GUI reads the field in a separate change.

- T-71: Ports in `install.sh` and `install.ps1` (ports.md, threat model T-70, IC-1 to IC-13). When the release's verified `checksums.txt`
  lists a `mothdex-gui_<version>_<os>_<arch>` archive for the machine, the installer downloads and verifies it like the CLI archive, extracts by
  exact member name only, proves that the GUI starts by running `mothdex-gui --probe` from `bin_dir` with a scrubbed environment and a 20 second
  bound, installs `mothdex-gui` (and `SDL2.dll` on Windows) and the notices in `mothdex-licenses/`, and writes the `v2` launcher (the GUI when it
  is installed, else `mothdex tui`; no argument forwarding, no environment). The launcher is on by default for such a release (D22) and
  opt-in otherwise; new flags `--gui`, `--no-gui`, `--no-launcher` (`-Gui`, `-NoGui`, `-NoLauncher`). A `v1` launcher is upgraded, a file without a marker is kept,
  `--no-gui` removes the GUI, uninstall removes only what was installed, and a frontend refresh follows a written launcher (curl or `Invoke-WebRequest`, loopback,
  no proxy, no redirect, never fatal). `install.ps1` writes `Mothdex.bat` only into a `roms\windows` that other users cannot write to (IC-7). Tests:
  GUI cases in `tests/installer/cases.sh` (both images, plus noexec temp and noexec `bin_dir` in the non-root pass) and Pester cases with compiled fake GUI executables.
- T-71 (gaps of ports.md section 10): `profiles/retrobat.yaml` `bin_dir` now says the installer's folder (PRT-G1); `THIRD_PARTY/` gains the SDL2 zlib, purego
  Apache-2.0 and `x/image` BSD-3 texts (PRT-G2); the beta report form `.github/ISSUE_TEMPLATE/ports-beta.yml` and `docs/qa/ports-beta-matrix.md` (every item Unverified);
  gui.md and release-artifacts.md follow (PRT-G5).
- T-71 (review hardening): whenever a release's GUI is not installed (not listed, not eligible, probe error, `--no-gui`) the GUI files of an earlier install are removed too, so the launcher
  never starts an older GUI; a probe killed by the bound (124, 137, 143) is not eligible; curl runs with `-q`; GUI archive members are checked by type before extraction and hard links
  are refused after it by link count (busybox tar lists them as files); a member name outside `A-Za-z0-9._-` is refused as unsafe and a safe name that is not a shipped notice as unexpected.
  The notices folder is cleaned by a fixed list of the notice names the installers ship (a file of yours with another name is never deleted); the list includes `THIRD_PARTY/README.md`,
  and a test fails when either installer's list and the files of `THIRD_PARTY/` differ. A Pester case kills a hanging probe after 20 seconds.

### Changed

- T-76: a pull request no longer edits `CHANGELOG.md`: it adds `changes/<branch>.md` (see `changes/README.md`), and the release step runs
  `scripts/changelog-fold.sh` to fold the fragments into `CHANGELOG.md` and delete them, so open pull requests stop conflicting on the changelog. CI checks
  the fragments with `scripts/changelog-fold.sh --check`. `AGENTS.md`, `CONTRIBUTING.md`, the pull request template and the release checklist say so.
  The existing `CHANGELOG.md` content is untouched.
- T-77: `api-client.md` §3 maps the upstream error codes (cavv-dev/mothdex-api `7a87af9`): the HTTP status decides
  first, then `info.error` as an exact code, with the old message form kept for backward compatibility; unknown codes
  are `KindAPI`; `RATE_LIMIT_ERROR` follows the 429 rules; `Error.Code` is new; `info.message` is untrusted, capped,
  logged sanitized and never shown as the error text.
- T-80 (Bússola): `docs/ux/gui.md` v1.5 §2.3 sets the controller notices:
  - No controller: a once-only `warn` toast, plus a `No controller` top bar badge that is never cut while no pad is
    connected.
  - An unmapped pad: a toast pointing to Settings › About.
  - About shows each pad's name and GUID, and the full `<data dir>/gamecontrollerdb.txt` path for an unmapped pad. The
    path is in the data dir, not the config dir.
  - On 32-bit platforms the GUID reads `Unavailable on this system`.
- T-78 review (Bússola): `docs/ux/gui.md` v1.4 records what GUI PR 3 settled in review:
  - D-pad arrows drawn as triangles in the button pill.
  - History reasons as short texts without placeholders (`ui.gui.history.why.<code>`).
  - Fixed 3-line History rows, and Details with the full message and no Size line when nothing was written.
  - The Settings label column (44-55 % of the row, wraps to 2 lines), titled lists, read-only rows without the
    stepper, and the `Not saved:` prefix for setting errors.
- T-78 (Bússola): `docs/ux/gui.md` v1.3 records the GUI PR 3 decisions before the code lands. History gets the filter
  hint and count, a reason wrapped to 2 lines, a stopped record shown like the Queue, Details buttons and an empty text
  for `Failed only`. Settings gets the confirm button shown as `Bottom (A)` and `Right (B)` (config values unchanged),
  `Any` for no language, locale names in their own language, locale percent format, scrolling with section headers
  kept with their rows, and the source column dropped at compact. The calibration view is detailed (brackets, percent,
  help line, a hint bar that moves with the margin), and the Buttons overlay reuses each screen's hint labels.
- T-80 and T-83 review outcomes (Bússola):
  - `docs/ux/gui.md` §4 Top bar fit sets the give-way order on every screen: first the pending-quit notice, then the
    screen's dim extra, then the queue badge. `Offline`, `No controller` and the screen name are never hidden.
  - `DESIGN.md` adds `display.small` (Handjet at `body` x 1.35) for the Settings section headers, with their spacing.
  - The on-screen keyboard is no longer listed as a framed window.
  - The spinner is described as a 3 x 3 ring as tall as the text line, as implemented in cli#104.
- T-88 contract text: `ports.md` follows D32: the `v3` launcher runs `mothdex-gui` only and is written only when the GUI is
  installed; without the GUI a marked launcher is removed; §5.1 flag table, §5.2, §5.4, §5.5, §5.6, B10 and §11 updated;
  PRT-G8 to G12 marked done; §4 says what the `ld_library_path` origin word does and does not mean. `docs/research/T-84-ports-open-questions.md` gains Sonda's T-91
  section (EmuELEC `/emuelec/lib*` are writable override directories), reflected in §2.3.
- T-83: `ports.md` §5.6 states the installer and release rule for notices: a newer installer accepts an older release, an
  older installer refuses a release that adds a notice (fail closed), and the release notes say to fetch the installers from
  the tag. §6 no longer lists the SDL2, purego and `x/image` notices as missing.
- T-87: `ports.md` §9 answers OQ-PRT-1 to OQ-PRT-9 from Sonda's T-84 research (now `docs/research/T-84-ports-open-questions.md`),
  each with its confidence and source; §2 to §8 follow: a Port has no terminal, EmuELEC prepends `/emuelec/lib:/emuelec/lib32`
  to `LD_LIBRARY_PATH` and exports `SDL_GAMECONTROLLERCONFIG_FILE`, Batocera passes `SDL_GAMECONTROLLERCONFIG` and its locale,
  Batocera runs a Port with `bash`, EmuELEC 4.8 is aarch64-only, and `HOME` falls back to RAM when storage fails. The beta items
  gain tester steps and B11 to B13; §10 proposes PRT-G8 to PRT-G12. Recalbox keeps `launcher: none`; OQ-PRT-10 stays deferred.
- T-73: `ports.md` §5.2 records that `mothdex-gui --probe` gives up by itself after 15 s, inside the installer's 20 s bound.
- The GUI has the "Night moth arcade" look of `DESIGN.md` (D30). Colors: the new `bg`, `surface`, `surface.raised`, `frame`, `focus.bg`, `focus.ring`, `text`, `text.dim`, `moth`, `ok`,
  `warn` and `error` tokens. Shapes snap to a pixel cell P (2, 3 or 4 by size): tiles, rows, keys, bars, windows and buttons have a
  2-step notch at each corner, discs and pills a 3-step one, the focus ring is stepped outside the element, windows are `surface.raised`
  with a P frame over the scrim, and the ring width and progress height round to a multiple of P.
  - A menu cursor (a pixel arrow in the focus color) shows on the focused item of the Start menu, the action sheets and the choice lists;
    their text starts at 3u.
  - The progress bar is segmented (blocks of 3P with a P gap); the spinner is eight blocks around an empty centre, a cell apart, as tall as the
    line of text beside it, one step per 100 ms; the check, cross, exclamation, dash and the arrows of the hint bar are drawn on the pixel grid.
  - The wordmark `mothdex` is in the moth color and the crumbs after it in the text color. The moth sprite (two frames by Aquarela, T-83a,
    embedded and pinned in `internal/ui/gui/assets/PINS.md`; project-owned art, no notice) sits before the wordmark on Home and the
    splash, where its wings flap every 250 ms.
  - Home and the splash have a sky of still specks (one per about 5,200 px², seeded positions, never over a surface or text, inside the
    safe rectangle).
  - No tweening was ever there; nothing moves except the spinner and the splash moth.
- The render harness has the Splash (both wing frames, and in ru_ru) and the exit screen as scenes, for all three sizes.
- The display face is Handjet (SIL OFL 1.1, default instance, subset to Latin and Cyrillic, 54,900 bytes, pinned to a `google/fonts`
  commit in `internal/ui/gui/assets/PINS.md`). It draws the short labels only: the top bar title and wordmark, the Home tile labels, the
  Settings section headers (body x 1.35, with 1u above and half a unit below) and the calibration percent, at 35, 46 and 68 px (title x 1.35; the large text setting scales it like the
  others). Sentences, rows and game titles stay in Noto Sans, and a label with a glyph Handjet lacks is drawn whole in Noto Sans at the
  title size. The notice is `THIRD_PARTY/Handjet-OFL-1.1.txt`, the 7th file: `install.sh`, `install.ps1` and their tests list it, and the
  contract lines (`ports.md` section 6, `gui.md` section 3) name it. Release note: an `install.sh` or `install.ps1` downloaded before
  that release stops on the unknown notice file by design (fail closed), so fetch both installers from the release tag.
- T-88 (PRT-G8, D32): the Port launcher is written only when the GUI is installed, as a `v3` template that runs `mothdex-gui` and nothing else (a Port has no terminal, so the `mothdex tui` fallback is gone). Without the GUI
  (not eligible, a probe error, `--no-gui`, no GUI archive for the machine) no launcher is written, and an existing launcher that carries one of our markers (`v1`, `v2` or `v3`) is removed with a note and the frontend is asked
  to reload; a file without our marker, or a link, is never touched. A `v2` launcher is upgraded to `v3` when the GUI is installed; `--no-launcher` still stops the installer from writing or rewriting it; uninstall removes a marked
  launcher of any version. `--launcher` is kept and means the default. D22 now reads "launcher on when the GUI is installed". `install.sh` and `install.ps1` (RetroBat `Mothdex.bat`) with the tests for every path (fresh, upgrade from
  `v2`, `--no-gui`, a failing probe, no GUI archive, `--no-launcher`, no marker, a link, dry run).
- T-77: the API client reads the upstream error codes (cavv-dev/mothdex-api 7a87af9): `info.error` is a code and
  `info.message` the human text. `ENTRY_NOT_FOUND` is not found; `INVALID_API_VERSION` is incompatible;
  `MALFORMED_JSON`, `INVALID_JSON_OBJECT`, `MISSING_REQUIRED_FIELDS`, `INVALID_FIELD_TYPE` and `INVALID_INPUT` are
  invalid requests; `DB_OPERATION_ERROR`, `DB_ERROR` and `UNEXPECTED_ERROR` are upstream errors and are retried;
  `RATE_LIMIT_ERROR` takes the same wait and circuit as an HTTP 429 (it reads `Retry-After`); `HTTP_ERROR` and any
  unknown code are a generic API error. The old message-text form still works. The new `Error.Code` holds the raw code;
  the message is cleaned, capped at 512 bytes, kept out of the localized text, never used for logic, and capped at
  200 bytes in the verbose cause. The unused `info.code` forward-compat field is no longer read. No new i18n key: the
  user-facing text is still per error kind. A code in the body of any non-200 answer is recorded too (the status still
  decides the kind), and an explicit `info.error: null` is a decode failure, as in api-client 3.1.

- T-75: the cover fetcher's address filter blocks all of `::/8` (it only had `::/96`) and the unassigned rest of
  `64:ff9b::/32`; the well-known NAT64 `/96` is still judged by its embedded IPv4 address, so DNS64 networks keep
  working (cache.md). The GIF first-frame and WebP frame-against-canvas checks were already in place and tested.
  A small test pins the VP8 14-bit mask.
- `ports.md` §5.6: `mothdex-licenses/` is handled by a fixed list of shipped notice names equal to `THIRD_PARTY/`
  (`README.md` included), kept in step with it by a test; uninstall removes only those names (PR-88 re-check).
- `docs/ux/gui.md` §5.8, `tui.md` §5 and `shell.md` §4 v1.2 (T-56, Bússola): the Download anyway rules shipped in
  cli#80. A job stopped with `confirmation_required` waits for a person: warn row with `!`, facts-only copy (real
  size, catalog size, folder), one OK per job and never a bulk one, the GUI sheet and dialog, the TUI `[y/N]` on `r`
  or `d`, the Shell question after the batch on a terminal only, and counts that keep these jobs apart from failures.
- PR-88 contract decisions in `ports.md` §5: a dry run probes only in an existing trusted `bin_dir` and leaves nothing
  changed; a probe error exits 1 after the CLI install completes, while not eligible exits 0; an install that does not
  install the release's GUI removes an older `mothdex-gui`, `SDL2.dll` and `mothdex-licenses/`, so versions never mix;
  `mothdex-licenses/` is removed by safe file name, with no manifest.
- T-74 (PR-37 backlog): `stripArgument` maps U+2028 and U+2029 to a space; the locale loader's warnings (which can echo a
  path or YAML text from the locale folder) are cleaned of control characters; `readCatalog` opens the file once, checks
  type and size on the open handle and caps the read, so a file that grew after the stat cannot pass the 1 MiB limit.
  Production loads the user's locale folder only through `LoadDir` (os.Root); `Load(locales.FS)` is used with the embedded
  files alone.
- T-72 contract text: `gui.md` §2 and `ports.md` §3 say that on Windows `mothdex-gui.exe` calls `SetDefaultDllDirectories`
  with the application folder and System32 before it loads `SDL2.dll`, and does not load it if the call fails (T-70 IC-8).
- T-69: backlog cleanup. The stale-session search warning already existed (T-25) and now has a CLI test; the
  `config.Set` overwrite refusal already had tests; a retry after a 503 under the 2x size rule keeps the pinned
  `Content-Length` across the 503 (test); the duplicated edge case of T-64 was removed from `TestCase32e`.
- T-65: `release-check.yml`, `gui-spike.yml` and `gui-spike-qemu.yml` no longer use a `paths:` filter, so their jobs can be
  required status checks (a workflow skipped by a path filter never reports a check). The first step of each job runs
  `scripts/ci-scope.sh`, which compares the pull request with its base using plain `git diff` (no new action, no token, fails
  closed to "run"); when nothing the job checks changed, its later steps are skipped and the job succeeds under the same name.
  The lists live once in the script as named scopes (`release`, `gui`, `gui-qemu`) and include the go:embed folders `locales/` and
  `profiles/`; a path that is quoted by git or a pattern that matches no tracked file (a moved path) answers "run". The `static`
  GUI job always runs. Matrix jobs are never skipped whole, only their steps.
- T-64: when the catalog size is already above 500 MiB and was confirmed, a `Content-Length` over 2x that size asks for
  confirmation again (`confirmation_required`); `-f` still skips it and the exact-length pin across retries stays
  (downloader.md 3.2 step 6).
- T-24: `release.yml` `publish` checks that the tag still resolves to the commit that was built (annotated tags followed)
  and verifies attestations with `--source-digest` and `--deny-self-hosted-runners`, as mothdex-mcp does; the tag check is the
  last step before the release is created, and `publish` refuses to upload files that `checksums.txt` does not list.

### Added

- T-56 (Medium), "Download anyway" in the TUI, the Shell and the GUI: a download that stopped with
  `confirmation_required` is a warning that waits for a person, not a failure. The queue row is `! Title: Needs your OK: the file is
  {size}, listed as {estimate}.` (`ui.consent.*`, copy by Bússola, 4 languages); on that row `r` or `d` asks `[y/N]` with both sizes and
  the folder and queues the request again with `SizeConsent` equal to the real size shown, and the footer says `r download anyway`.
  `r` on all failed jobs skips these rows: each needs its own OK. In the Shell the question comes after the batch, one per stopped job,
  only with a terminal on both ends; without one the row and the `-f` hint are printed. The sizes come from the error and the
  snapshot, so a catalog size above 500 MiB (T-64, cli#77) needs no other path. The TUI uses `app.ConfirmBytes` instead of its own
  500 MiB constant. New helper package `internal/ui/consent`. In the GUI the action sheet of such a row is Download anyway, Details,
  Close (Retry would only stop again); Download anyway opens the dialog of gui.md 5.12 (`This file is {size}, not {estimate}.`, buttons
  Don't download, the default and B, and Download {size}), and Download queues the request again with the consent and takes the stopped
  row's place. The row is the warn color with `!` and wraps to two lines (nothing is cut); the toast is `Needs your OK: {title}`
  instead of `Download failed`. UX review (Bússola): a stopped job is counted apart from the failures, so the summaries (GUI and TUI
  toasts, the Shell line, the GUI exit screen) say `N waiting for your OK` instead of `failed`; Details shows the real size and a
  Status line instead of `0 B` and `Error`.
  Review (Crivo): the Shell keeps the stopped result when one job is refused and the other downloads, and Ctrl+C at a question aborts
  all of them (nothing already answered yes is queued); the size to accept comes only from the error (`Size` is 0 without it, and then
  the job is an ordinary failure, never offered the catalog's size); the texts share `consent.Args`; tests for the proxy answering
  another size after the consent in the three UIs.
- T-68: contract `docs/contracts/cli/ports.md` for the frontend Ports of `mothdex-gui` on Batocera, EmuELEC and RetroBat
  (Recalbox has no Port in 10.1.2): launcher location and fixed `v2` template that sets no environment (never
  `LD_LIBRARY_PATH`), SDL2 per system, gamepad mapping sources, ROM destination through the profiles, install, upgrade
  and uninstall with the D22 default flip and a `mothdex-gui --probe` eligibility check, third-party notices, the
  community beta checklist and the open questions for research.
- T-70: threat model of the Ports installer (`docs/security/T-70-threat-model-ports-installer.md`, Sentinela) with
  installer constraints IC-1 to IC-13; `ports.md` follows it: launchers forward no arguments, the probe runs from
  `bin_dir` with a scrubbed environment, the GUI archive is decided from `checksums.txt`, and a failed Windows probe
  installs neither `mothdex-gui.exe` nor `SDL2.dll`.
- PR-76 review rounds (Crivo, Bússola): a page answer that arrives late is taken only if its page is still the one next to the window, never
  drops the rows that hold the focus, and the focus is always clamped (it used to panic and leave the focus outside the list); B on a wait
  cancels the call itself (`context`); a cover that failed for a reason that may pass (network, timeout) is asked again after 30 s while a
  missing one is not; the row size follows the first listed link like the service's own sort; query ids are sanitized. UX: the hint bar fits
  in every language (drops L/R, then the Start word where Start is the menu, then Y, then X; A and B stay), compact keeps the Start word on
  Search and the multi pickers, finished jobs show their bytes alone in Details, the Entry shows the platform name (the list is loaded once),
  a transferring Queue row is two lines, failed rows keep only the message, the badge says `1 queued`, the Queue's state texts use the
  ellipsis (`ui.gui.queue.*`), an error in place is marked with a `!`, and the Downloaded mark has a gap before its word.
- T-55 (GUI PR 2, Medium): browse and download with the pad. Search with the virtual keyboard (abc, àé and, for Russian or Cyrillic text,
  абв layouts, an 80-character limit with a counter, cursor with L and R, a held B that deletes and only leaves at an empty field, the
  physical keyboard through `SDL_TEXTINPUT`), the Platform and Region pickers (multi-select from Search, single-select from Home ›
  Platforms), Results as one continuous list over service pages of 25 (next page in the last five rows, at most 200 rows, earlier pages come
  back from the service cache), the cover panel (asked 250 ms after the focus settles, decoded one at a time with `app.DecodeCover`,
  scaled to 512 px, a memory cache of 50, a texture cache of 48 in the backend, a placeholder when there is none), Entry with the link
  chooser (unavailable links skipped, Why line, L/R to the neighbouring result), downloads from Results and Entry with the
  already-downloaded and over-500-MB confirmations, `download.boxart` after each finished job, and the Queue (active, queued and
  finished jobs with the Warming counter, the action sheet by state, details, Cancel all and Hide finished from the Start menu, a summary
  toast, Quit when finished now opens the Queue). Errors and empty states are drawn in place with Retry, using the GUI hints of
  docs/ux/gui.md section 6. Recent searches are saved to `<paths.data>/tui_state`. New: `internal/ui/gui/guitest` (a shared fake
  service for the GUI tests), the image draw op, `SDL_StartTextInput`/`SDL_StopTextInput` and `SDL_TEXTINPUT` in the binding, and
  `ui.gui.*` strings in en_us, pt_br, es_es and ru_ru.
- PR-71 review rounds (Crivo, Bússola): Quit when finished quits at once when the last job ended under the dialog; `SDL_GAMECONTROLLERCONFIG`
  and `SDL_GAMECONTROLLERCONFIG_FILE` are read in Go and added after the embedded database and the user file so they win (SDL applies them
  at `SDL_Init`, before our lines, which would have replaced them; `gui.md` and the contract say so now); when the exit sequence runs out of
  its 2 s budget the process leaves without calling `Close` again; closing the window asks like Quit; window shown/exposed/restored redraw;
  `-h` exits 0; a progress event no longer copies the job tally. UX (gui.md v1.1): the top bar keeps its title and uses the short pending-quit
  text (`ui.gui.bar.will_quit_short`) when the full one does not fit, Offline and the badge are never cut; the Home footer wraps to two lines
  and a long ROM folder is shortened in the middle; tile labels wrap and a long single word drops to a smaller size instead of being split;
  toasts take at most 60 % of the width, wrap to two lines, stay off the focused element, and the language notice stays 6 s; stacked dialog
  buttons fill the panel; hint pills have air around words; the Splash spinner is on the right; the exit notice shows `(A) Continue`.
- T-54 (GUI PR 1, Medium; the SDL binding stays under the High review of the spike): `mothdex-gui` now runs. Foundation, Splash,
  Home, the Start menu, the quit dialogs of docs/ux/gui.md section 5.13, the exit screen and SIGTERM, with the screens behind the
  tiles (Search, Platforms, Random, Queue, History, Settings) saying "not available yet" until the next pull requests.
  - `internal/ui/gui` (pure Go, no SDL): size tiers and the safe rectangle (section 1), focus engine by geometry (section 3), frame
    with top bar, hint bar, toast and queue badge, the model as a value with `Update`/`Render`, the quit decision table and the exit
    sequence (Cancel, Wait, Close inside the 2 s budget, with an injectable clock). `internal/ui/gui/input`: button positions, the
    confirm/back swap, repeat, stick hysteresis, Select on release, the keyboard fallback, hint labels by controller type, and the
    controller database loader (embedded, then `<paths.data>/gamecontrollerdb.txt`, foreign `platform:` lines dropped before SDL).
    `internal/ui/gui/text`: measuring, truncation, wrapping and a glyph atlas on `golang.org/x/image` v0.48.0.
    `internal/ui/gui/draw`: the draw list. `internal/ui/gui/loop`: the run loop over a `Backend` interface, tested with a scripted
    backend.
  - `internal/ui/gui/assets`: Noto Sans Regular (subset to Latin and Cyrillic, OFL-1.1) and `gamecontrollerdb.txt` (commit
    `4e87e3c6c257`, zlib), embedded and pinned by SHA-256 in `PINS.md` and `assets_test.go`; licences in `THIRD_PARTY/`. The font has no
    arrows, check marks or crosses, so the queue arrow is drawn as a shape.
  - `internal/ui/gui/sdl`: 17 more SDL2 functions (renderer size and logical size, blend and color mods, `SDL_WaitEventTimeout`,
    game controllers; `SDL_GameControllerGetType` is optional and only bound on SDL 2.0.12 or later, so the minimum stays 2.0.0),
    the event views and key and button maps, and `Backend`, which executes a draw list and turns SDL events into loop events.
    `scripts/check-sdl-constants.sh` covers every new constant and event layout.
  - `cmd/mothdex-gui`: composes the service through `internal/compose`, opens SDL and runs the loop; exit codes 0, 1 (SDL or
    display), 2 (configuration), 3 (internal), every failure also in the log file. `-probe` (or an executable named
    `mothdex-gui-probe`, which is how the CI legs run it) keeps the spike's headless check; `-window WxH` opens a window on a desktop.
    Interface languages the font cannot draw (`zh_cn`, `ja_jp`, `hi_in`) show `en_us` and one notice on Home.
  - Locales: `ui.gui.*` in en_us, pt_br, es_es and ru_ru.
- PR-69 review (Ensaio V1/S1): a test with a fake `api` proves `ReadPixels` and `UpdateTexture` refuse short buffers, a pitch below the row
  and a rect outside the texture before SDL is called; `GUI_REQUIRE_SDL=1` turns the missing-SDL skip into a failure and is set in the
  amd64 and Windows test steps.
- T-52b: CI for the GUI spike (`.github/workflows/gui-spike.yml`, read-only, actions pinned by SHA): the probe and `go test -tags gui`
  on linux amd64 with the distro libsdl2 (dummy driver), on windows amd64 with `SDL2.dll` 2.32.10 fetched by the exact release URL and verified against a
  pinned SHA-256 (`scripts/sdl2-windows.pin`); `readelf` per Linux target, the isolation check and a size report. The arm64, armv7 and armv6 legs (qemu-user, pinned
  Debian images) are in `gui-spike-qemu.yml` (qemu-user from the runner's apt and the pinned Debian images through docker, because the
  repository does not allow `docker/setup-qemu-action`; if binfmt does not work in containers it falls back to `qemu-<arch>`
  with a sysroot). The spike CI also runs negative library-planting tests (a garbage `libSDL2-2.0.so.0` or `SDL2.dll` in the
  working directory, next to the probe or on `PATH` must not load), requires a program interpreter and no RPATH or RUNPATH
  on every Linux probe, and reports the ARMv6 CPU-model run (attempted, exit code, `/bin/true` and ld.so control runs) in the job
  summary and as a warning. The result of the spike is recorded in `docs/qa/T-52-gui-spike-report.md`. New
  `scripts/check-sdl-constants.sh` compiles a C program against the libsdl2-dev headers and fails when a binding constant
  or struct layout differs.
- `internal/ui/gui/sdl` and `cmd/mothdex-gui` (T-52, spike): our own thin purego binding of 23 SDL2 functions (video, renderer,
  textures, events, `SDL_GameControllerAddMapping`), loaded from the system SDL2 at run time. Pointers, integers and floats
  only; `SDL_Event` and `SDL_Rect` go by pointer and their layout is tested per architecture. Linux opens `libSDL2-2.0.so.0` by
  soname only; Windows opens `SDL2.dll` from the executable folder or System32 only, never the current directory. The probe
  (`mothdex-gui`, tag `gui`, `CGO_ENABLED=0`) runs the headless check of the contract in order (load, version, mapping, window and
  renderer, atlas texture, draw, pixel read-back, render scale, event round trip), prints the SDL version and exits 0, or 1 when
  SDL2 is missing, too old or has no display, or 3 for a failed check. `scripts/gui-probe.sh` builds and inspects it for one
  target (ELF interpreter and `NEEDED`, the armhf `-I` flag) and runs it on the host; `scripts/check-gui-isolation.sh` fails
  if `mothdex` ever depends on purego or a GUI package. `purego` v0.11.3 is pinned in `go.mod`; `mothdex` does not contain it. `ReadPixels` and `UpdateTexture` check that the buffer holds every byte SDL will touch (pitch*(h-1)+w*bytes) before the call and refuse a shorter one; SDL2 is opened with `RTLD_LOCAL`.
- `docs/qa/T-43-shell-acceptance.md` (T-43): Shell acceptance at `b45d433` against shell.md and ui.md with a snapshot binary and a
  local fixture API (banner, paging, ranges and overflow inputs, link chooser, per-line flags, Tab, history mode, Ctrl+C and Ctrl+D,
  script mode and SIGINT), the findings S1 to S5 and the list of what was not verified.
- T-53 (E-M3 service items, gui.md section 8): `internal/compose` is the composition root both binaries build the service with (`compose.Open(ctx, Options) (*Session, error)`; a session's stored `on_exists=overwrite` is reported at start-up; `cmd/mothdex` wraps it in `cli.Session`). `app.DecodeCover` decodes a cover with the fetch limits (5 MiB, type allowlist agreeing with the content type, 4096 pixels per side checked from the header, the first GIF frame checked too), one frame, scaled down to `maxSide` (4 megapixel budget from the header, no full copy while scaling, a decoder panic becomes an error); WebP through `golang.org/x/image` v0.48.0 (BSD-3, Go team). Config keys `gui.confirm_button` (`south|east`), `gui.text_size` (`normal|large`) and `gui.safe_area` (`auto` or 0..10) with their `ConfigSchema` metadata. A regression test covers G3 (`Wait` on idle returns at once and refreshes only after a download).
- E-M2 polish (T-44), from the UX review: a Shell `download` of several entries prints `Link n chosen` for every entry with more
  than one link, with or without a preference (one entry still gets the chooser); the Shell no longer exits on a second Ctrl+C,
  only `exit`, `quit` and Ctrl+D leave; the TUI Entry screen shows the platform id with its name from the cached platform list
  (`gbc (Game Boy Color)`).
- `internal/ui/tui` (T-42, part 2 of 2): History and Settings, and the downloads that depend on them. History (`H`): every record
  newest first, `f` for failed only (the service filter), `/` to filter by title, details with the localized error, `d` to
  queue a failed download again, `e` to export (txt, json or csv by the extension, with an `Overwrite? [y/N]` question), and a
  reload when a job ends. Settings (`S`): the curated table of tui.md section 7 from `ConfigList` with a static kind and range
  per key until the app layer exposes the schema (gap F1); space toggles, Enter edits (an enum opens a list, a number shows its
  range and an invalid value is refused in place), Backspace resets, a row set by the environment or a flag is read-only and
  says which, and `Clear cache` asks first. The page size, the confirmation, the cover and the link preference apply at once;
  the others say "applies on next start". With `interface.confirm_downloads` on, a batch or a file over 500 MB asks before it
  is queued (cli-conventions section 6). With `download.boxart` on, the cover of a finished file is saved after its `Done`
  event (`SaveJobBoxart`; a failure is a warning). Review of part 1: the "past the last page" and "hidden results" notes share
  one toast, and a failed retry puts the jobs back in the Queue.
- `internal/ui/tui` (T-42, part 1 of 2): the full-screen terminal UI on Bubble Tea v2.1.2, Bubbles v2.2.2 and Lip Gloss
  v2.1.1. `mothdex tui` opens the frame of tui.md section 1 (title bar with the live queue summary, status bar with the keys
  of the screen, a toast for 3 s, `?` help) and the screens Search (query, platform and region pickers that fall back to typed
  ids, sort, the last 5 queries in `<paths.data>/tui_state`, Random), Results (marks per page, `n`/`p` paging, `s` sort,
  loading with Esc to cancel, empty and error states with `r` retry, `/` back to Search with the fields filled), Entry (the
  ranked link list is the chooser, `d` the highlighted link, `D` the best one, an "already downloaded" question, `P` for a
  session preference, `c` for the cover, left and right for the neighbours in the list) and Queue (`Q`: live states with the
  Warming counter on a UI timer, `x`/`X` cancel, `r` retry a failed job from its request, `c` hide finished, details with `y`
  to copy the path). Small terminals follow section 9: columns drop below 80, the secondary parts hide below 20 rows, and
  below 60x16 a notice replaces the screen until it grows back. `--no-color` leaves only bold, faint and reverse, and a
  non-UTF-8 locale gets the `+-|` frame. A `[y/N]` question accepts the localized "yes" initial. Every server string is cleaned
  before it is drawn (case 49). The key map is a pure reducer, tested as a table. History and Settings (`H`, `S`) are part 2 and
  say "not available yet" for now. New strings are `ui.tui.*` (`en_us`, `pt_br`, `es_es`, `ru_ru`). `cli` gains `Deps.TUI`,
  `TUIEnv` and `Service.Jobs`; `internal/ui/uistate` holds the atomic 0600 file writer shared with the Shell history. The
  Charm v2 build is checked for linux 386, armv6 and armv7 by the `goreleaser snapshot` job, which builds those targets.
- `docs/ux/gui.md` (T-50): UX of the gamepad GUI (`mothdex-gui`, E-M3): size tiers from 640x480 to 1080p (scaled
  below and above), TV safe area with a calibration view, type scale, spacing and color tokens with measured contrast,
  positional buttons with an A/B swap and per-controller labels, focus model, every screen with its button map
  (Home, Search with the virtual keyboard, pickers, Results with covers, Entry and link chooser, Queue, History,
  Settings, Start menu), errors and empty states, quit and the return to the frontend, the Port behavior, the
  service calls used, the gaps agreed with the T-51 contract, and a three-PR plan.
- `app.Service.ConfigSchema() []SettingSpec{Key, Kind, Enum, Min, Max, Env}` (F1, ui.md section 6): the metadata of every configuration key (kind string, enum, int, float, bool, duration, size or list; the allowed values or range; the `MOTHDEX_*` variable) for the TUI Settings screen and Shell completion. It reads no file, so it works with a broken configuration. `config.Specs()` builds it from the schema, and a test checks that every enum value and range bound agrees with the parser.
- `docs/contracts/cli/gui.md` (T-51): the E-M3 GUI contract, covering the separate `mothdex-gui` binary and its package layout, SDL2 through an own purego binding (with what the spike must prove and the decision rule), Noto Sans with the x/image raster, the pinned GameControllerDB, a single download root (no shared limiter), the exit budget, cover decode caps, the packaging impact, the test plan and the gaps for Forja.
- `docs/release-v0.1.0-checklist.md` (T-23): the ordered owner steps for the first release (open gates A2 and D1 to D3,
  environment and tag settings, tag, what `release.yml` publishes, verification of the published assets, rollback) and what
  was and was not verified beforehand, including a gap found in `publish` (no tag-to-commit check, no `--source-digest`).
- `docs/qa/T-22-m1-acceptance.md` (T-22): M1 acceptance run at `ebe6a54` with evidence per item (installer against the
  snapshot archive, mcp slug charset sample, command section C through the real binary and the package tests), the open
  items, the live download check, and findings F3 (`/dev/null` stdin is treated as a terminal), F4 and F5.
- `internal/ui/shell` (T-41): the interactive Shell. `mothdex shell`, or `mothdex` with no arguments on a terminal, opens a
  REPL over the same command tree as the CLI (`cli.Runner`: a fresh cobra tree per line, one open session), with a
  banner (entries, or `offline`, and the profile), the `mothdex[<platform|all>:<n>]> ` prompt, `n`, `p`, `page`, `sort`
  and `last` over the last search, a bare number as `info`, `d <#>` as `download`, index ranges (`download 2-4`, at most
  100), `help`, `clear`, `exit`/`quit`, did-you-mean for a mistyped command, Tab completion (commands, flags, platform
  and region ids, `--prefer`, config keys and values, cache namespaces, export paths, entry numbers), a history file
  `<paths.data>/shell_history` (mode 0600, written atomically, last writer wins when two Shells run at once, no lines with a
  leading space or a `config set` of a key ending in `token`, `key` or `url`, or whose value has credentials in an address), and an inline link chooser for `download <#>` when an entry has several downloadable
  links. Ctrl+C cancels the running command and not the Shell; at the prompt it only clears the line and says how to leave
  (`exit`, `quit` or Ctrl+D); a piped script still ends with 130 on SIGINT.
  `--config`, `--lang`, `--allow-executable` and `-j` are refused inside the Shell, and `mothdex -f shell` opens the
  service with overwrites and executables off. `cmd/mothdex/signals.go` routes SIGINT to the Shell while it runs;
  `cli.Session` gains `DataDir`, `NoColor`, `UTF8` and `Log`, `cli.Deps` gains `Shell` and `Interrupts`. New strings
  are `ui.shell.*` (`en_us`, `pt_br`, `es_es`, `ru_ru`; the other locales fall back). Line editing is
  `peterh/liner` v1.2.3 (MIT) behind a small `lineEditor` interface. The prompt is plain text, because liner refuses
  control characters in it. `tui` and `gui` still print "not available yet".
- `internal/ui/cli` and `cmd/mothdex` (T-20b): the command line. cobra commands `search`, `info`, `random`, `download`,
  `boxart`, `platforms`, `regions`, `db-info`, `history`, `cache stats|clear`, `config list|get|set|reset`,
  `profile show|detect` and `version` (`shell`, `tui`, `gui` print "not available yet"). Human tables with the 80/60
  column rules, the `--json` envelope v1 (partial data on a batch), the localized error block from
  `errors.<code>.message|hint` (a placeholder with no value falls back to the service text), the exit codes of
  cli-output section 4 (7 for a partial batch, 130 for Ctrl+C; a second Ctrl+C within 2 s exits at once), `--prefer`,
  `--link`, `-o` (becomes the absolute root), `-e/--export` with the CSV formula guard, and the confirmation prompt rules
  (never with `--json`, `-q` or a piped stdin). Every API string passes `SanitizeText` before a terminal (case 49);
  `--json` keeps raw values. `cmd/mothdex/compose.go` is the composition root (config, log, i18n with `LoadDir`, cache,
  API client with the persisted 429 cooldown, cover fetcher, history, profile, app). `app.Service.SaveBoxart` writes
  covers through the confined destination root (O_EXCL, launcher folders refused, an existing file is kept). Progress is
  one line per state change on stderr; a live redrawn bar is not done yet. Review round: `--json` escapes C1 controls
  (CSI/OSC), `error.exit_code` is the process code and `warnings[]` is filled, failure messages carry their named values
  (`path`, `name`, `host`, ...) and never show a raw `{placeholder}`, export write failures are exit 6 with a `--force`
  hint, the cover of a downloaded file is named after the file (`SaveJobBoxart`) and is staged then published, a new
  cover fetch leader re-checks the cache, the persisted 429 cooldown seed is clamped to 10 minutes, `CSVCell` also strips
  U+2028/2029, and the UI imports only `app` (export writers and type aliases moved behind it). Catalog case 49 is
  now covered.
- `docs/contracts/cli/ui.md` (T-40): the E-M2 Shell and TUI contract: packages and imports, `cli.Runner` for the Shell, launchers and an interrupt hand-off in `cli.Deps`, service calls per screen, pinned liner v1.2.3 and Charm v2 versions, test plan, and the app gaps for Forja.
- CI job `release tools build` compiles the pinned release tools (goreleaser, cosign, syft) from `tools/*` on every PR, the
  way `release.yml` installs them, so a dependabot bump there that no longer builds is caught before a tag (PR-31-sec).
- T-21c: installer hardening from the #31 reviews. `install.sh`: no `latest` through wget (a redirect could roll it back; pass `--version`), `dir_safe` also refuses a bin_dir with a world-writable non-sticky ancestor (physical path), the FAT exception resolves symlinked parents and stays inside the profile tree. `install.ps1`: a download whose final address is not https is refused (PowerShell 5.1 follows https to http). Tests: parent, sticky, symlinked parent and wget-latest cases; Pester cases for an inherit-only generic ACE and a real http response.
- `docs/qa/T-22-m1-acceptance.md`: the M1 acceptance checklist (T-22) with the evidence source per item, what waits for
  T-20b, and the plan for the mcp slug charset sample.
- `internal/app` (T-20a): the app service behind the four UIs. Catalog: search with a saved session, entry, random,
  platforms, regions, db-info, link ranking with the downloader URL policy applied first (case 28), covers through
  the hardened fetcher (singleflight, per-session negative cache), stale cache fallback (7 d). Downloads: `Enqueue`
  validates every request before queueing any, a Downloader per destination root (`-o` or `download.dir` becomes the
  absolute root; otherwise the profile ROM root), startup `Cleanup`, journal, `Confiner` with the profile launcher
  paths, `Jobs`/`Events`/`Cancel`/`Wait`, the frontend refresh once per batch and only after a Done job (case 46),
  and the history record with title, link index, expected size and error object. Config read path that works on a
  file holding `on_exists=overwrite`; the overwrite-without-force refusal is `invalid_config` (exit 2). `*app.Error`
  has its whole text cleaned of terminal escapes and maps to the exit codes (case 49, service half).
- `internal/i18n` and `locales/`: embedded locales plus an optional external folder (per-key override), automatic
  detection (`LC_ALL`, `LC_MESSAGES`, `LANG`; the Windows preferred UI languages), `interface.language` resolution
  (exact, same language, en_us), named `{placeholders}`, CLDR plural forms, and a per-key fallback to en_us. `en_us`,
  `pt_br`, `es_es` and `ru_ru` are complete (the `errors.<code>.message` and `.hint` table of cli-output section 4 and
  the UI basics); `zh_cn`, `ja_jp` and `hi_in` translate the UI basics and fall back for the rest. A test fails when a
  locale lacks keys it promises, defines keys en_us lacks, or changes placeholders.
- `internal/log`: the slog logger (T-14). A size-rotated file `mothdex.log` under `paths.logs` (`log.max_size_mb`,
  `log.max_files` in total, created with mode 0700/0600) and an optional stderr copy (`log.console`), from the `log.*`
  settings. Standard library only. A log file that cannot be opened never stops the program: `log.New` returns a
  usable logger plus an error to show once as a warning.
- `internal/history`: JSONL transfer history (`Append`, `List` newest first with a `--failed` filter, damaged lines
  skipped) and export to txt (120 columns), json (the `--json` envelope) and csv (RFC 4180, control and format
  characters stripped, formula guard); `ExportTarget` and `WriteExport` give directory naming, format inference and an
  atomic no-overwrite write. `internal/session`: the last search in the `session` namespace, `Resolve(index)` with
  `no_session` and `index_out_of_range`. Case 50 covered.

- `pkg/mothdex`: `KindUntrustedRedirect` (`untrusted_redirect`, exit 4) and `IsUntrustedRedirect`. A redirect to another
  origin (host, scheme or effective port), a fourth hop, or a 3xx without a usable `Location` is refused, not retried,
  does not open the rate-limit circuit and is never `KindNetwork`; the message names the target host only (T-10c).

### Changed

- `docs/ux/gui.md` v1.1 (PR-71-ux, from the UX review of cli#71): top bar fit rule (the title keeps the screen name,
  `ui.gui.bar.will_quit_short`, `Offline` and the badge are never cut), toast width and 2-line wrap with a 6 s locale
  notice, `bg` discs and dialog buttons on `surface`, symbols drawn as shapes, no cut text except titles (wrap, then a
  middle-shortened path), Home tile and footer wrapping, stacked dialog buttons, spinner on the right, and an
  `(A) Continue` hint on the exit notice. After the cli#71 recheck (PR-71-ux-2): a toast that would cover the focus
  moves above the hint bar, a single long word in a tile label shrinks before it is cut, and a disc on `bg` uses `surface`. From the cli#76 review (PR-76-ux): the hint bar fit rule, and the Start word kept
  where Start is the screen's main action.
- Downloader size authority (T-28, implements T-27 / downloader.md 3.2, T-16 cases 31, 32b-32d, 35, 36): the proxy's `Content-Length` decides a transfer. It must be present, ASCII digits and at least 1 (missing, chunked, `0` or malformed is `size_mismatch`, not retried, no body byte read), is pinned across retries (a change is `size_mismatch`), is held to `download.max_file_size`, and replaces the `link.size` space claim in one atomic ledger swap (`disk_full` before the body, a smaller length shrinks the claim). When only the real size crosses 500 MiB (`interface.confirm_downloads` on, `link.size` below it) the job ends `confirmation_required` before the first body byte, carrying the size and a hint; `DownloadRequest.SizeConsent` is `0` (default rule), `app.ConsentAny` (the `-f` of that command, never a session's start-up flag) or the exact Content-Length accepted through Download anyway. `link.size` stays a preflight estimate and a drift warning beyond 1.5x or 0.5x (`JobSnapshot.SizeDrift`, worded by the UI in its language with sizes, also in `warnings[]`); a Content-Length with a leading zero is refused like mothdex-mcp does. By design (downloader.md 3.2 step 6) a catalog size already above 500 MiB skips the real-size confirmation, so the cap and the free space are its only bounds. History records `catalog_size` and `content_length`; the download JSON jobs carry `catalog_size`. The CLI does not offer Download anyway interactively: it fails with the hint to add `-f` (the TUI, Shell and GUI wire the re-queue).
- Downloader contract (T-27, downloader.md §3.2, T-16): the proxy's `Content-Length` is now the size authority for a
  transfer, because the maintainer states `link.size` is scraped and only a rough indicator (cavv-dev/mothdex-api#1).
  The length is required and strict (missing, chunked or `0` is `size_mismatch`), pinned across retries, and the
  file cap, the space ledger and the 500 MB confirmation re-run on it before the first body byte (`confirmation_required`,
  then Download anyway with `DownloadRequest.SizeConsent`). `link.size` stays a preflight estimate and a drift warning.
- `internal/proxy/testdata/sanitize-vectors.json` (T-61 F-1): the `Sanitize` vectors as a shared fixture (`input`, optional `fallback` and `allow_executable`, and an `output` or a stable `error`: `unsafe_name` or `empty_name`). `TestSanitizeVectors` reads it; mothdex-mcp copies the file and checks it for divergence (mcp `download_file`).
- `docs/ux/shell.md` and `docs/ux/tui.md` (UX-sync): record the E-M2 deviations accepted in Decisions D24, and
  three changes from the D24 review: `download` with several indexes prints the `Link n chosen` line for each entry
  that has more than one link; Ctrl+C never exits the Shell (only `exit`, `quit` and Ctrl+D leave); the TUI Entry
  screen shows the platform id and name.
- App service contract (T-20b): `SaveJobBoxart` (cover named after the downloaded file) and `SaveBoxart` (`boxart`
  command) replace `DownloadRequest.Boxart`; exports go through `app`; UIs may also import `internal/i18n` and
  `internal/buildinfo`.
- Contracts: one slug rule for both repos (`^[a-z0-9][a-z0-9-]{0,255}$`, `mothdex.ValidSlug`). `Entry` refuses other
  slugs locally, search drops entries with an unsafe slug before numbering (`dropped` in `search` JSON, a warning), and a
  single-entry answer with one is `api_incompatible`.
- T-16 catalog: cases 51 and 52 (installer launcher path injection and permissions) are now Covered by
  `tests/installer/cases.sh`, `nonroot.sh` and `install.Tests.ps1`; 51 of 52 cases are Covered, only 49 (terminal
  escapes in the UI output) is Pending.
- Contracts follow the T-20a fixes and the T-21 installer: `Events` is never lossy (per-subscriber queue), the
  journal entry carries its destination root and cleanup is per root, a failed session save deletes the stored
  session, and the installer launcher is opt-in (D22) with the root-only FAT share exception (TH-31).
- App service contract (T-20a review): capability method names as implemented, UI packages import only `app`
  (aliases for internal types), one downloader per destination root, and the service writes boxart.
- Release and profile contracts follow the T-21b installer: `checksums.txt` also lists SBOMs, the exact-line
  checksum rule, the `install.ps1` architecture mapping, and the RetroBat `bin_dir` in `%LocalAppData%`.
- CLI conventions §7: English error strings for `invalid_request`, `unmapped_platform`, `untrusted_redirect` and
  `unsafe_name`; `path_rejected` now describes a refused destination, not a file name (that is `unsafe_name`).
- Contracts: `Service.Cover` returns the cached reader and content type (not a path), `internal/cover` owns the
  cover DNS port (the downloader `Resolver` port is dropped from downloader §8), and cache §4 says how T-20 wires it.
- `internal/config`: `download.on_exists=overwrite` from the config file or `MOTHDEX_DOWNLOAD_ON_EXISTS` is rejected
  (exit 2) unless `Options.Force` (`--force`) is set; case 22 is covered.
- `internal/proxy`: `finalize` and `Cleanup` split into smaller steps, `FS.Open` returns a `ReadFile` with `Stat`
  (no type assertion), `Result.Path` documented as absolute; test helpers use `bytes.Reader`, the memory-backed
  directory test asserts on `/dev/shm` when it is tmpfs, and stale `dest_outside_root` wording is gone.
- Downloader contract (T-17 architecture pass): same-device staging inside the destdir (no double write), the
  batch keeps finalized names so `overwrite` never replaces them, `Retry-After` capped at 15 min, absolute
  `Record.Path`, and what the app service needs from the downloader (ids at submission, per-job cancel).
- Downloader contract: within one batch, a name collision under `on_exists: overwrite` is resolved by rename,
  never by replacing another job's file; the injected ports (`FS.Open`, `FS.SyncDir`, `Journal`, `History`) and the
  history `Record` are documented. `download` JSON gains `raw_filename` and `hash` (additive).
- System profiles map 40 to 48 Mothdex platform ids per frontend (Batocera, EmuELEC, RetroBat, EmuDeck, RetroDECK,
  Recalbox) from the T15b research; arcade ids (D18) and `pc` (D19) stay unmapped on purpose. Contracts document the folder
  rules and that the launcher-folder check is lexical and is repeated after path resolution.
- API client contract: a refused redirect (another origin, a scheme change or more than 3 hops) is the
  non-retryable kind `KindUntrustedRedirect` (error code `untrusted_redirect`, exit 4), never a network error.
- Profiles contract: probe type `files`, the `${MATCH}` variable and the `folders_verified` flag (T-15).
- Cache contract documents the `AllowStale` and `WithTTL` options and the best-effort rename retry on Windows.
- API client and config contracts: `http` base URLs are accepted only for loopback IP literals, not `localhost`.
- Contracts: `version` output shape (`version`, `commit`, commit `date`, `go`, `os`, `arch`; empty in dev builds)
  and the release-artifact contract for `install.sh` (archive names, 9 targets including armv6, `uname` mapping,
  checksum and optional cosign verification).
- Config contract records the T-11 decisions: portable paths apply with any config file, config errors carry no
  `file:line`, `config reset` on a missing file writes only `version: 1`, and `mothdex.ValidateBaseURL` is the only
  rule for `api.base_url`.
- Downloader and related contracts updated with the 14 change requests from the T-16 threat model: proxy-only URL
  policy, `Sanitize` spec and executable deny-list, no-replace finalize, space reservation ledger, zip caps, cover fetch
  SSRF guard, refresh URL policy, platform-id and folder validation, Windows junction-safe confinement. New config key
  `download.max_file_size`, new error code `unsafe_name`, new flag `--allow-executable`.

### Added

- T-21b: `install.sh` (POSIX sh; Batocera, EmuELEC, Recalbox, Lakka, generic Linux, macOS) and `install.ps1`
  (Windows, RetroBat). Downloads only from the GitHub release of `Or4cu1o/mothdex-cli` over https, always verifies
  SHA-256 from `checksums.txt`, and also `cosign verify-blob` or `gh attestation verify` when the tool is present
  (a present tool that fails aborts). `--version` pinning, `--dry-run`, `--uninstall`, profile `bin_dir`, a fixed
  launcher template written only to the profile launcher folder (path allow-list, marker, never overwrites a
  user's file). Tests: shellcheck, 193 container checks (Alpine and Debian, no network, simulated Batocera and
  EmuELEC trees, fake release, a second pass as a non-root user) and Pester-style checks for `install.ps1` in CI (`installer.yml`). The launcher is opt-in (`--launcher`, `-Launcher`) in v0.1 because `mothdex tui` does not exist yet;
  wget is used only if it is GNU Wget and a signature tool (cosign or a logged-in gh) is present, because wget can follow an https to http redirect (busybox wget does not verify TLS and is refused); on exFAT/FAT/NTFS share partitions of Batocera
  and Recalbox, root installs get a documented, warned exception to the world-writable refusal.
- `internal/cover`: cover fetch hardening (T-16 CR-9, cache.md section 4): https only, no connection to loopback,
  private, link-local, CGNAT, multicast or special addresses (checked after DNS and again in the dialer Control hook),
  at most 3 redirects each re-checked, 5 MiB cap, Content-Type must agree with the magic bytes (jpeg, png, webp, gif;
  SVG refused), header-only size check of at most 4096 x 4096. Violations are a cache miss. Cases 47 and 48 covered.

- T-18: tests for T-16 cases 14, 15 (loader side), 22 (configuration half), 44 and 45 in `internal/config` and `internal/library`; the catalog marks 14, 44 and 45 as covered.
- `internal/library` and `profiles/*.yaml`: system profiles for Batocera, EmuELEC, Recalbox, Lakka, RetroBat, EmuDeck,
  RetroDECK and generic. Detection is a pure function over an injected file tree (priority, ambiguity and any doubt fall
  back to generic with a warning), `DestDir` with platform-id and folder confinement, folder overrides, unverified-item
  reporting, and the refresh hook restricted to `http://127.0.0.1:1234/reloadgames` or `[::1]` (3 s, no proxy, no
  redirects, non-fatal). Only the 15 platform ids confirmed in the T1e research are mapped to folders; the rest stay
  unmapped until sourced. A `profile.rom_root` (or any `DestDir` result) inside a launcher folder is refused
  (`Profile.IsLauncherPath`, per component and look-alike aware).
- `internal/testutil`: `fakeresolver` (scripted DNS), `zipfix` (zip bomb, overlapping-member, declared-size and member-count
  fixtures) and `realfs` (real-directory helpers: links and Windows junctions, tree snapshot, case-sensitivity probe) for
  the downloader tests (T-18). gosec is not run on `internal/testutil`.
- `internal/proxy`: the downloader (T-17, proxy links only, D16). `Sanitize` for server-supplied names (same rules on every
  OS, executable deny-list, fallback name), URL policy (https, exact allowed host, no user info, port 443, no IP or IDN),
  confinement of the destination directory per component and after the OS resolved links (`GetFinalPathNameByHandle` on
  Windows), a real FS over `os.Root`, a no-replace finalize per OS (Linux `renameat2`, macOS `renameatx_np`, Windows
  `MoveFileExW`) with link and placeholder fallbacks and an EXDEV copy, `on_exists` (skip, rename up to 99, overwrite
  only with `--force`), a per-filesystem space ledger, name reservation, in-flight journal and startup cleanup, retry
  policy with injected clock and sleeper, zip CRC and upstream hash checks with caps, fsync of file and directory before
  `Done`, and one history record per job. Adds `golang.org/x/text` and `golang.org/x/sys`.
- T-18 audit round: case 39 ages the symlink target (a following cleanup would delete it), case 24 asserts casefold collisions on every file system, a finalize fallback chain test (hard link, O_EXCL placeholder, second writer in each step) and a launcher-behind-a-link test on a real detected profile. The rename-policy subtest runs in both the hard link and the placeholder step, with titles that name the step.
- T-18: `fakefs` counts reads (`OpRead`, `BytesRead`); the case 31, 32, 41 and 42 tests now prove abort at size+1, the exact size limit, bounded verification reads and a stop right after a cancel.
- T-18: tests for 40 of the 52 T-16 threat-model cases against the downloader (`internal/proxy/cases_*_test.go`):
  URL policy, redirects, gzip, sizes, TLS, platform injection, symlink and junction destinations, launcher folders,
  on_exists races, disk full, cross-device copy, cancel, startup cleanup, zip bombs and the Sanitize invariants
  (property and fuzz). The catalog marks each case with its test; the other 12 belong to other packages.
- `internal/testutil/fakefs`: `proxy.FS` and `proxy.Finalizer` doubles over a confined temp root with fault injection
  (ENOSPC mid-write, EXDEV, unsupported no-replace rename and hard link), scripted free space and device ids, hooks
  between steps, a call log and a Sync spy, for the downloader disk, partial-file and race cases (T-18).
- `internal/cache`: on-disk cache (search, entry, meta, info, covers, session, state) with canonical request keys,
  per-namespace TTL, sidecar metadata, stale reads, a 200 MB cap with expiry-first then LRU eviction, atomic writes,
  an injected clock and private file modes (0700/0600).
- `internal/testutil/fakeproxy` and `internal/testutil/fakeclock`: scripted TLS fake of the download proxy (truncate,
  stalls, transient 404, 429, Content-Length mismatch, gzip, redirects, malicious Content-Disposition, oversized body)
  driven by a fake clock, plus a catalog of the 52 downloader test cases from the T-16 threat model, all pending until
  the downloader exists.
- `internal/config`: typed configuration with the precedence defaults < YAML file < `MOTHDEX_*` environment < flags
  (per key, with the source of each value), closed schema v1 validation (types, ranges, `download.max_file_size`,
  `download.prefer.size`, `profile.*`), OS default paths and portable mode, and atomic `set`/`reset` of the YAML file.
- `mothdex` binary embeds fallback CA roots (`x509roots/fallback`) for systems without a CA bundle; `pkg/mothdex` has
  no option to disable certificate verification, and `WithHTTPClient` callers own their TLS policy.
  `info.error` messages lose Unicode control and format characters at parse time (defense in depth).
- `pkg/mothdex`: client for the Mothdex API v1 (search, entry, random, platforms, regions, info) with typed
  errors (HTTP 200 `info.error` included), client-side rate limit (5 req/s), 429 handling, a breach circuit,
  bounded retries with backoff, per-attempt timeouts and context cancellation. Recorded API fixtures live in
  `pkg/mothdex/testdata/api-v1/`; `tools/record-fixtures` re-records them (developer tool, not shipped).
- Design documentation in `docs/`: contracts for the API client, app service, downloader, cache, config,
  system profiles and machine output; ADR-0001 (stack) and ADR-0002 (downloader without `Range`); UX
  conventions (Shell, TUI, `--prefer`); research notes. Adds the config key `download.prefer.size`.
- Release pipeline: GoReleaser OSS configuration for 9 targets (linux
  amd64/arm64/armv7/armv6/386, windows amd64/arm64, darwin amd64/arm64; static,
  trimpath, reproducible timestamps), `checksums.txt`, SBOMs, keyless cosign
  signature, GitHub artifact attestations, a tag-only release workflow
  (semantic-version tags on `main`, per-job permissions, no dependency cache,
  signature and attestation verification before publishing) and a snapshot check
  on pull requests touching it (`scripts/verify-dist.sh`, double build). Release
  tools are pinned in `tools/*/go.mod`. Nothing is published to package managers.
  Artifact naming, verification and owner-side settings are in `docs/release.md`.
- `internal/buildinfo`: version, commit and commit date of the binary
  (ldflags, with a `runtime/debug` fallback for `go install` builds);
  `mothdex` prints them.
- Project skeleton: Go module, package layout with placeholders (including `internal/app`), minimal
  `mothdex` binary that prints its version.
- GPL-3.0 license, governance documents, issue and pull request templates.
- CI for pull requests and `main` (golangci-lint, `go test -race` on Linux,
  Windows and macOS, govulncheck, gitleaks) with actions pinned by commit SHA.
- Dependabot for Go modules and GitHub Actions.

### Fixed

- On Windows the GUI window is shown and raised explicitly after it is created: a process started hidden (RetroBat runs the Port's
  `.bat` with a hidden window style) can have the first show call answered with the start-up show state, so the window never appeared.
  It asks again once if the window is not shown, and logs how many calls it took (`sdl: window shown`, for B11) (PRT-G12).
- `mothdex-gui --probe` and the diagnostics line read a relative `LD_LIBRARY_PATH` entry from the current directory, as the
  loader does: `LD_LIBRARY_PATH=lib` with the library in `./lib` is `ld_library_path`, not `other`.
- T-72 (High, DLL planting; Sentinela T-70, IC-8): on Windows `mothdex-gui.exe` calls `SetDefaultDllDirectories` with the application folder
  and System32 before it loads `SDL2.dll`, and does not load it if the call fails. `LoadLibraryEx` with those flags already protected
  `SDL2.dll`, but SDL loads `vulkan-1`, `opengl32`, `XInput` and `hid` later with a plain `LoadLibrary`, which searches the working
  directory and `PATH`. `TestPlainLoadLibraryIgnoresThePathAndTheWorkingFolderOnceSDLIsOpen` plants a DLL in both and checks that a plain
  load does not find it while a DLL beside the executable and a System32 DLL the process does not already hold (`winhttp.dll`) still load;
  the Windows job of `gui-spike.yml` runs it as its own named step. A failure to restrict the search path has its own error, `ErrSearchPath`,
  not `SDL2 was not found`. IC-13 (the diagnostics line) is in T-73.
- T-90 (ports.md PRT-G10): the interface language also follows the first entry of `LANGUAGE` when `LC_ALL`, `LC_MESSAGES`
  and `LANG` are all unset, or the one that decides is `C` or `C.UTF-8` (EmuELEC sets `LANG=C.UTF-8` and keeps the
  language only in `LANGUAGE`). A `C` locale with no `LANGUAGE` is still English, and a real language in `LC_ALL`,
  `LC_MESSAGES` or `LANG` still wins.

- `download` with no `-o` and no `download.dir`, when the profile's default ROM folder does not exist, now fails with `path_rejected` (exit 6) and a hint that names the folder and the two ways out (`-o <folder>` or `mothdex config set download.dir <folder>`), instead of a generic `invalid_request` with an unrelated hint (T-26, from Ensaio's T-43 S5). The folder is not created for the user.
- Shell (T-41-fix, from the T-43 acceptance, S1): `info` and `boxart` with a list or a range (`info 2-3`, `boxart 1-2`) now run once for each entry with the same flags,
  as shell.md section 4 always said, instead of failing with "accepts 1 arg(s)"; the exit code is the first failure and the later
  entries still run. shell.md also records that Ctrl+D with stdout redirected ends with the last command's code (S4) and the 0-column
  terminal limit (S3). The double Ctrl+C of S2 is already gone from main (#64: Ctrl+C never leaves the Shell).
- T-25 backlog sweep: `Enqueue` removes the directories it created for earlier `-o` roots when a later root cannot be opened; `config.Set` itself refuses a stored `download.on_exists=overwrite` (the check moved from `app.ConfigSet`); `SaveJobBoxart` looks the job up by `JobID` in what the service recorded (bounded to 1000), so a forged snapshot cannot choose the folder or the entry; `history -e json` goes through the same C1 escaper as `--json` (`app.EscapeC1`); `SearchPage.SessionStale` and a warning when the search session can be neither saved nor cleared; a page whose results were all dropped says so instead of advising fewer words. Already done earlier and kept: journal entries carry their root (one root's Cleanup leaves the others), U+2028/2029 are stripped.
- T-20c and T-22 follow-ups: `mothdex.ValidSlug` (`^[a-z0-9][a-z0-9-]{0,255}$`, one rule with mothdex-mcp) and the inbound policy of api-client section 2. `Search` drops results with an unsafe slug before numbering and before the session is saved (`SearchPage.Dropped`, the `dropped` field of the search JSON, and a warning on stderr and in `warnings[]`), `Entry` returns `api_incompatible` for such an answer, `Random` skips it, and `Entry` refuses an unsafe slug locally. `isTerminal` is a real TTY check (`golang.org/x/term`, BSD-3, maintained by the Go team): `/dev/null` and `NUL` are character devices, so `mothdex download a b </dev/null` prompted, read EOF and exited 130 instead of `confirmation_required` (2) (F3; the Shell uses the same check). `info` on an unknown slug says `No entry found for <slug>.` instead of repeating the code (F5). Crivo's suggestions: byte counts in error messages are sizes (`1.5 MB`), `info` without an argument points at `mothdex info --help`, and a single download cancelled with Ctrl+C prints nothing besides the exit code 130.
- `internal/cache` on Windows: readers open cache files with `FILE_SHARE_DELETE`, and the replace uses `FileRenameInfoEx` with `FILE_RENAME_POSIX_SEMANTICS` (Windows 10 1809, NTFS; `os.Rename` falls back where unsupported), because `MoveFileEx` still refuses a target with an open handle. A `Put` renaming a new version over an item that a reader holds open no longer fails with "Access is denied". The bounded rename retry could not beat a busy reader (`TestConcurrentGetAndPutKeepTheLatestItem` failed after 59 s on windows-latest); the retry stays as a second line of defence. Regression test `TestPutReplacesAnItemThatAReaderHoldsOpen` holds a reader open across the Put, with no waits.
- `internal/app` test `TestCoverFromCacheThenFetchSingleflightAndNegativeCache` no longer fails about 1 run in 40 under `-race`: the gate opens only after all five callers joined the single fetch (a join counter on the in-flight call replaces the sleep polling).
- Config `profile.folders` values reject launcher-folder look-alikes (`portſ`, `wındows`) and the full set of Windows
  device names (`COM0`, `LPT0`, superscript digits); `api.base_url` rejection messages (load and `set`, client validation) never echo the URL userinfo, and a URL that does not parse is
  replaced by a placeholder; the API client
  accepts `http` only for loopback IP literals, not `localhost`.

[Unreleased]: https://github.com/Or4cu1o/mothdex-cli/commits/main
