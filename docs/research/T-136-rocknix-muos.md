# T-136: ROCKNIX and muOS install profiles (Mothdex issue #115)

Author: research subagent for Regente · Checked: 2026-12-01 · Risk of this task: Low (research only) · Feeds: a future
`profiles/rocknix.yaml` and `profiles/muos.yaml`, and the `profiles.md` §3 and `ports.md` §1 scope rows.
I did not run anything on a device or a downloaded image. Every "verified from source" claim is from a pinned commit of
the official repository, not from hardware.

Confidence labels:
- **verified from source**: read in the official source at the pinned commit;
- **documented**: stated in official documentation;
- **inferred**: my conclusion from the sources, not stated by them.

## 0. Versions and pinned sources

| Project | What | Ref |
|---|---|---|
| ROCKNIX | `ROCKNIX/distribution`, latest release tag **`20261101`** (published 2026-11-01) | commit `cefc14339a4ae18c02bb69888f27835e50664b60` |
| ROCKNIX | `ROCKNIX/emulationstation-next`, the ES fork pinned by `projects/ROCKNIX/packages/ui/emulationstation/package.mk` (`PKG_VERSION`) | commit `f6c542872e3850c5f432929ead219547a897cd4a` |
| ROCKNIX | `ROCKNIX/rocknix.org` (official docs) | commit `9a4469dd4805c6ae308db960f3c07be5b4909a03` |
| muOS (MustardOS) | `MustardOS/internal` (the `/opt/muos` tree: scripts, config, share), tag **`2606.0_Andromeda`** (2026-10-24) | commit `db2a3bd08b718320e9f237ba3d8262373473f042` |
| muOS | `MustardOS/frontend` (the `mux*` C frontend), tag `2606.0_Andromeda` | commit `876f00d5499a2f6a5e76e52c2b711b478980feb2` |
| muOS | https://muos.dev/ lists **2606.0 Andromeda** as "Current" (documented). `MustardOS/release` has a tag `2612_SUPERNOVA` (2026-11-29), but it is not marked "latest" on GitHub, and `internal`/`frontend` have no 2612 tag. I treated it as not yet stable. | - |
| Others (for disambiguation) | JELOS `JustEnoughLinuxOS/distribution` (archived) | `7b2e116ce6996d56e642a0e2a07288c926db926b` |
| | Knulli `knulli-cfw/distribution` | `ab3a6809286b3cff1648fb8c96a0200bc869beb6` |
| | PortMaster `PortsMaster/PortMaster-GUI` | `579c231e8fbbefcd77d7ab723a648b3681ae1864` |

URL shorthands used below:
- `RX` = `https://github.com/ROCKNIX/distribution/blob/cefc14339a4ae18c02bb69888f27835e50664b60`
- `RES` = `https://github.com/ROCKNIX/emulationstation-next/blob/f6c542872e3850c5f432929ead219547a897cd4a`
- `RDOC` = `https://github.com/ROCKNIX/rocknix.org/blob/9a4469dd4805c6ae308db960f3c07be5b4909a03`
- `MI` = `https://github.com/MustardOS/internal/blob/db2a3bd08b718320e9f237ba3d8262373473f042`
- `MF` = `https://github.com/MustardOS/frontend/blob/876f00d5499a2f6a5e76e52c2b711b478980feb2`
- `PM` = `https://github.com/PortsMaster/PortMaster-GUI/blob/579c231e8fbbefcd77d7ab723a648b3681ae1864`

## 1. Short answer

- **ROCKNIX** is detected by `/etc/os-release` `OS_NAME="ROCKNIX"`. Its os-release has **no `ID` and no `NAME` key**, so
  the EmuELEC (`ID=emuelec`) and Lakka (`NAME=Lakka`) probes never match it. JELOS writes the same file with
  `OS_NAME="JELOS"`.
- **ROCKNIX ROM root:** always `/storage/roms`. It is a bind mount (or an overlay) of `/storage/games-internal/roms`
  and/or `/storage/games-external/roms`. Write to `/storage/roms`, never to the `games-*` paths.
- **ROCKNIX folders:** `basename(SYSTEM_PATH)` from `config/emulators/<system>.conf`. 45 Mothdex ids map. Some systems
  exist only on some SoCs.
- **ROCKNIX Ports:** `.sh` in `/storage/roms/ports`. ES runs it as root with `bash "<file>"` after `chmod +x`, so the
  exec bit is not needed.
- **ROCKNIX refresh:** `GET http://127.0.0.1:1234/reloadgames` exists in the pinned ES fork and binds to localhost by
  default, the same as on Batocera and EmuELEC.
- **ROCKNIX bin_dir:** `/storage/bin`. It is on `PATH` in ROCKNIX's own profile, on the ext4 `/storage` partition.
  The root fs is squashfs (read-only).
- **muOS** is detected by `/etc/os-release` `ID=muos` (`NAME=MustardOS`), written at every boot by
  `/opt/muos/script/system/os_release.sh`. `/opt/muos` is the directory PortMaster itself uses to detect muOS.
- **muOS ROM roots:** `/mnt/mmc/ROMS` (SD1) and `/mnt/sdcard/ROMS` (SD2). Both are created on mount. The frontend shows
  a union of USB, SD2 and SD1, with USB first. Prefer SD2 when it is mounted, as PortMaster does.
- **muOS folders are free-form.** A folder is matched case-insensitively, ignoring ` -_+`, against the `friendly`
  names in `/opt/muos/share/info/manifest/core.json`. 38 Mothdex ids map to names that list accepts.
- **muOS Ports:** `<ROMS>/Ports/*.sh`, run **directly** (`"$FILE"`), so the script needs a shebang and the exec bit.
  Native apps are separate: `MUOS/application/<Name>/mux_launch.sh`.
- **muOS refresh:** there is no API. The explorer re-reads directories each time it builds a list, so `refresh: none`.
- **Both SD layouts are exFAT by default** (muOS SD1 and SD2; ROCKNIX "simple storage" on exFAT or FAT32 cards):
  no POSIX permissions, case-insensitive names. On ROCKNIX's internal ext4, system folders are created **0777**. This
  collides with the installer rule TH-31 (see §4).

