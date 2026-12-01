# Contract: install state file

Status: draft v1 (T-111) · Owner: Alicerce · Writers: `install.sh`, `install.ps1` (Guindaste, T-113 b), `internal/update`
(T-116) · Readers: `internal/update`, installer `--uninstall` · Risk: High (supply chain; it decides what upgrade and
uninstall touch) · Spec: `beta-adjustments-spec.md` §2 and §5 (workspace `docs/contracts/`) · Threat model:
[`T-110`](../../security/T-110-threat-model-beta-adjustments.md) TM-11 to TM-14 and TM-33.

The file records what an installer run put on the machine. It has two jobs. It tells `mothdex upgrade` that the
installation is managed, and it tells `--uninstall` which alias and PATH entry the installer created, so that nothing
else is removed. It is a record, not an authority: every reader checks it against the disk (§4).

## 1. Location

One file, **`.mothdex-install.json`**, in the install folder, next to `mothdex` or `mothdex.exe`:

| System | Default install folder (`dir`) |
|---|---|
| Windows | `%LocalAppData%\Programs\mothdex`, or `-BinDir` |
| Linux, macOS, WSL (`generic`, `emudeck`, `retrodeck`) | `~/.local/bin`, or `--bin-dir` |
| Batocera / EmuELEC, Lakka / Recalbox | `/userdata/system/bin` / `/storage/.local/bin` / `/recalbox/share/system/bin` (profiles.md), or `--bin-dir` |

The leading dot keeps it out of `ls` in a shared `~/.local/bin`. Readers find it from the running binary, never from
configuration: `filepath.Dir` of `os.Executable()` after `filepath.EvalSymlinks`. A symlinked `mdex` therefore leads
to the real folder.

## 2. Format (schema v1)

UTF-8 JSON, one **flat** object, **no BOM**, at most 16 KiB.

- **Canonical layout:** one field per line, two-space indent, in the order below. Writers always emit exactly this
  layout. Go writes with `json.MarshalIndent(v, "", "  ")` on a flat struct.
- **PowerShell 5.1** writes with `[IO.File]::WriteAllText` and `UTF8Encoding($false)`, because
  `Set-Content -Encoding UTF8` adds a BOM. Readers still strip one leading BOM.
- **TM-14, never code.** The file is never sourced or evaluated. `install.sh` reads it line by line with one strict
  regex per key; paths are limited to the installer's charset `A-Z a-z 0-9 _ . / + -`, so they need no JSON escapes.
  `install.ps1` uses `ConvertFrom-Json`, and Go uses `encoding/json` with `DisallowUnknownFields` off. A line or value
  that fails its rule makes the whole file invalid (§4).

```json
{
  "schema_version": 1,
  "source": "installer",
  "installer": "install.ps1",
  "dir": "C:\\Users\\ana\\AppData\\Local\\Programs\\mothdex",
  "version": "0.2.0",
  "target": "windows_amd64",
  "profile": "retrobat",
  "gui": true,
  "alias": "mdex",
  "alias_kind": "hardlink",
  "alias_file_id": "2861457364:65536:183745",
  "path_added": true,
  "path_kind": "user_env",
  "path_file": "",
  "path_value": "C:\\Users\\ana\\AppData\\Local\\Programs\\mothdex",
  "launcher": "C:\\RetroBat\\roms\\windows\\Mothdex.bat",
  "installed_at": "2026-11-26T14:00:00Z",
  "updated_at": "2026-11-26T14:00:00Z",
  "updated_by": "installer"
}
```

| Field | Type and rule |
|---|---|
| `schema_version` | integer, `1`. A reader that finds a higher number treats the installation as unmanaged (§4). |
| `source` | always `"installer"`. Packages or other tools that write a file like this one in the future use a different value. |
| `installer` | `"install.sh"` or `"install.ps1"`. A run through `install.cmd` reports `install.ps1`. |
| `dir` | absolute install folder, written as the installer resolved it |
| `version` | installed version, SemVer without `v`, the same as `mothdex version` (cli-output.md §3.1) |
| `target` | `<os>_<arch>` of the installed archive (release-artifacts.md §2) |
| `profile` | the profile id the installer used (`generic`, `retrobat`, `batocera`, …) |
| `gui` | `true` when `mothdex-gui` (with `SDL2.dll` and the licence notices on Windows) was installed |
| `alias` | `""` when no alias was created. Otherwise it matches `^[a-z][a-z0-9-]{1,15}$` and is not on the TM-12 deny-list (`mothdex`, `mothdex-gui`, `con`, `prn`, `aux`, `nul`, `com0`-`com9`, `lpt0`-`lpt9`). |
| `alias_kind` | `"symlink"` (Unix, relative target `mothdex`), `"hardlink"` (Windows), or `""` when there is no alias |
| `alias_file_id` | Windows hard link only: the file ID the link had when it was last created, written `<volume serial>:<index high>:<index low>` in decimal from `GetFileInformationByHandle`, and matching `^[0-9]{1,10}:[0-9]{1,10}:[0-9]{1,10}$`. `""` for a symlink or no alias. It identifies a stale link of ours: one that still names an older `mothdex.exe` because a relink failed. Added after v1 was first written, so a state without this field stays valid and counts as `""`, and it is the one field whose line may be missing from the canonical layout. |
| `path_added` | `false` when the PATH already held `dir`, with `--no-modify-path`, or when the write failed |
| `path_kind` | `"user_env"` (Windows user `Path`), `"rc_line"` (a line in `path_file`), `"fish"` (`fish_add_path`, with `path_file` the `config.fish` that was written), or `""` |
| `path_file` | absolute rc file path, or `""` |
| `path_value` | the exact text added: the folder for `user_env`, or the full TM-9 line `export PATH="<dir>:$PATH" # mothdex` for `rc_line` |
| `launcher` | absolute path of the Port or launcher written, or `""` |
| `installed_at`, `updated_at` | RFC 3339 UTC |
| `updated_by` | `"installer"` or `"upgrade"` |

