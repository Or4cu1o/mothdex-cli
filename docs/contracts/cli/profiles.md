# Contract: system profiles (`internal/library`, `profiles/*.yaml`)

Status: draft v1 (T-2 phase 2) · Owner: Alicerce · Implementer: Forja (T-15) · Installer consumer: Guindaste (T-21) · Risk: Medium
Sources: [T1e research](../../research/T1e-emulation-systems.md) (Sonda), PLAN §9 errata, [`mothdex-db/platforms.py`](https://github.com/cavv-dev/mothdex-db/blob/main/platforms.py) (Mothdex platform ids).

A profile tells the CLI **where ROMs go** on a given system, where the installer puts the binary and launcher, and how
to make the frontend notice new files. Profiles are **data** (YAML embedded in the binary, overridable by the user);
the Go code only evaluates them.

## 1. Principles

- **Fail safe to `generic`.** Any doubt (no match, ambiguous match, ROM root missing or not writable, unreadable
  probe) selects `generic` and adds a warning. Detection never fails a command.
- **Unverified facts are labelled.** Each probe, path or hook carries `verified: true|false` (from T1e). `profile show`
  prints unverified items, so community beta testers (D4) can confirm them.
- **The user always wins:** `--profile <id>` › config `profile.id` › auto-detection. Config can override the ROM root
  and individual folder names.
- Detection is a **pure function** over an injected environment (`fs.FS` rooted at `/`, `GOOS`, home dir, executable dir,
  env lookup). Tests use fake file trees and no real system.

## 2. Profile schema (YAML, `schema: 1`)

```yaml
schema: 1
id: batocera                 # [a-z0-9-]+, unique
name: Batocera
os: linux                    # linux | windows | darwin | any
priority: 100                # higher wins when several match; ties => ambiguous => generic
detect:                      # all `all` probes must pass, plus at least one `any` probe when `any` is present
  all:
    - { file: /usr/share/batocera/batocera.version, verified: true }
  any: []
roms:
  root: /userdata/roms       # may use ${HOME}, ${EXE_DIR}, ${CONFIG:<key>}, ${MATCH}
  root_verified: true
  folders_verified: true     # whether the `folders` names are confirmed (omitted = false)
  layout: per_system         # per_system (folder from map) | per_platform_id (folder = Mothdex id)
  unmapped: error            # error | platform_id  (what to do for a Mothdex platform missing from `folders`)
  folders: { md: megadrive, scd: megacd, ps1: psx }   # Mothdex platform id -> folder (see §5)
bin_dir: { path: /userdata/system/bin, verified: false }   # persistent dir for the installer (T-21)
launcher:                    # Port / launcher created by the installer; kind none = no launcher
  kind: sh                   # sh | bat | none
  dir: /userdata/roms/ports
  verified: true
refresh:                     # after a download batch
  kind: http_get             # http_get | manual | none
  url: http://127.0.0.1:1234/reloadgames
  timeout: 3s
  verified: true
```

Probe types, all read-only: `file` (exists), `dir` (exists), `os_release: {KEY: value}` (`/etc/os-release`, exact and
case-sensitive match), `glob` (at least one match, ≤ 2 path levels of wildcards), `config: <key>` (the config value is
non-empty and the path exists), `files: [path, …]` (every listed file exists; used for RetroBat's `RetroBat.exe` +
`retrobat.ini`). Exactly one type per probe. A probe that errors (permission, I/O) counts as **not matched**.

**Variables** (T-15, accepted): `${HOME}`, `${EXE_DIR}`, `${CONFIG:<key>}` (only the keys the loader allows) and
`${MATCH}`. `${MATCH}` is the path found by detection, taken from the first passing probe that yields one (`all`
probes in order, then the matching `any` probe):

| Probe | `${MATCH}` |
|---|---|
| `file` | directory of the file |
| `files` | directory of the **first** listed file |
| `dir` | the directory |
| `glob` | the first match in sorted order (a warning names the others when several match, e.g. two SD cards) |
| `config` | the configured path if it is a directory, otherwise its directory |
| `os_release` | none |

`${MATCH}` is valid only in paths used **after** detection (`roms.root`, `bin_dir.path`, `launcher.dir`,
`roms.scanned_roots`), never inside
a probe. The loader rejects a profile that uses `${MATCH}` when none of its probes can yield a path. At runtime an
empty `${MATCH}` makes the root unresolvable, so detection falls back to `generic` (§1).

`folders_verified` covers the whole `folders` map; when it is false (or omitted), `profile show` lists "folder
names" among the unverified items. Current values: `true` for Batocera, EmuELEC and RetroBat; `false` for Recalbox,
EmuDeck and RetroDECK (inferred names, T1e §4).

`folders` keys must be Mothdex platform ids from `/platforms`; unknown keys are a load warning. **Values** (T-16 CR-2,
CR-3) must be a single local component (`filepath.IsLocal`, no separator), and the loader **rejects** (error, profile
not loaded) any value equal to a launcher folder (the list below, or the last component of `launcher.dir`), so a
download can never land where the frontend runs scripts.

**Launcher folders (T-138a, T-138b).** One list for every profile (`config.LauncherFolders`): `ports`, `ports_scripts`, `windows`; ROCKNIX `heroic`, `moonlight`, `mplayer` (they run `.sh`,
T-136 §2.3); muOS `scripts`, `script`, `port`, `externalports`, `externalport`, `external`, `apps`, `app` (auto-assigned
to "External - Ports", T-136 M21). Comparison uses muOS's own normalization on both sides: lowercase, then remove
` `, `-`, `_` and `+`. It then applies the existing look-alike folding. So `Apps`, `external-ports` and `Ports_Scripts`
all match. The list is global, because a refusal costs only an `--allow-executable` on a folder that is safe elsewhere,
while a per-profile list could miss a rename.

- **Where the normalized comparison applies.** It applies in three places, the same way in each:
  - the loader, on `folders` values;
  - `IsLauncherPath`, on `-o`, `profile.rom_root` and every `DestDir` result;
  - the download confiner's launcher check, which compares the link-resolved destination, so a symlink on an ext4
    card into `External-Ports` is caught.
- **Scanned roots (T-138b).** A path is a launcher path when it is, or lies inside, `<scanned root>/<name>` for any
  listed name. The check covers every scanned root of the profile, not only the matched ROM root. A new optional
  field, `roms.scanned_roots` (absolute paths, additive to `schema: 1`), lists them; it defaults to `[roms.root]`, and `roms.root` is **always** included, even when a
  profile or a user override sets the list without it (T-138c). An accepted `profile.rom_root` is scanned as well
  (T-138b).
  - `rocknix`: `/storage/roms`, `/storage/games-internal/roms`, `/storage/games-external/roms` (the bind or overlay
    sources, T-136 R10).
  - `muos`: `/mnt/usb/ROMS`, `/mnt/sdcard/ROMS`, `/mnt/mmc/ROMS` (the union, T-136 M9), plus `/mnt/union/ROMS` ⚠.
- **muOS residual (accepted, T-138b).** A muOS user can assign the "External - Ports" core to any folder by hand.
  exFAT makes every downloaded file executable. The deny list cannot cover either case: it only stops Mothdex from
  choosing such a folder itself. The normalization above is the rule T-136 M21 describes. That muOS strips nothing
  beyond lowercase and ` -_+` is not verified in its code. Embedded profiles are
validated in CI. User overrides go in `<config dir>/profiles/<id>.yaml`, which replaces the embedded profile with the
same id, or adds a new one.

## 3. Profiles

| id | Detection | ROM root | Layout | bin_dir | Launcher | Refresh |
|---|---|---|---|---|---|---|
| `batocera` | file `/usr/share/batocera/batocera.version` ✅ | `/userdata/roms` ✅ | per_system | `/userdata/system/bin` ⚠ (convention; `/userdata/system` is persistent ✅) | `sh` in `/userdata/roms/ports` ✅ | `http_get` reloadgames ✅ |
| `emuelec` | os_release `ID=emuelec` ✅ | `/storage/roms` ✅ | per_system | `/storage/.local/bin` ⚠ | `sh` in `/storage/roms/ports_scripts` ✅ | `http_get` reloadgames ✅ |
| `recalbox` | dir `/recalbox/share/roms` ⚠ (any: file `/recalbox/recalbox.version` ⚠) | `/recalbox/share/roms` ✅ | per_system | `/recalbox/share/system/bin` ⚠ | `none` (no ports system in 10.1.2) | `manual` (no reload API found ⚠) |
| `lakka` | os_release `NAME=Lakka` ✅ (any: `ID=lakka` ✅) | `/storage/roms` ✅ | per_platform_id (Lakka has no per-system convention) | `/storage/.local/bin` ⚠ | `none` (SSH use only) | `none` (RetroArch scanner) |
| `retrobat` | config `profile.retrobat_path` containing `RetroBat.exe` + `retrobat.ini` ✅; else `C:\RetroBat\RetroBat.exe` ⚠; registry not used ⚠ | `<retrobat>\roms` ✅ | per_system | `%LocalAppData%\Programs\mothdex` (per-user, TH-31; T-21b) | `bat` in `<retrobat>\roms\windows` ✅ (`ports` takes only `.libretro`) | `http_get` reloadgames ✅ |
| `emudeck` | dir `${HOME}/Emulation/roms` ✅ (any: glob `/run/media/*/Emulation/roms` ✅, card name varies) | the matched dir | per_system (ES-DE names ⚠ inferred) | `${HOME}/.local/bin` ⚠ | `none` (Steam/ES-DE shortcut: backlog) | `manual` (no ES-DE HTTP reload ⚠) |
| `retrodeck` | dir `${HOME}/retrodeck/roms` ✅ (custom path inside the Flatpak config ⚠: user sets `profile.rom_root`) | the matched dir | per_system (ES-DE names) | `${HOME}/.local/bin` ⚠ | `none` (backlog) | `manual` |
| `rocknix` | os_release `OS_NAME=ROCKNIX` ✅ (no `ID`/`NAME` keys, so no other probe matches) | `/storage/roms` ✅ (never `games-internal`/`games-external`) | per_system | `/storage/bin` ⚠ (on `PATH` ✅; update survival inferred) | `sh` in `/storage/roms/ports` ✅ (run as `bash <file>`) | `http_get` reloadgames ✅ |
| `muos` | os_release `ID=muos` ✅ (all) + any: dir `/mnt/sdcard/ROMS` ✅, dir `/mnt/mmc/ROMS` ✅ | the matched dir (SD2 when present, else SD1) | per_system (free-form names, `friendly` list ✅) | `/mnt/mmc/MUOS/application/Mothdex` ⚠ | `sh` in `${MATCH}/Ports` ⚠ (run directly: shebang and exec bit required) | `none` ⚠ (explorer re-reads folders) |
| `generic` | always (fallback, priority 0) | `<paths.data>/ROMs`; portable: `<exe dir>/ROMs` (config.md) | per_platform_id | OS default (installer's choice) | `none` | `none` |

✅ = Confirmed in T1e (source or docs, not hardware). ⚠ = Unverified or Inferred: it must be confirmed by the community
beta before the profile is called stable.

**Bazzite** is a host, not a ROM layout: `os_release ID=bazzite` is recorded as `host: bazzite` in `ProfileInfo`. The
layout comes from `emudeck` or `retrodeck`. If both match, that is ambiguous, so `generic` is selected with a hint to
set `profile.id`. EmuDeck and RetroDECK on other Linux hosts (SteamOS, Fedora) use the same profiles.

**muOS detection** has no version-file probe: a `file` probe in `all` would yield `${MATCH}` (its directory) before
the ROM-root `dir` probes, and the root would point at `/opt/muos/config/system`. A stray `/mnt/sdcard/ROMS` on the
root fs with no SD2 mounted would make it the root (T-136 B-M4), a beta item.

**Knulli** writes `/usr/share/batocera/batocera.version`, so it matches `batocera` today (T-136 R6). This is accepted
(same layout) but unverified on a device. JELOS has `OS_NAME=JELOS` and matches nothing (`generic`).

**Detection order** is by `priority`: `batocera` 100, `emuelec` 90, `lakka` 90, `rocknix` 90, `muos` 90, `recalbox` 80, `retrobat` 80,
`emudeck` 50, `retrodeck` 50, `generic` 0. A profile is selected only if its ROM root also exists and is writable (or
creatable, for `generic`).

## 4. Runtime behavior

```go
type ProfileInfo struct {
    ID, Name, Host string
    Source   string   // auto | config | flag
    RomRoot  string
    Verified bool     // false if any probe/path/hook used is unverified
    Warnings []string // why generic was chosen, unverified items, ambiguity
}

func Detect(env Env, profiles []Profile, cfg Config) ProfileInfo   // pure
func (p Profile) DestDir(platformID string) (string, error)         // ErrUnmappedPlatform when unmapped=error
func (p Profile) Refresh(ctx context.Context, h HTTPDoer) error     // never fatal for callers
```

- **Destination** (used by app-service `DownloadRequest.DestDir == ""`): `RomRoot/<folder>`. In `per_platform_id`
  layout the folder is the platform id, which must match `^[a-z0-9][a-z0-9_-]{0,31}$` and be in `/platforms`;
  confinement to `RomRoot` applies in every layout (downloader §6.2). If the platform is missing
  from `folders` and `unmapped: error`, the job fails in Preflight with code `unmapped_platform` (exit 2). The hint names
  `-o <dir>` or a `profile.folders.<id>` override. Interactive UIs offer a folder picker instead.
  Arcade ids (`mame`, `fbn`, `naomi`…) are deliberately **unmapped** on systems that split arcade by emulator, so the
  user chooses (T1e §4).
- **Refresh** runs **once per batch** after `Wait` returns with at least one `Done` job, never per file. `http_get`
  (T-16 CR-10) accepts only the URL `http://127.0.0.1:1234/reloadgames` or `http://[::1]:1234/reloadgames` (scheme
  `http`, fixed path `/reloadgames`, no query; host only the IP literals `127.0.0.1` or `[::1]`; the loader rejects anything else, including
  `localhost`), uses a client with `Proxy: nil`, no redirects, a 3 s timeout, and reads at most 64 KiB of body. The ES reply arrives before the
  reload finishes, and a failure becomes a warning. `manual` prints the localized hint `profile.refresh_manual`.
- **Installer contract (T-21):** artifact names, the `uname` mapping and checksum verification are fixed in
  [`release-artifacts.md`](release-artifacts.md). `install.sh` uses the same detection rules, read from `mothdex profile show --json`
  after a first run from a temp dir, or ported as a shell `case` with the same probes. It must check that `bin_dir`
  supports the exec bit (NTFS/exFAT do not, per T1e) and fall back to another directory with a warning. The launcher
  is opt-in (D22: `--launcher`, `-Launcher` on Windows; off by default while `mothdex tui` does not exist), and
  `--uninstall` still removes a launcher it created. The launcher file runs `<bin_dir>/mothdex-gui` (or `mothdex tui`
  until E-M3). The E-M3 launcher, GUI install and the D22 default flip are in [`ports.md`](ports.md).
- **World-writable directories (TH-31):** `bin_dir` and the launcher dir must not be world-writable and must be owned
  by the installing user or root; a symlinked `bin_dir` is refused. The only exception is a share partition without
  permission bits on an appliance: the installer runs as root, the profile is `batocera` or `recalbox`, the directory
  is inside `/userdata` or `/recalbox/share`, is not a symlink, is owned by root, and `stat -f` proves the filesystem
  is exFAT, FAT or NTFS (`exfat`, `vfat`, `msdos`, `ntfs`, `ntfs3`, `fuseblk`). The installer then warns that any
  process or SMB client that can write there can replace the binary. A failed detection keeps the refusal.
  - **T-138a: the FAT-family exception also covers `rocknix` (dir inside `/storage`) and `muos` (dir inside
    `/mnt/mmc` or `/mnt/sdcard`)**, with the same conditions (root, not a symlink, owned by root, `stat -f` type in
    the list). **T-138b:** for these two profiles the system itself must match (`OS_NAME=ROCKNIX`, `ID=muos`) and the
    type must be `exfat`, `vfat` or `msdos`. Excluding the NTFS family on these two newer profiles is a decision to stay
    strict. That family holds symbolic links, and the T-140 write procedure below makes a write there safe, but no
    device report needs NTFS here. On muOS's ext4 cards and on ROCKNIX's ext4 `/storage`, the normal rule applies, except for the named
    firmware directory below.
  - **Named firmware directory (T-138a, T-138b).** A world-writable launcher dir is accepted only when **all** of
    these hold:
    1. the profile is `rocknix` **and** `/etc/os-release` has `OS_NAME=ROCKNIX` (`--profile rocknix` alone is not
       enough, because EmuELEC also has `/storage/roms/ports`);
    2. the installer runs as root;
    3. the dir is exactly `/storage/roms/ports` after `realpath`, and no component of it is a symlink;
    4. it is owned by root, with mode `0777` or `1777` (the tmpfiles `d … 0777` that ROCKNIX re-applies at boot; the
       installer never chmods it);
    5. the `dir_safe` ancestor rule still holds: no ancestor of it is writable by others unless sticky. This is also
       checked, always, on the fixed sources `/storage/games-internal/roms` and `/storage/games-external/roms` and
       their ancestors, when they exist. Otherwise the dir is refused. If B15 shows that these ancestors are `0777` on
       real devices, ROCKNIX gets no launcher until a new decision.
    6. **mountinfo only fails closed (T-138c).** The installer never derives a source path from
       `/proc/self/mountinfo`: for a bind mount, field 4 is a path inside the source filesystem, and an overlay's
       `lowerdir`/`upperdir` sit in the super options with comma and octal escapes. It reads the `/storage/roms` entry
       only to refuse the launcher in any of these cases:
       - the entry is missing or cannot be parsed;
       - it contains an octal escape (`\0NN`), which the installer does not unescape;
       - it names a source other than the two fixed ones.
    7. `/storage/roms/ports` is not itself a mount point: its device (`stat -c %d`) equals that of `/storage/roms`,
       or of the known source it resolves to, and mountinfo has no entry for it (T-138c). *Implementation (R-182,
       accepted):* `install.sh` compares only with `/storage/roms`, which is stricter. For a bind it is the source's
       device, and an overlay reports its own device for directories.

    **Write procedure** (no step touches the target by path after the rename):
    - **Unpredictable temp name (T-138c):** `.Mothdex.sh.` plus at least 10 characters `[a-z0-9]` read from
      `/dev/urandom`, or `mktemp -u` with at least 10 `X`. Never a PID, a timestamp or a counter. When neither source
      works, the launcher is skipped.
    - Write it with `set -C` set (`printf > "$tmp"`). `set -C` refuses **only an existing regular file**: dash, bash
      and busybox ash follow an existing symlink and open a FIFO without `O_EXCL`. So the protection against a planted
      symlink, FIFO or device is the unpredictable name. On a write error, the launcher is skipped.
    - No `chmod`: `runemu.sh` runs `bash <file>` and sets `+x` itself (T-136 R19).
    - Rename with no-target-directory semantics: `mv -T -f "$tmp" "$dir/Mothdex.sh"`. The installer checks once, in its
      own private temp dir, that `mv -T` works. When it does not, the launcher is skipped with a warning.
      *Implementation (R-182, accepted):* when a link to a folder is raced onto `Mothdex.sh`, busybox `mv -T` fails,
      so no launcher is written and nothing is moved; GNU `mv -T` replaces the link. A temp name that already exists,
      of any type, also skips the launcher before the write.
    - After the rename, Mothdex never reads, chmods or checks the file. On any failure it removes the temp name with
      `rm -f` (unlink never follows a symlink).

    The exception never covers `bin_dir`: `/storage/bin` is created `0755 root` and must pass the normal rule. Every
    other world-writable dir is still refused.
  - **Marker check (T-138b).** Before reading a launcher's marker (`has_marker`, rewrite and uninstall), the installer
    requires a regular file (`[ -f ] && [ ! -L ]`), so a FIFO, a directory or a symlink is never opened. A file
    that fails the check is left alone. Removal is `rm -f` by name. Residual (accepted, T-138c): a FIFO swapped in
    between the regular-file check and the marker read can hang the installer. Only someone who can already replace
    the launcher can do this, so it is a denial of service and nothing more.
  - **muOS cards (R-182, accepted).** Install and `--uninstall` look for a marked launcher in the `Ports` folder of
    **both** cards (`/mnt/sdcard/ROMS/Ports`, `/mnt/mmc/ROMS/Ports`), so a card added or removed after the install
    does not leave a stale launcher. These are constant paths, and only removal happens there, under the marker check
    above.
  - **Install state (R-182, accepted).** A launcher written in the same run is recorded in the install state without
    reading it again, on every profile, so no step reads the file by path after the rename.
  - **Warning (T-138b).** Like the FAT exception, the named exception prints: "Any process, or a network share client,
    that can write /storage/roms/ports can replace Mothdex.sh, which EmulationStation runs as root."
  - **Residual risk (accepted, T-138a, T-138b):** a local process or a writable network share can replace
    `Mothdex.sh` between installs. This gives no new privilege, since the same writer can already add its own `.sh`
    to that folder. But it can hijack a trusted entry that the user starts on purpose. Whether ROCKNIX's Samba share
    exposes `roms` writable by default is not verified (beta item B26). The binaries stay safe because `bin_dir` is not
    world-writable. On the FAT-family cards of `rocknix` and `muos`, the FAT warning applies. A muOS launcher **must**
    be executable. It is staged without `chmod`, like every file in these folders (T-140b). It is kept only when the
    staged file passes `[ -x ]` (the mount gives new files the exec bit) and the card is not mounted `noexec`
    (T-138b). Otherwise the staged file is removed, and the launcher is skipped with a warning. After
    writing a muOS launcher, a marked regular launcher on the other card is removed (T-138b).

**Writes under an exception (T-140).** When `bin_dir` or the launcher dir is trusted only by an exception above,
`install.sh` writes into it only this way: a random temporary name (the rules of the write procedure above), one write
under `set -C` (a new folder is made with `mkdir`), **no `chmod`** (T-140b: on these filesystems the mount gives the
mode), `mv -T -f` proven first in a private folder, and no write or check by path after the rename. The binaries, the
licence notices, the install state and the launcher all follow it. Nothing is executed to learn whether `bin_dir` can run programs:
- a `noexec` mount is read from `/proc/self/mountinfo`;
- then a **mode-only probe** runs: an empty `.mothdex-exec-test` is written by this procedure, checked with `-x` and
  removed, with nothing chmodded or run.

When the share gives no exec bit, the default `bin_dir` falls back to `$HOME/.local/bin` with a warning, and an
explicit `--bin-dir` is refused with the reason. A folder already holding a final name in `bin_dir` (`mothdex`,
`mothdex-gui`) is refused before anything is written. A staged binary or muOS launcher must come out executable, and
the GUI is probed as usual.

**One exception to "nothing by path after the rename":** after installing, `install.sh` checks the result by running
`"$BIN_DIR/mothdex" --version` by path. This predates T-140. A writer of the folder could swap the binary between the
rename and that run. This is within the accepted residual of the exception: whoever can write the folder can replace
what is in it, and the binary runs at its next use anyway. Without a working `mv -T` or a random source, the folder
is refused with that reason (the launcher is skipped). A folder is never created through a symbolic link held by a
world-writable folder of a FAT or NTFS filesystem. Folders that pass the normal rule are written as before. The
warning of the exception still applies: whoever can write the folder can replace what is in it.

## 5. Folder map (Mothdex id → frontend folder)

The maps live in `profiles/*.yaml` (data). Source: [T15b research](../../research/T15b-platform-folders.md) (Sonda,
2026-11-20), which reads each frontend's own system definition for all 67 Mothdex ids. Applied in T-15c with
Regente decisions D18 (`pc` → `windows`, `tg16`/`tgcd` names, arcade unmapped) and D19 (`pc` unmapped in v0.1):

| Profile | Mapped ids | `folders_verified` | Basis |
|---|---|---|---|
| `batocera` | 48 | true | `es_systems.yml` keys (Confirmed) |
| `emuelec` | 41 | true | basename of `path` in `es_systems.json`, not the system `name` (e.g. `dos` → `pc`, `ngcd` → `neocd`) |
| `retrobat` | 47 | true | `path` in `es_systems.cfg` |
| `retrodeck` | 48 | false | ES-DE names; RetroDECK's own layout not checked in its repository |
| `emudeck` | 48 | false | ES-DE names; EmuDeck's layout is Inferred |
| `recalbox` | 40 | false | `system.ini` names: 51 of 146 read, the rest Inferred from directory names |
| `rocknix` | 45 | true | basename of `SYSTEM_PATH` in `config/emulators/*.conf` ([T-136](../../research/T-136-rocknix-muos.md) §2.3); some systems are SoC-gated, the folder name stays right |
| `muos` | 38 | true | each name is in its system's `friendly` list of `core.json`, so muOS's matcher assigns it (T-136 §3.3). muOS creates no folders itself |
| `lakka`, `generic` | — | — | `per_platform_id` layout (folder = Mothdex id) |

Rules for the map (D18):

- **Same name everywhere** where the frontend has it; region variants (`genesis`, `megadrivejp`, `tg16`, `tg-cd`, …)
  are not used. `md` → `megadrive` (OQ-PRO-2), `tg16`/`tgcd` → `pcengine`/`pcenginecd` (D18; the only names present in all
  five frontends; EmuELEC and ES-DE users who keep `tg16` override per folder).
- `3ds` and `n3ds` share one folder (`3ds`, or `n3ds` on ES-DE): no frontend separates them.
- **No system in that frontend → unmapped** (for example `ps2` on EmuELEC, `wiiu` on Recalbox, `dsi` everywhere, since
  DSi titles usually share `nds` and that is not confirmed).
- **Arcade ids stay unmapped on purpose** (D18; `mame`, `hbmame`, `fbn`, `naomi`, `naomi2`, `chih`, `tri`, `lind`, `s246`,
  `ring`, `ring2`, `m2`, `sgv`, `s573`, `fbeat`, `eamu`). These frontends split arcade games by **emulator and romset
  version** (`mame`, `fbneo`, `neogeo`, `cps1`–`3`, `atomiswave`, `namco2x6`, …), and a set only runs in the folder
  whose emulator matches its romset. The platform id alone cannot pick that folder, so a wrong guess would put games
  where they never start. The user chooses with `-o <dir>` or `profile.folders.<id>`, and `unmapped: error`
  explains this.
- **`pc` is unmapped in v0.1** (Regente decision D19, OQ-PRO-4). D18 says `pc` → `windows` where it exists (Batocera,
  RetroBat, ES-DE), but `windows` is a launcher folder (T-16 CR-3: RetroBat runs `.exe`/`.bat`/`.lnk` from
  `roms\windows`), so the loader rejects that value and downloads into it need `--allow-executable` (downloader §6.2).
  EmuELEC and Recalbox have no Windows system (D18: none).

**Regente naming decision (T-138a, D18 style):** `scd` → `segacd` on `rocknix` and `muos` (both also accept
`megacd`). `ngcd` → `neocd` on `rocknix` (its only name) and `neogeocd` on `muos` (the majority name). `dsi` stays
unmapped (ROCKNIX's `ndsiware` is not adopted), and so does `pc` (D19; ROCKNIX `windows` runs `.sh`).

## 6. Config additions (config.md §2)

```yaml
profile:
  id: auto            # auto | batocera | emuelec | recalbox | lakka | rocknix | muos | retrobat | emudeck | retrodeck | generic
  rom_root: ""        # overrides the profile's root
  retrobat_path: ""   # Windows: RetroBat install dir
  folders: {}         # Mothdex id -> folder, merged over the profile map
  refresh: true       # false disables the post-batch hook
```

Env: `MOTHDEX_PROFILE_ID`, `MOTHDEX_PROFILE_ROM_ROOT`, … (config.md §4 rule). Flag: `--profile`.

## Resolved questions (Regente, T-2 phase 2)

- OQ-PRO-1: moved to Risks & Backlog (device verification by the community beta, D4).
- OQ-PRO-2: accepted. ES-DE maps `md` to `megadrive`; users can override per folder.
- OQ-PRO-3: ROCKNIX and muOS researched in [T-136](../../research/T-136-rocknix-muos.md) and specified in T-138a
  (Guindaste implements after Sentinela's review). PortMaster integration stays post-1.0.
- OQ-PRO-4 (D19): `pc` stays unmapped in v0.1. D18's `pc` → `windows` conflicts with the launcher-folder rule (CR-3); users who want it pass `-o` and `--allow-executable`.