---

## 2. ROCKNIX

### 2.1 Detection

| # | Fact | Confidence | Source |
|---|---|---|---|
| R1 | `/etc/os-release` is written from scratch (`cat <<EOF >`) with only these keys: `OS_NAME`, `OS_VERSION`, `OS_BUILD`, `GIT_ORGANIZATION`, `GIT_REPO`, `HOME_URL`, `BUILD_ID`, `BUILD_BRANCH`, `BUILD_DATE`, `HW_DEVICE`, `HW_ARCH`, plus optional `HW_CPU`, `DISTRO_DEVICE`, `BUILDER_NAME`, `BUILDER_VERSION`. **No `ID`, `NAME`, `PRETTY_NAME` or `VERSION_ID`.** | verified from source | `RX/scripts/image#L152-L175` |
| R2 | `OS_NAME="${DISTRONAME}"` and `DISTRONAME="ROCKNIX"`, so the file has `OS_NAME="ROCKNIX"`. Also `GIT_ORGANIZATION="ROCKNIX"`, `GIT_REPO="distribution"`, `HOME_URL="https://rocknix.org"`. | verified from source | `RX/distributions/ROCKNIX/options#L5-L23` |
| R3 | No other build step appends `ID`/`NAME` (grep for writers of `os-release` finds only `scripts/image`) | verified from source (grep of the tree) | same commit |
| R4 | `/etc/release` holds `${TARGET_VERSION}` | verified from source | `RX/scripts/image#L150` |
| R5 | JELOS (the predecessor; archived) uses the same generator with `DISTRONAME="JELOS"`, so it has `OS_NAME="JELOS"` | verified from source | `https://github.com/JustEnoughLinuxOS/distribution/blob/7b2e116ce6996d56e642a0e2a07288c926db926b/scripts/image#L118-L121`, `.../distributions/JELOS/options#L17` |
| R6 | Knulli writes `/usr/share/batocera/batocera.version` (Batocera build recipe), so **the existing `batocera` profile probe also matches Knulli**. It does not collide with ROCKNIX. | verified from source | `https://github.com/knulli-cfw/distribution/blob/ab3a6809286b3cff1648fb8c96a0200bc869beb6/package/batocera/core/batocera-system/batocera-system.mk#L94-L98` |
| R7 | ArkOS: PortMaster detects it by the directory `/opt/system/Tools` (ROMs at `/roms` or `/roms2`). It has no `OS_NAME` key. | verified from source (PortMaster's code, not ArkOS's) | `PM/PortMaster/pylibs/harbourmaster/config.py#L112-L120` |
| R8 | Architectures: aarch64 SoC families (H700, RK3326, RK3399, RK3566, RK3576, RK3588, S922X, SDM845, SM4450, SM6115, SM8250, SM8550, SM8650, SM8750) and x86_64 (AMD64). `HW_ARCH` in os-release gives the arch. | verified from source (device dirs and options) | `RX/projects/ROCKNIX/devices/` |

**Probe:** `os_release: {OS_NAME: ROCKNIX}`. The Mothdex parser accepts any key and strips quotes
(`internal/library/probe.go` `readOSRelease`), so this works without a code change. Nothing else in the current
profile set matches ROCKNIX: no `batocera.version`, no `ID`, and no `/userdata` or `/recalbox`.

### 2.2 ROM root

| # | Fact | Confidence | Source |
|---|---|---|---|
| R9 | `/storage/roms` is the single ROM path ES uses. Every `SYSTEM_PATH` is `/storage/roms/<folder>`, except a few that live under `/storage/.config` or `.local` (§2.3). | verified from source | `RX/config/emulators/*.conf` |
| R10 | `rocknix-automount` mounts a games card at `/storage/games-external`, ensures `/storage/games-{internal,external}/roms`, then makes `/storage/roms` either a **bind mount** of `/storage/games-<x>/roms` (merged storage off, or `.ms_unsupported`) or an **overlay** with `lowerdir=games-<lower>/roms,upperdir=games-<upper>/roms`. With no card, it bind-mounts `games-internal`. | verified from source | `RX/projects/ROCKNIX/packages/rocknix/sources/scripts/automount#L12-L70`, `#L120-L180` |
| R11 | Overlay (merged) is offered only for ext4/btrfs cards. FAT/exFAT/NTFS cards set `.ms_unsupported`, so the bind mount is used ("simple storage"). NTFS is mounted with `ntfs3`. | verified from source / documented | automount `#L120-L148`; `RDOC/docs/play/add-games.md` ("Storage Modes": merged disabled by default; ExFAT/FAT32 → `/storage/games-external/roms` shown at `/storage/roms`) |
| R12 | Write to `/storage/roms`, not to `games-external`: with an overlay, writes land in the upper dir chosen by `system.merged.device`, and a direct write to the lower dir can hide or duplicate files. Docs: "anything written to `/storage/roms`" goes to the preferred device. | documented (behaviour) / inferred (advice) | `RDOC/docs/play/add-games.md` |
| R13 | Per-system folders are created by `systemd-tmpfiles --create /usr/config/system-dirs.conf`, generated with lines `d <SYSTEM_PATH> 0777 root root - -`. **On ext4 the system folders, including `/storage/roms/ports`, are mode 0777.** | verified from source | `RX/distributions/ROCKNIX/config/functions#L111-L119`, `#L154`; `RX/projects/ROCKNIX/packages/virtual/emulators/package.mk#L1711`; automount `create_game_dirs` |

**Recommendation:** `roms.root: /storage/roms` (fixed, `root_verified: true`). No `${MATCH}` is needed.

### 2.3 Folder names