Readers ignore unknown fields. Adding a field keeps `schema_version: 1`.
- **`internal/update` keeps unknown top-level fields** when it rewrites the state, for example fields written by a
  newer installer. It decodes them as raw JSON and writes the known fields on top. Unknown fields go after the v1
  fields, one line each, in compact JSON and in their original order. It never acts on an unknown field. Unknown fields still count toward the 16 KiB cap: a file over the cap is `bad_state`.
- **The installers write the fields they know.** A newer installer is the one that knows the newer fields.
Removing a field or changing its meaning bumps the version.

## 3. Who writes it, and when

- **Installer, last step of a successful install or reinstall,** after the binaries are in place and `--version`
  passed (TM-11), and after the alias and PATH entry. A reinstall keeps `installed_at` and keeps the `path_*` fields when it adds nothing new, then rewrites
  the rest. `--dry-run` writes nothing.
- **Exception: relinking a Windows alias that is ours** (R-145). The alias is part of the binary set, so it follows
  `mothdex.exe` and is relinked right after the swap, even when the new binary's `--version` then fails. The
  installer keeps a failing binary in place and does not restore it, so `mdex` and `mothdex` start the same file.
  - At the same moment the installer rewrites only `alias_file_id` in the existing state, so the field always
    describes the link on disk.
  - Everything else still waits for `--version` to pass (TM-11): creating, renaming or removing an alias name, PATH,
    and the rest of the state.
- **Reinstall without a valid state** (0.1.x, a lost or invalid file, or an earlier failed write; T-124). The
  installer adopts an existing alias instead of treating its own link as taken. It looks only at the candidate names:
  the `--alias` given to this run, or else the default names in order (`mdex`, then the fallback `mthd`). It adopts
  the first one that is **provably ours** (§4) and records it; no second link is created. A name that fails the test
  is foreign, as before.
  - **Leftovers go after the write.** Once the new state is written, every default name (`mdex`, `mthd`) that is
    provably ours and is not the recorded `alias` is removed, and the installer says so. This covers `--no-alias`
    (`alias: ""`) and an `--alias` that names another link. A failed write leaves them all in place.
  - **An unusable `--alias`** (taken, or the link cannot be created) does not leave the install without a shortcut:
    a provably-ours default is kept and recorded instead, as with a recorded alias.
- **Installs from 0.1.x** have no file. Running the one-line installer again creates it; until then `mothdex upgrade`
  reports `update_unavailable` (update.md §6).
- **`internal/update`, after a successful swap and its check (update.md §4).** It sets `version`, `target`, `gui`,
  `updated_at` and `updated_by: "upgrade"`. After relinking a Windows alias it also sets `alias_file_id` to the new
  link's ID. It never changes `dir`, `alias`, `alias_kind`, `path_*`, `profile` or `launcher`.
- **Writing is atomic.** The writer creates a temporary file in the same folder with `O_EXCL`, then renames it over
  the old one (`os.Rename`; `[IO.File]::Replace` or `Move-Item -Force` on Windows). It refuses when
  `.mothdex-install.json` is a link or a reparse point. The file mode is `0644`, asked at creation and applied again
  only through the open file, never in a folder without permission bits (T-141). On Windows it inherits the folder
  ACL. Folder permissions are the installer's job (TH-31): the file holds no secret.
- **If the write fails,** the installer warns `mothdex upgrade will not be available for this install` and still
  exits 0. The install itself is complete.
  - **No unrecorded alias** (T-124). The installer then removes the alias that this run created, only if it is still
    provably ours (§4), and says so. An alias that existed before the run (recorded or adopted) stays. When a run
    replaces a recorded alias with a new name, the old one is removed only after the new state is written, so a
    failed write leaves the old state and the old alias matching.
  - A PATH entry added by this run stays, unrecorded, as for 0.1.x installs: removing it would break the install.
- **`--uninstall`** deletes the file last, after it has removed what the file names.