A folder is the basename of `SYSTEM_PATH` in `config/emulators/<system>.conf`. **It is not always the system name:**
`colecovision` → `coleco`, `macintosh` → `mac`, `pc-9800` → `pc98`, `fbn` → `fbneo`, `pc-8800` → `pc88`,
`supergrafx` → `sgfx`, `odyssey2` → `odyssey`, `ggh` → `gamegearh`. A system is put into `es_systems.cfg` only when
`projects/ROCKNIX/packages/virtual/emulators/package.mk` calls `add_es_system` for the device being built. Some
systems are SoC-gated (verified from source, `package.mk` `case ${DEVICE}` blocks):

- `3ds`: RK3576, RK3566, SM8250, SM8550, SM8650, SM8750, S922X, RK3588, SM4450, SM6115, AMD64 and SDM845 (not H700,
  RK3326 or RK3399).
- `gamecube` and `wii`: all except H700 and RK3326.
- `wiiu` and `xbox`: SM4450, SM8250, SM8550, SM8650, SM8750, AMD64 and SDM845.
- `ps2`: all except H700 and RK3326.
- `ps3`: SM8250, SM8550, SM8650, SM8750 and SDM845.
- `psvita`: RK3566, RK3576, RK3588, SM4450, SM6115, SM8250, SM8550, SM8650, SM8750, S922X, AMD64 and SDM845.

On other devices the folder name is still correct. ES just does not list that system there.

ROCKNIX systems that accept **`.sh`** and run it: `ports` (`.sh .appimage`), `windows` (`.sh`), `heroic` (`.sh`),
`moonlight` (`.m3u .sh`), `mplayer` (media plus `.sh`). Outside `/storage/roms`, `tools` (`/storage/.config/modules`),
`scummvm`, `idtech` and `music` also accept `.sh`. `runemu.sh` executes any `.sh` ROM directly
(`RX/projects/ROCKNIX/packages/rocknix/sources/scripts/runemu.sh#L615-L619`). Verified from source.

### 2.4 Persistent writable directory

| # | Fact | Confidence | Source |
|---|---|---|---|
| R14 | Root fs is the LibreELEC-style squashfs SYSTEM image (read-only). `/storage` is the ext4 data partition (`mkpart storage ext4`, `mke2fs -t ext4`). | verified from source | `RX/scripts/image#L233-L240` (mksquashfs); `RX/scripts/mkimage#L77`, `#L100` |
| R15 | ROCKNIX's login profile sets `PATH="/usr/bin:/usr/local/bin:/storage/bin:${PATH}"`, so **`/storage/bin` is on PATH**. No package creates it, so the installer must `mkdir` it. | verified from source | `RX/projects/ROCKNIX/packages/rocknix/profile.d/001-functions#L8` |
| R16 | ES runs as root with `HOME=/storage` | verified from source | `RX/projects/ROCKNIX/packages/ui/emulationstation/system.d/emustation.service` |
| R17 | Updates replace only SYSTEM/KERNEL and keep `/storage` (LibreELEC model) | inferred (not read in the update script) | - |

**Recommendation:** `bin_dir: /storage/bin` (`verified: false`: the PATH entry is in source, survival across updates
is inferred). It is better than `/storage/.local/bin`, which is not on PATH.

### 2.5 Ports / launcher

| # | Fact | Confidence | Source |
|---|---|---|---|
| R18 | `ports` system: `SYSTEM_PATH="/storage/roms/ports"`, `SYSTEM_EXTENSION=".sh .appimage"`. It is added on every device (unconditional `add_es_system ports`). | verified from source | `RX/config/emulators/ports.conf`; `RX/projects/ROCKNIX/packages/virtual/emulators/package.mk#L1660-L1666` |
| R19 | Launch: for `ports`, `runemu.sh` runs `chmod +x "${ROMNAME}"` and then `${EMUPERF} /usr/bin/bash "${ROMNAME}"`, with output appended to the run log. The script **does not need the exec bit or a shebang** (bash is invoked explicitly). It also writes `ACTIVE_GAME` into `/storage/.config/PortMaster/mapper.txt`. | verified from source | `runemu.sh#L39`, `#L343-L351` |
| R20 | Display stack: on sway devices the profile exports `WAYLAND_DISPLAY=wayland-1` and `SDL_VIDEODRIVER=wayland`. The Port inherits this environment from ES. | verified from source (profile) / inferred (inherited by the Port) | `RX/projects/ROCKNIX/packages/wayland/compositor/sway/profile.d/050-sway.conf#L4-L9` |
| R21 | `SDL_GAMECONTROLLERCONFIG_FILE=/storage/.config/SDL-GameControllerDB/gamecontrollerdb.txt` is exported globally | verified from source | `001-functions#L9` |
| R22 | PortMaster data lives in `/storage/roms/ports/PortMaster` (unzipped on first start) and its config in `/storage/.config/PortMaster` | verified from source | `RX/projects/ROCKNIX/packages/apps/portmaster/scripts/start_portmaster.sh#L10-L37` |
| R23 | Docs: Ports game path `roms/ports`, extension `.sh`; "PortMaster is only known to work on ARM devices" | documented | `RDOC/docs/systems/ports.md` |

**Recommendation:** `launcher: { kind: sh, dir: /storage/roms/ports, verified: true }`. The template `#!/bin/sh` plus
`exec "<bin_dir>/mothdex-gui"` works because bash runs it. Controls: SDL GameController with the global DB. No
`gptokeyb` is needed for an SDL GameController app.

### 2.6 Refresh

| # | Fact | Confidence | Source |
|---|---|---|---|
| R24 | ROCKNIX ES = `ROCKNIX/emulationstation-next` at `f6c54287…` (CMake `-DROCKNIX=1`) | verified from source | `RX/projects/ROCKNIX/packages/ui/emulationstation/package.mk#L4-L16` |
| R25 | `HttpServerThread` is compiled unconditionally and started in `main` | verified from source | `RES/es-app/CMakeLists.txt` (HttpServerThread.cpp in the source list); `RES/es-app/src/main.cpp#L639` |
| R26 | `GET /reloadgames` → `GuiMenu::updateGameLists` posted to the UI thread. Port 1234, bound to `127.0.0.1` unless `PublicWebAccess` (default `false`). Non-local callers are refused by `isAllowed`. | verified from source | `RES/es-app/src/services/HttpServerThread.cpp#L127-L130`, `#L533-L543`, `#L821-L828`; `RES/es-core/src/Settings.cpp#L187` |
| R27 | Docs only mention the manual route: START → Game Settings → "Update Gamelists" | documented | `RDOC/docs/play/add-games.md` |

**Recommendation:** `refresh: { kind: http_get, url: "http://127.0.0.1:1234/reloadgames", timeout: 3s, verified: true }`.
This is the same code path as Batocera and EmuELEC. A live call on a device is still a beta item.

### 2.7 Filesystem notes (ROCKNIX)

- Internal ext4 `/storage`: POSIX perms, case-sensitive; system dirs are 0777 (R13). Verified from source.
- exFAT or FAT32 games card ("simple storage"): `/storage/roms` *is* the card. It has no POSIX permission bits and is
  case-insensitive (case-preserving). The automount calls busybox `mount` **without** `uid`, `umask` or `fmask`, so
  modes come from the mounting process's umask, which is probably 0755 for dirs and 0755 or 0644 for files. `chmod`
  is not persistent. Inferred from kernel defaults, not checked on a device.
- ext4/btrfs card with merged storage: an overlayfs with POSIX perms.
- NTFS card: `ntfs3`, default permissions (inferred).
- The installer cannot know which mode is active without reading `/proc/mounts` for `/storage/roms`. `stat -f -c %T
  /storage/roms` gives `exfat`, `msdos`/`vfat`, `overlayfs` or `ext2/ext3`.

---

## 3. muOS (MustardOS)

### 3.1 Detection

| # | Fact | Confidence | Source |
|---|---|---|---|
| M1 | `/opt/muos/script/system/os_release.sh` **overwrites** `/etc/os-release` with `NAME=MustardOS`, `ID=muos`, `VERSION_ID=<e.g. 2606.0>`, `VERSION="2606.0 (ANDROMEDA)"`, `PRETTY_NAME=…`, `HOME_URL="https://muos.dev/"`, `BUILD_ID=<…>`. Values are unquoted except `VERSION` and `PRETTY_NAME`. | verified from source | `MI/script/system/os_release.sh` |
| M2 | It runs at every boot from `S01init.sh` (in the background, `&`) | verified from source | `MI/script/init/async/S01init.sh#L59-L60` |
| M3 | Version file: `/opt/muos/config/system/version`, containing `2606.0_ANDROMEDA` | verified from source | `MI/config/system/version` (the repo is installed as `/opt/muos`; the paths in every script say so) |
| M4 | PortMaster identifies muOS by `/opt/muos` being a directory | verified from source | `PM/PortMaster/pylibs/harbourmaster/config.py#L100-L110` |
| M5 | Devices in 2606.0: Anbernic H700 family (`rg28xx-h`, `rg34xx-*`, `rg35xx-*`, `rg40xx-*`, `rgcubexx-h`), `rg-vita-pro`, TrimUI (`tui-brick`, `tui-brick-pro`, `tui-spoon`), `rk-g350-v`, `rk-pixel-2`, `gcs-h36s`, `mgx-zero28`, plus `qemu-x86_64`. Shipped helper binaries are aarch64. | verified from source (device dirs, `bin/aarch64`) / inferred (all retail devices are aarch64) | `MI/device/` |

**Probe:** `os_release: {ID: muos}` in `all`. It does not yield `${MATCH}`, so the ROM-root `dir` probes in `any`
provide it. Distinction: Knulli and Batocera have `batocera.version`. ROCKNIX and JELOS have `OS_NAME` and no `ID`.
ArkOS is Ubuntu-based with `/opt/system/Tools` (R7). None writes `ID=muos`.

*Schema limit:* adding `file: /opt/muos/config/system/version` to `all` would make `${MATCH}` that file's directory
(the first `all` probe that yields a path wins; `detect.go` `probe()`). Keep `all` to `os_release` only, or make
`file`/`dir` probes able to opt out of yielding `${MATCH}` (Alicerce decision).

### 3.2 ROM roots

| # | Fact | Confidence | Source |
|---|---|---|---|
| M6 | Mount points: SD1 (`rom`) `/mnt/mmc`, SD2 (`sdcard`) `/mnt/sdcard`, USB `/mnt/usb`; root `/`. | verified from source | `MI/device/common/config/storage/{rom,sdcard,usb,root}/mount` |
| M7 | When a card is mounted, `storage.sh` runs `mkdir -p "$MOUNT_POINT/ROMS" "$MOUNT_POINT/ARCHIVE" "$MOUNT_POINT/ports"`, so `/mnt/mmc/ROMS` exists and, when SD2 is mounted, so does `/mnt/sdcard/ROMS`. Supported filesystems: `exfat` (`rw,noatime,nofail`), `vfat` (`rw,utf8,noatime,nofail`), `ext4`; anything else is not mounted. | verified from source | `MI/script/device/storage.sh#L44-L60`, `#L83` |
| M8 | The boot mounts SD1 and SD2. The USB automount is commented out at boot. | verified from source | `MI/script/init/async/S06mount.sh#L30-L45` |
| M9 | The frontend builds a **union** view of `ROMS` over `usb`, `sdcard` and `mmc`, in that priority order (`union_mounts[0..2]`). Paths under `/mnt/union/...` resolve to the first mount that has the file. | verified from source | `MF/common/storage/union.c#L204-L206`, `#L738-L780` |
| M10 | PortMaster on muOS uses SD2 (`/mnt/sdcard/ports`, `/mnt/sdcard/ROMS/Ports`) when `/mnt/sdcard` appears in `df`, unless `MUOS/PortMaster/config/muos_mmc_master_race.txt` exists. Otherwise it uses `/mnt/mmc/...`. | verified from source / documented ("PortMaster will detect whether or not you have an SD card in slot 2 and use that if it is available") | `PM/.../config.py#L100-L110`; https://muos.dev/installation/portmaster |
| M11 | Default filesystem type for SD1 and SD2 is `exfat` | verified from source (device config default) | `MI/device/common/config/storage/{rom,sdcard}/type` |