## 4. Who reads it, and the checks

**Every reader re-validates every value** (TM-14). An invalid file counts as absent: the reader warns and touches
nothing the file names.

**`internal/update`** (managed check, TM-33; update.md §6). The installation is managed only when all of these hold.
Otherwise the result is `update_unavailable`, with `details.reason` set to the first check that failed:

| Check | `reason` |
|---|---|
| the file exists and holds valid JSON within 16 KiB | `no_state` / `bad_state` |
| `schema_version == 1` and `source == "installer"` | `state_newer` / `not_installer` |
| `dir`, cleaned and with symlinks resolved, equals the folder of the running binary (case-insensitive on Windows) | `moved` |
| the folder passes the installer trust rules: not a link or reparse point, not writable by others (Unix mode `o+w`; group write is accepted, as in the installer, because a user-private group with umask 002 makes `0775` common), and on Windows no write ACE for Users, Everyone or Authenticated Users | `untrusted_dir` |
| the folder's owner is trusted, and a temporary file can be created and removed in it. The write probe runs only inside `Apply`, after the update lock is taken. `Check`, `SkipReason`, the notices and `CleanupOld` use the read-only part of this gate (state, folder and owner rules), so a check never writes in `dir`. **Unix:** the owner is the effective user, so `sudo mdex upgrade` on a user install is refused. **Windows:** the owner is in install.ps1's trusted set: the token user, the token's default owner (Administrators when elevated), SYSTEM (`S-1-5-18`), Administrators (`S-1-5-32-544`) or TrustedInstaller. The broad write-ACE and reparse-point rules of the row above still apply. | `not_owner` / `read_only` |
| every field passes its §2 rule, `version` is valid SemVer, and `target` is the running binary's `GOOS_GOARCH` | `bad_state` |

The file never redirects a write. Upgrade writes only to the running binary's folder and only the names in update.md
§4, so editing `dir` gains nothing.

**Installer `--uninstall`.** It removes only what the file names, and only after checking it on disk:

- **Alias:** removed only when it is a symlink to `mothdex`, or on Windows a hardlink whose file ID equals that of
  `mothdex.exe` or the recorded `alias_file_id` (TM-12, TM-13). Otherwise it stays, with a warning. The same test
  decides whether a reinstall may relink it.
- **Provably ours**, the test used without a recorded alias (§3, and uninstall without a state below). The name passes
  the §2 `alias` rule and deny-list, sits in `dir`, and is either a symlink whose link text (read, not resolved) is
  exactly `mothdex`, or on Windows a regular file whose file ID equals that of `mothdex.exe`, read before any swap or
  removal of `mothdex.exe`. A stale Windows link (an older file ID) cannot be proved without the state, so it stays.
- **PATH** (TM-8, TM-10): on Windows, removes exactly the `path_value` entry from the raw user `Path` and leaves the
  rest byte for byte. On Unix, removes only lines equal to `path_value`, and only when `path_value` is the TM-9 line
  for `dir` and `path_file` is one of `~/.bashrc`, `~/.bash_profile` (bash login file on macOS), `~/.zshrc`, `~/.profile` or `~/.config/fish/config.fish` under the
  current `HOME`.
- **Launcher:** only when the file still carries our marker (ports.md).
- **Update lock:** `.mothdex-update.lock` (update.md §3), with or without a state, only when it is a regular file, never
  a link or reparse point. It names nothing, so it is removed by its exact name.
- **Without a valid state file** (0.1.x installs, a lost or invalid file; T-124), uninstall removes the binaries and
  only the one kind of thing it can prove: an alias among the candidate names (the `--alias` given to this run, and
  also `mdex` and `mthd`) that is provably ours, checked before `mothdex` is removed. Such a link would dangle once the
  binary goes, or on Windows keep a copy of it alive. It never removes a PATH entry or rc line without the state, and
  says so.

Other readers (`mothdex logs bundle` manifest, `mothdex version -v`) may show `version`, `profile`, `gui` and
`alias`. They never show `dir` or paths without the home-folder replacement of logs.md §6.

## 5. Tests (owners: Guindaste for installers, T-116 for Go)

- **Installers** (`tests/installer`):
  - the file is written after the install, with no BOM;
  - reinstalling keeps `installed_at`;
  - `--dry-run` writes nothing;
  - uninstall removes only the alias and PATH entry the file names, and leaves a foreign `mdex` in place;
  - without a valid state, a reinstall adopts our own `mdex` (no `mthd`), and uninstall removes it but leaves a
    foreign `mdex` and every PATH line; a failed state write leaves no alias created by that run;
  - the TM-14 hostile state (`alias=../../etc/x`, `path_file=/etc/profile`, a value holding `$(touch /tmp/p)`)
    removes nothing and runs nothing.
- **Go:** a table of state files covering every row of §4, each with its `reason`; a copied state file, a
  group-writable folder and `sudo` are refused; a BOM is accepted.