**Recommendation:** use `any: [dir /mnt/sdcard/ROMS, dir /mnt/mmc/ROMS]` (first match wins) and `root: ${MATCH}`, so
SD2 is used when it is mounted. This matches PortMaster and the union priority, and the frontend shows both cards in
one list either way. This is an inferred choice; USB is skipped on purpose (M8). One caveat: if `/mnt/sdcard/ROMS`
exists on the root fs while no card is mounted (for example a leftover from a manual `mkdir`), Mothdex would write to
the root partition. The installer or the CLI could check that `/mnt/sdcard` is a mount point. That is a device item.

### 3.3 Folder names (free-form, matched by name)

| # | Fact | Confidence | Source |
|---|---|---|---|
| M12 | No default system folders: only `ROMS` itself is created (M7) | verified from source (no other `mkdir` under `ROMS` in `internal`) / inferred (the image may ship more on first install) | `MI/script/device/storage.sh#L83` |
| M13 | `assign.sh` builds `MUOS/info/manifest/assign.json` from every `friendly` entry in `core.json` (`/opt/muos/share/info/manifest/core.json`, or a user copy under `/run/muos/storage/info/manifest`) | verified from source | `MI/script/system/assign.sh`; `MI/share/info/manifest/core.json` |
| M14 | Lookup: lowercase the folder's own name and remove ` `, `-`, `_` and `+` (`str_remchars(assign_check, " -_+")`), then look it up in `assign.json`. On a hit, muOS assigns the system's default core the first time the folder is listed or opened. Matching is **case-insensitive**: `SNES`, `Snes` and `snes` all work. | verified from source | `MF/common/content/core/common.c#L382-L400`; `MF/module/muxplore.c#L621`, `#L702` |
| M15 | Docs: when muOS finds a known name it assigns a default core; otherwise the user picks one at first launch | documented | https://muos.dev/help/addcontent (search snippet; not opened) |

The names chosen below are present in the system's `friendly` list (checked by script against `core.json`, 38 of 38
found). Where possible they equal the names in the other profiles (D18). Systems with **no** muOS system in
`core.json` 2606.0: GameCube, Wii, Wii U, PS2, PS3, Vita, Xbox, Xbox 360, Jaguar CD, FM Towns, Pippin and Windows
(verified: no such system key).

### 3.4 Persistent writable directory

| # | Fact | Confidence | Source |
|---|---|---|---|
| M16 | Root fs: `ext4` (device config). `/opt/muos/script/system/rootfs.sh` creates links in `/etc` at runtime, so the root fs is writable. | verified from source (type, script) / inferred (rw at runtime) | `MI/device/common/config/storage/root/type`; `MI/script/system/rootfs.sh#L106-L115` |
| M17 | User apps: the frontend lists `/opt/muos/share/application/*`, `/mnt/sdcard/MUOS/application/*` and `/mnt/mmc/MUOS/application/*`. An app is a folder with `mux_launch.sh` (header comments `# HELP:`, `# ICON:`, `# GRID:`). Folders without `mux_launch.sh` are hidden. | verified from source | `MF/module/muxapp.c#L222-L246`; `MI/share/application/2048 Plus/mux_launch.sh#L1-L4` |
| M18 | App launch: `[ -x "$RUN_APP/mux_launch.sh" ]` and then runs `"$RUN_APP"/mux_launch.sh "$RUN_APP"`, so the exec bit is required | verified from source | `MI/script/mux/frontend.sh#L151-L157` |
| M19 | Update survival: updates ship `/opt/muos` content. The `MUOS/` tree on the cards holds user data (bios, saves, themes, apps). | inferred (the update mechanism was not read) | `MI/script/device/bind.sh` (PRIORITY/STANDARD locs include `application`) |
| M20 | `umask 022` via `/etc/profile.d/umask.sh` (login shells; not proven for init) | verified from source | `MI/share/conf/rootfs/umask.sh` |

**Recommendation:** `bin_dir: /mnt/mmc/MUOS/application/Mothdex` (`verified: false`). It is on the card, it survives
updates (inferred), and it becomes a visible app if a `mux_launch.sh` is added later. Alternative:
`/usr/local/bin` on the ext4 root fs, which has POSIX perms but is probably lost on reflash (inferred). Exec on exFAT
works only if the mount's default `fmask` leaves the x bit (inferred; device check B-M3).

### 3.5 Ports / launcher

| # | Fact | Confidence | Source |
|---|---|---|---|
| M21 | Folder names `scripts`, `script`, `ports`, `port`, `externalports`, `externalport`, `external`, `apps`, `app` (case-insensitive, separators ignored) auto-assign to **"External - Ports"**, whose default core is `external` with launcher `general.sh` | verified from source | `MI/share/info/manifest/core.json` key `External - Ports` |
| M22 | `ext-general.sh` sets up the SDL environment and runs `"$FILE"` **directly**, so the script needs the exec bit and a valid shebang. A line `PORT_32BIT="Y"` switches to 32-bit libs. | verified from source | `MI/script/launch/ext-general.sh` |
| M23 | PortMaster scripts dir on muOS: `<card>/ROMS/Ports`; data `<card>/ports`; PortMaster itself in `/mnt/mmc/MUOS/PortMaster` | verified from source / documented | `PM/.../config.py#L100-L110`; `MI/share/application/PortMaster/mux_launch.sh`; https://muos.dev/installation/portmaster ("Launcher `.sh` files go in `/roms/Ports/`"; an example shows `roms/PORTS/`) |
| M24 | Ports are opened from Explore Content → Ports | documented | https://muos.dev/installation/portmaster |

**Recommendation:** `launcher: { kind: sh, dir: '${MATCH}/Ports', verified: false }`. The name `Ports` matches
PortMaster. On exFAT, `ports`, `Ports` and `PORTS` are one directory; on an ext4 card they are three (inferred). The
same template works (it has `#!/bin/sh`), **but the exec bit must actually stick**. On exFAT that depends on the mount
umask (M7, inferred). Alternative for later (schema change): `kind: muos_app`, writing
`MUOS/application/Mothdex/mux_launch.sh` with the `HELP/ICON/GRID` header. That is native to muOS, but it is not a
"Port" and needs a new launcher kind.

### 3.6 Refresh

| # | Fact | Confidence | Source |
|---|---|---|---|
| M25 | The explorer (`muxplore`) re-reads the directory each time it builds the list (`add_directory_and_file_names`, live item counts from `union_get_directory_item_count`). There is no persistent game-list cache; the only caches are in-memory per process. | verified from source | `MF/module/muxplore.c#L613-L702`; `MF/common/content/catalogue.c` (in-memory only) |
| M26 | No HTTP or IPC reload endpoint was found (`muweb` is a web dashboard, not a list reload) | inferred (absence) | `MF/module/muweb.c` |

**Recommendation:** `refresh: { kind: none, verified: false }`. The source supports "nothing to do", but whether an
already-open list redraws without leaving the folder is a device check.

### 3.7 Filesystem notes (muOS)

- Default SD1 and SD2 = exFAT (M11): no ownership or permission bits, case-insensitive, no symlinks. Mount options set
  no `uid`, `gid` or `fmask`, so file modes come from the mounting process's umask (inferred: probably 0755, which is
  executable). `chmod` changes are not stored (exFAT driver behaviour, inferred).
- ext4 SD cards are supported (M7). There, POSIX perms apply and names are case-sensitive.
- Everything Mothdex writes on muOS (ROMs, bin_dir, launcher) is on exFAT unless the user formatted the card ext4.

---

## 4. Cross-cutting findings for Alicerce and Sentinela (contract impact)

1. **TH-31 (world-writable or ownership check) will refuse the launcher dir on ROCKNIX ext4.** `/storage/roms/ports`
   is created `0777 root root` by tmpfiles (R13, verified from source). The current exception covers only
   `batocera`/`recalbox` on FAT-family filesystems, and here the filesystem is ext4. Options: refuse (no Port on
   ROCKNIX), extend the exception to ROCKNIX's tmpfiles-created dirs, or `chmod 0755` the dir. tmpfiles `d` lines
   re-apply the mode at boot, so a chmod is undone at the next boot (inferred from tmpfiles semantics).
   **Decision needed.**
2. **On exFAT (muOS always, ROCKNIX simple storage),** bin_dir and the launcher dir have synthetic modes. If those are
   0755 root, `dir_safe` passes, but the threat model's premise ("filesystem proves the owner") does not hold. Extend
   or re-justify the TH-31 exception for `rocknix` and `muos` explicitly.
3. **The launcher-folder deny list (CR-3) names only `ports`, `ports_scripts`, `windows` and the launcher dir.**
   `Profile.IsLauncherPath` (`internal/library/profile.go` ~L259) ignores case, but it does not strip separators and
   does not know muOS's other names. muOS runs scripts from any folder whose normalised name is in M21. A user
   override such as `profile.folders.x: apps`, `Scripts` or `external-ports` would download into an executed folder.
   For `muos`, deny all nine names after muOS's own normalisation (lowercase, strip ` -_+`). For `rocknix`, also deny
   `heroic`, `moonlight` and `mplayer` (all run `.sh`). This could be a per-profile `launcher_folders:` list in the
   schema (Alicerce).
4. **ROCKNIX `windows` runs `.sh` through bash** (not `.bat`). `pc` stays unmapped (D19) and `windows` is already
   denied.
5. **Knulli matches the `batocera` profile** today (R6). This is probably fine (same layout), but it is unrecorded.
6. `${MATCH}` limitation for muOS (§3.1): document it, or allow non-yielding probes.

---

## 5. Full folder map (67 Mothdex ids)

Legend: **folder** = value for `folders`. `—` = unmapped (no system). `(unmapped: …)` = a folder exists but the D18/D19
rules keep the id unmapped. `alt` = a second valid folder.

| Mothdex id | ROCKNIX | muOS (name in `friendly` → muOS system) |
|---|---|---|
| `nes` | `nes` | `nes` → Nintendo NES - Famicom |
| `fds` | `fds` | `fds` → Nintendo Famicom Disk System |
| `snes` | `snes` (alt `sfc`) | `snes` → Nintendo SNES - SFC |
| `n64` | `n64` | `n64` → Nintendo N64 |
| `64dd` | `n64dd` | `n64dd` → Nintendo N64 (same system as `n64`; ⚠ whether its default core runs 64DD discs is unverified) |
| `gc` | `gamecube` (SoC-gated) | — |
| `wii` | `wii` (SoC-gated) | — |
| `wiiu` | `wiiu` (SoC-gated) | — |
| `vb` | `virtualboy` | `virtualboy` → Nintendo Virtual Boy |
| `ps1` | `psx` | `psx` → Sony PlayStation |
| `ps2` | `ps2` (SoC-gated) | — |
| `ps3` | `ps3` (SoC-gated) | — |
| `sms` | `mastersystem` | `mastersystem` → Sega Master System |
| `md` | `megadrive` (alt `genesis`) | `megadrive` → Sega Mega Drive - Genesis |
| `scd` | `segacd` (alt `megacd`; both exist) | `segacd` → Sega Mega CD - Sega CD (alt `megacd`) |
| `32x` | `sega32x` | `sega32x` → Sega 32X |
| `sat` | `saturn` | `saturn` → Sega Saturn |
| `dc` | `dreamcast` | `dreamcast` → Sega Dreamcast |
| `xbox` | `xbox` (SoC-gated) | — |
| `x360` | — | — |
| `tg16` | `pcengine` (alt `tg16`) | `pcengine` → NEC PC Engine (alt `tg16`) |
| `tgcd` | `pcenginecd` (alt `tg16cd`) | `pcenginecd` → NEC PC Engine CD (alt `tgcd`) |
| `pcfx` | `pcfx` | `pcfx` → NEC PC-FX |
| `a26` | `atari2600` | `atari2600` → Atari 2600 |
| `a52` | `atari5200` | `atari5200` → Atari 5200 |
| `a78` | `atari7800` | `atari7800` → Atari 7800 |
| `jag` | `atarijaguar` | `atarijaguar` → Atari Jaguar |
| `jcd` | — | — |
| `ngcd` | `neocd` | `neogeocd` → SNK Neo Geo CD (alt `neocd`) |
| `3do` | `3do` | `3do` → The 3DO Company - 3DO |
| `cdi` | `cdi` | `cdi` → Philips CDi |
| `intv` | `intellivision` | `intellivision` → Mattel Intellivision |
| `cv` | `coleco` (system `colecovision`, path `coleco`) | `colecovision` → ColecoVision |
| `pip` | — | — |
| `gb` | `gb` | `gb` → Nintendo Game Boy |
| `gbc` | `gbc` | `gbc` → Nintendo Game Boy Color |
| `gba` | `gba` | `gba` → Nintendo Game Boy Advance |
| `pmin` | `pokemini` | `pokemini` → Nintendo Pokemon Mini |
| `nds` | `nds` | `nds` → Nintendo DS |
| `dsi` | — (`ndsiware` exists: "Nintendo DSiWare"; candidate, D18 keeps `dsi` unmapped) | — (`dsi` is a friendly name of Nintendo DS; same D18 reasoning) |
| `3ds` | `3ds` (SoC-gated) | `3ds` → Nintendo 3DS |
| `n3ds` | `3ds` | `3ds` |
| `psp` | `psp` | `psp` → Sony PlayStation Portable |
| `psv` | `psvita` (SoC-gated) | — |
| `gg` | `gamegear` | `gamegear` → Sega Game Gear |
| `lynx` | `atarilynx` | `atarilynx` → Atari Lynx (alt `lynx`) |
| `mame` | (unmapped: `mame`, `arcade` exist; D18) | (unmapped: Arcade system takes `mame`, `fbneo`, `cps1`–`3`…; D18) |
| `hbmame` | — | (unmapped: `hbmame` → Arcade; D18) |
| `fbn` | (unmapped: system `fbn`, path `fbneo`; D18) | (unmapped: `fbneo` → Arcade; D18) |
| `naomi` | (unmapped: `naomi`; D18) | (unmapped: `naomi` → Sega Atomiswave Naomi; D18) |
| `naomi2` | — | — |
| `chih` | — | — |
| `tri` | (unmapped: `triforce`, SoC-gated; D18) | — |
| `lind` | — | — |
| `ring` | — | — |
| `ring2` | — | — |
| `s246` | — | — |
| `m2` | — | — |
| `sgv` | — | — |
| `s573` | — | — |
| `fbeat` | — | — |
| `eamu` | — | — |
| `dos` | `pc` (system `pc`, fullname "DOS") | `dos` → PC DOS (alt `pc`, `msdos`) |
| `pc` | (unmapped: D19; ROCKNIX `windows` runs `.sh`, a launcher folder) | — (no Windows system) |
| `mac` | `mac` (system `macintosh`, path `mac`) | `macintosh` → Apple Macintosh |
| `pc98` | `pc98` (system `pc-9800`) | `pc98` → NEC PC98 |
| `fmt` | — | — |

Counts: ROCKNIX **45** mapped, muOS **38** mapped (of 67).

Naming choices to confirm (Regente, D18 style): `scd` → `segacd` on both (ROCKNIX and muOS also accept `megacd`);
`ngcd` → `neocd` on ROCKNIX (its only name) but `neogeocd` on muOS (the majority name across the other profiles);
`dsi` stays unmapped although ROCKNIX has a dedicated `ndsiware` folder.

---

## 6. Draft profiles

### 6.1 `profiles/rocknix.yaml`

```yaml
# Source: T-136 research (2026-12-01). ROCKNIX/distribution tag 20261101 @ cefc14339a4ae18c02bb69888f27835e50664b60:
# os-release from scripts/image, folders = basename of SYSTEM_PATH in config/emulators/*.conf, ports from
# config/emulators/ports.conf + runemu.sh; refresh from ROCKNIX/emulationstation-next @ f6c54287 (HttpServerThread.cpp).
# Verified flags: true = confirmed in the cited source (not on hardware), false = inferred or convention.
# Unmapped on purpose (unmapped: error): arcade ids (D18), ids with no system, pc (D19), dsi (D18; ndsiware exists).
# Some systems exist only on some SoCs (3ds, gamecube, wii, wiiu, ps2, ps3, psvita, xbox): the folder name is still right.
schema: 1
id: rocknix
name: ROCKNIX
os: linux
priority: 90
detect:
  all:
    - { os_release: { OS_NAME: ROCKNIX }, verified: true }
roms:
  root: /storage/roms
  root_verified: true
  folders_verified: true
  layout: per_system
  unmapped: error
  folders:
    32x: sega32x
    3do: 3do
    3ds: 3ds
    64dd: n64dd
    a26: atari2600
    a52: atari5200
    a78: atari7800
    cdi: cdi
    cv: coleco
    dc: dreamcast
    dos: pc
    fds: fds
    gb: gb
    gba: gba
    gbc: gbc
    gc: gamecube
    gg: gamegear
    intv: intellivision
    jag: atarijaguar
    lynx: atarilynx
    mac: mac
    md: megadrive
    n3ds: 3ds
    n64: n64
    nds: nds
    nes: nes
    ngcd: neocd
    pc98: pc98
    pcfx: pcfx
    pmin: pokemini
    ps1: psx
    ps2: ps2
    ps3: ps3
    psp: psp
    psv: psvita
    sat: saturn
    scd: segacd
    sms: mastersystem
    snes: snes
    tg16: pcengine
    tgcd: pcenginecd
    vb: virtualboy
    wii: wii
    wiiu: wiiu
    xbox: xbox
bin_dir: { path: /storage/bin, verified: false }          # on PATH (001-functions) on ext4 /storage; update survival inferred
launcher: { kind: sh, dir: /storage/roms/ports, verified: true }   # run as `bash <file>`; dir is 0777 on ext4 (TH-31, §4.1)
refresh: { kind: http_get, url: "http://127.0.0.1:1234/reloadgames", timeout: 3s, verified: true }
```

### 6.2 `profiles/muos.yaml`

```yaml
# Source: T-136 research (2026-12-01). MustardOS/internal tag 2606.0_Andromeda @ db2a3bd08b718320e9f237ba3d8262373473f042
# (os_release.sh, storage.sh, core.json friendly names, ext-general.sh) and MustardOS/frontend @ 876f00d5
# (folder-name matching in common/content/core/common.c, union of usb/sdcard/mmc, live directory scan).
# muOS folder names are free-form: any name in a system's `friendly` list (case-insensitive, " -_+" ignored) is
# auto-assigned. The names below are all in that list and follow D18 where possible.
# ROM root: SD2 (/mnt/sdcard/ROMS) when mounted, else SD1 (/mnt/mmc/ROMS), first any-probe wins (as PortMaster does).
# Unmapped on purpose: arcade ids (D18), ids with no muOS system, pc (no Windows system), dsi (D18).
schema: 1
id: muos
name: muOS
os: linux
priority: 90
detect:
  all:
    - { os_release: { ID: muos }, verified: true }
  any:
    - { dir: /mnt/sdcard/ROMS, verified: true }
    - { dir: /mnt/mmc/ROMS, verified: true }
roms:
  root: '${MATCH}'
  root_verified: true
  folders_verified: true
  layout: per_system
  unmapped: error
  folders:
    32x: sega32x
    3do: 3do
    3ds: 3ds
    64dd: n64dd
    a26: atari2600
    a52: atari5200
    a78: atari7800
    cdi: cdi
    cv: colecovision
    dc: dreamcast
    dos: dos
    fds: fds
    gb: gb
    gba: gba
    gbc: gbc
    gg: gamegear
    intv: intellivision
    jag: atarijaguar
    lynx: atarilynx
    mac: macintosh
    md: megadrive
    n3ds: 3ds
    n64: n64
    nds: nds
    nes: nes
    ngcd: neogeocd
    pc98: pc98
    pcfx: pcfx
    pmin: pokemini
    ps1: psx
    psp: psp
    sat: saturn
    scd: segacd
    sms: mastersystem
    snes: snes
    tg16: pcengine
    tgcd: pcenginecd
    vb: virtualboy
bin_dir: { path: /mnt/mmc/MUOS/application/Mothdex, verified: false }   # exFAT; exec bit from mount umask (inferred)
launcher: { kind: sh, dir: '${MATCH}/Ports', verified: false }          # run directly ("$FILE"): needs shebang + exec bit
refresh: { kind: none, verified: false }                                 # explorer re-reads dirs (source); live redraw unchecked
```

`folders_verified: true` on muOS means "each name is accepted by muOS's matcher" (verified from source). It does not
mean "this is the folder muOS creates", because muOS creates none. If Alicerce reads the flag as "the frontend's own
folder", set it to `false`.

---

## 7. Open questions that need a real device

| Ref | Question | Why source cannot settle it |
|---|---|---|
| B-R1 | ROCKNIX: does `curl http://127.0.0.1:1234/reloadgames` return and reload the list on a 20261101 build? | Only the code path is verified |
| B-R2 | ROCKNIX: mode and owner of `/storage/roms/ports` on (a) internal ext4 and (b) an exFAT card (`stat -c '%a %U' …`, `stat -f -c %T /storage/roms`) | Affects TH-31 (§4.1-4.2) |
| B-R3 | ROCKNIX: does `/storage/bin` survive an OTA update? Is it on PATH for the SSH session the installer uses? | The update script was not read |
| B-R4 | ROCKNIX: does an SDL2/SDL3 GUI started as a Port get display and pads on sway (Wayland) and non-sway devices? Does `game_scope`/gamescope wrap Ports? | Runtime |
| B-R5 | ROCKNIX: which games card state is active (simple bind or merged overlay) on the beta testers' devices? | User config |
| B-M1 | muOS: on an exFAT SD1, does a file created by the installer get the exec bit, and does `chmod 0755` succeed or fail with `EPERM`? (`mount` options and modes) | exFAT driver plus init umask |
| B-M2 | muOS: is `/etc/os-release` present with `ID=muos` from the first boot, and since which muOS release? (`os_release.sh` runs async at boot) | Older releases not checked |
| B-M3 | muOS: does `ROMS/Ports/Mothdex.sh` appear under Explore → Ports and launch (auto-assign to External - Ports)? Is the SDL env from `SETUP_SDL_ENVIRONMENT` enough for the GUI? | Runtime |
| B-M4 | muOS: when SD2 is not inserted, is there a stray `/mnt/sdcard/ROMS` on the root fs? (It would make `${MATCH}` point at the root partition.) | Image contents |
| B-M5 | muOS: libc (glibc vs musl) and loader path of the rootfs; SDL2 version in `/usr/lib` | Rootfs is built outside `internal` (not checked) |
| B-M6 | muOS: does a newly downloaded file show without leaving and re-entering the folder? | UI behaviour |
| B-M7 | muOS: does `/mnt/mmc/MUOS/application/Mothdex` survive a `.muxupd` update? | The update mechanism was not read |

## 8. Loader check of the drafts

I loaded both drafts as user overrides (`$XDG_CONFIG_HOME/mothdex/profiles/{rocknix,muos}.yaml`) with a scratch build
of `cmd/mothdex` from the current working tree and ran `profile show --profile <id>`. Both loaded with **no schema or
folder-value errors**: rocknix has 45 folders and muos 38. The only warnings come from the non-device host: probes not
matched, `${MATCH}` empty, ROM root missing. No repository file was changed.
