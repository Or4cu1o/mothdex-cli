# ROCKNIX and muOS (profiles.md sections 3 and 4; sourced by cases.sh, root pass). Fake trees and a fake
# /proc/self/mountinfo: no device. The numbers in the comments are the test list of the contract (cli PR 177).

ROC_PORTS=/storage/roms/ports
ROC_PORT=$ROC_PORTS/Mothdex.sh
ROC_TEMPLATE=$(printf '#!/bin/sh\n# mothdex-launcher v3\nexec "/storage/bin/mothdex-gui"')
ROC_STATE=/storage/bin/.mothdex-install.json
MOUNTS=/tmp/mountinfo
WARNING="Any process, or a network share client, that can write /storage/roms/ports can replace Mothdex.sh, which EmulationStation runs as root."
STORAGE_LINE="30 20 179:2 / /storage rw,noatime - ext4 /dev/mmcblk0p2 rw"
CARD_LINE="35 30 179:9 / /storage/games-external rw - ext4 /dev/mmcblk1p1 rw"
L=/storage/games-internal/roms
U=/storage/games-external/roms
INTERNAL_BIND="40 30 179:2 /games-internal/roms /storage/roms rw,noatime shared:5 - ext4 /dev/mmcblk0p2 rw"
CARD_BIND="41 30 179:9 /roms /storage/roms rw - ext4 /dev/mmcblk1p1 rw"
OVERLAY="42 30 0:50 / /storage/roms rw,relatime - overlay overlay rw,lowerdir=$L,upperdir=$U,workdir=/storage/games-external/.tmp"
OVERLAY_REVERSED="42 30 0:50 / /storage/roms rw - overlay overlay rw,lowerdir=$U,upperdir=$L,workdir=/storage/games-internal/.tmp"

# mounts <line of /storage/roms>...
mounts() { printf '%s\n' "$STORAGE_LINE" "$CARD_LINE" "$@" >$MOUNTS; }

# fs_rocknix [mode of the ports folder]
fs_rocknix() {
  mkdir -p $ROC_PORTS $L $U
  chmod "${1:-0777}" $ROC_PORTS
  printf 'OS_NAME="ROCKNIX"\nOS_VERSION="20261101"\n' >/etc/os-release
  HOME=/storage
  FAKE_MOUNTINFO=$MOUNTS
  export HOME FAKE_MOUNTINFO
  mounts "$INTERNAL_BIND"
}

# fs_muos <card>... (mmc, sdcard)
fs_muos() {
  for c in "$@"; do mkdir -p "/mnt/$c/ROMS"; done
  printf 'NAME=MustardOS\nID=muos\nVERSION_ID=2606.0\n' >/etc/os-release
  HOME=/root
  export HOME
}

reset_ports() {
  reset "$1"
  rm -rf /mnt/mmc /mnt/sdcard /tmp/ports-victim "$MOUNTS" "$FAKE_LOG.mv" "$FAKE_LOG.chmod" /root/.local /root/.profile
  unset FAKE_FSTYPE FAKE_NO_MOUNT_EXEC FAKE_MOUNTINFO FAKE_MOUNTED FAKE_SUFFIX FAKE_NO_MKTEMP_U FAKE_NO_MV_T FAKE_RACE FAKE_NOEXEC_LAUNCHER FAKE_UID
}

# A run that must not block on a pipe: bounded by the real timeout (the shim of that name only records).
# shellcheck disable=SC2034  # RC is read by rc_is (cases.sh)
bounded_inst() {
  for real in /usr/bin/timeout /bin/timeout; do
    if [ -x "$real" ]; then break; fi
  done
  "$real" 60 sh "$REPO/install.sh" "$@" >"$OUT" 2>&1
  RC=$?
}

no_temp() { [ -z "$(find "$1" -maxdepth 1 -name '.Mothdex.sh.*' 2>/dev/null)" ]; }
random_temp_used() { grep -Eq "^-T -f $ROC_PORTS/[.]Mothdex[.]sh[.][a-z0-9]{16} $ROC_PORT\$" "$FAKE_LOG.mv"; }
launcher_refused() { # label: the binaries are installed, no launcher, and nothing is left behind
  check "$1: the CLI and GUI are installed" test -x /storage/bin/mothdex-gui
  check "$1: no launcher" absent $ROC_PORT
  check "$1: no temporary file" no_temp $ROC_PORTS
  check "$1: skip explained" out_has "launcher skipped"
  check "$1: state records no launcher" file_has $ROC_STATE '"launcher": ""'
}
make_victim() { # file or dir, mode 0700
  if [ "$1" = file ]; then echo precious >/tmp/ports-victim; else mkdir /tmp/ports-victim; fi
  chmod 0700 /tmp/ports-victim
}
victim_unchanged() { # label, file or dir
  check "$1: victim mode unchanged" mode_is /tmp/ports-victim 700
  if [ "$2" = file ]; then
    check "$1: victim content unchanged" text_is "$(cat /tmp/ports-victim)" precious
  else
    check "$1: nothing moved into the folder" test -z "$(ls -A /tmp/ports-victim)"
  fi
}

# --- detection --------------------------------------------------------------------------------------------------

reset_ports rocknix-detected
fs_rocknix
inst --version v1.3.0
check "exit 0" rc_is 0
check "profile rocknix" out_has "profile: rocknix"
check "bin_dir /storage/bin is 0755" mode_is /storage/bin 755
reset_ports jelos-is-generic
fs_rocknix
printf 'OS_NAME="JELOS"\n' >/etc/os-release
inst --dry-run --version v1.2.3
check "JELOS is not ROCKNIX" out_has "profile: generic"

# 1: root, ports 0777 or 1777, each known form of /storage/roms: written, with the warning.
for mode in 0777 1777; do
  for form in "$INTERNAL_BIND" "$CARD_BIND" "$OVERLAY" "$OVERLAY_REVERSED"; do
    reset_ports "rocknix-written-$mode"
    fs_rocknix $mode
    mounts "$form"
    inst --version v1.3.0
    check "exit 0 ($form)" rc_is 0
    check "launcher is the template ($form)" text_is "$(cat $ROC_PORT)" "$ROC_TEMPLATE"
    check "umask mode, never chmodded" mode_is $ROC_PORT 644
    check "folder mode untouched" mode_is $ROC_PORTS "${mode#0}"
    check "warning printed" out_has "$WARNING"
    check "random temporary name, mv -T" random_temp_used
    check "no temporary file" no_temp $ROC_PORTS
    check "state records the launcher" file_has $ROC_STATE "\"launcher\": \"$ROC_PORT\""
    check "frontend asked to reload" test -s "$FAKE_LOG.refresh"
  done
done
inst --version v1.3.0
check "a marked launcher is rewritten" rc_is 0
check "the temporary name differs between runs" test "$(grep -F "$ROC_PORT" "$FAKE_LOG.mv" | sort -u | grep -c .)" -eq 2
inst --uninstall
check "uninstall removes the marked launcher" absent $ROC_PORT
check "uninstall removes the binaries" absent /storage/bin/mothdex

# 2: refused cases.
for mode in 0757 0707 0702 2777 3777; do
  reset_ports "rocknix-mode-$mode"
  fs_rocknix $mode
  inst --version v1.3.0
  launcher_refused "mode $mode"
done
reset_ports rocknix-foreign-owner
fs_rocknix
chown 1234 $ROC_PORTS
inst --version v1.3.0
launcher_refused "non-root owner"
reset_ports rocknix-non-root-installer
fs_rocknix
FAKE_UID=1234
export FAKE_UID
inst --version v1.3.0
unset FAKE_UID
check "non-root installer: no launcher" absent $ROC_PORT
check "non-root installer: skip explained" out_has "launcher skipped"
reset_ports other-profile-same-tree
fs_rocknix
mkdir -p /storage/roms/ports_scripts
chmod 0777 /storage/roms/ports_scripts
inst --profile emuelec --bin-dir /storage/bin --version v1.3.0
check "another profile gets no exception" absent /storage/roms/ports_scripts/Mothdex.sh
check "another profile: skip explained" out_has "launcher skipped"
reset_ports rocknix-ports-is-a-link
fs_rocknix
rmdir $ROC_PORTS
mkdir /storage/realports
chmod 0777 /storage/realports
ln -s /storage/realports $ROC_PORTS
inst --version v1.3.0
check "ports link: nothing written through it" absent /storage/realports/Mothdex.sh
check "ports link: skip explained" out_has "launcher skipped"
reset_ports rocknix-parent-is-a-link
fs_rocknix
mv /storage/roms /storage/elsewhere
ln -s /storage/elsewhere /storage/roms
inst --version v1.3.0
check "parent link: no launcher" absent /storage/elsewhere/ports/Mothdex.sh
check "parent link: skip explained" out_has "launcher skipped"
for dir in /storage/roms /storage; do
  reset_ports "rocknix-ancestor-$dir"
  fs_rocknix
  chmod 0777 $dir
  inst --version v1.3.0
  check "writable ancestor $dir: no launcher" absent $ROC_PORT
  chmod 0755 $dir
done
reset_ports rocknix-sticky-ancestor
fs_rocknix
chmod 1777 /storage/roms
inst --version v1.3.0
check "a sticky ancestor is accepted" test -f $ROC_PORT

# 3: the exception never covers bin_dir.
reset_ports rocknix-bin-dir-0777
fs_rocknix
mkdir -p /storage/bin
chmod 0777 /storage/bin
inst --version v1.3.0
check "world-writable /storage/bin refused" rc_not0
check "no binary" absent /storage/bin/mothdex
reset_ports rocknix-bin-dir-is-ports
fs_rocknix
inst --bin-dir $ROC_PORTS --version v1.3.0
check "ports as bin_dir refused" rc_not0
check "no binary in ports" absent $ROC_PORTS/mothdex

# 4: planted links, at the temporary name and at the launcher, before the run and during it.
for kind in file dir; do
  reset_ports "rocknix-temp-link-$kind"
  fs_rocknix
  make_victim $kind
  ln -s /tmp/ports-victim $ROC_PORTS/.Mothdex.sh.aaaaaaaaaaaaaaaa
  FAKE_SUFFIX=aaaaaaaaaaaaaaaa
  export FAKE_SUFFIX
  bounded_inst --version v1.3.0
  check "temp link to a $kind: no launcher" absent $ROC_PORT
  victim_unchanged "temp link to a $kind" $kind
  for when in before during; do
    reset_ports "rocknix-launcher-link-$kind-$when"
    fs_rocknix
    make_victim $kind
    if [ $when = before ]; then
      ln -s /tmp/ports-victim $ROC_PORT
    else
      FAKE_RACE=/tmp/ports-victim
      export FAKE_RACE
    fi
    bounded_inst --version v1.3.0
    check "exit 0" rc_is 0
    victim_unchanged "$when" $kind
    if [ $when = before ]; then
      check "a link that was there is kept" test -L $ROC_PORT
    elif [ -L $ROC_PORT ]; then
      # busybox mv -T refuses to rename over a link to a folder: no launcher, which is the safe side
      check "only a link to a folder may stay" test $kind = dir
      check "refusal explained" out_has "launcher: skipped"
    else
      check "the rename replaced the raced link itself" text_is "$(cat $ROC_PORT)" "$ROC_TEMPLATE"
    fi
    check "no temporary file" no_temp $ROC_PORTS
  done
done
reset_ports rocknix-no-mv-T
fs_rocknix
FAKE_NO_MV_T=1
export FAKE_NO_MV_T
inst --version v1.3.0
launcher_refused "no mv -T"

# 5: only a regular file with our marker is rewritten or removed.
for kind in unmarked link fifo dir; do
  reset_ports "rocknix-keeps-$kind"
  fs_rocknix
  case $kind in
    unmarked) echo 'echo mine' >$ROC_PORT ;;
    link)
      printf '# mothdex-launcher v3\n' >/tmp/ports-victim
      ln -s /tmp/ports-victim $ROC_PORT
      ;;
    fifo) mkfifo $ROC_PORT ;;
    dir) mkdir $ROC_PORT ;;
  esac
  before=$(ls -ld $ROC_PORT)
  bounded_inst --version v1.3.0
  check "install: exit 0, no hang" rc_is 0
  check "install: kept" text_is "$(ls -ld $ROC_PORT)" "$before"
  check "install: reported" out_has "keeping existing"
  bounded_inst --uninstall
  check "uninstall: exit 0, no hang" rc_is 0
  check "uninstall: kept" text_is "$(ls -ld $ROC_PORT)" "$before"
done

# 10: pipes and links at guessable names are never touched, and the name is random.
reset_ports rocknix-guessed-names
fs_rocknix
now=$(date +%s)
for n in $$ $(($$ + 1)) $(($$ + 2)); do mkfifo "$ROC_PORTS/.Mothdex.sh.$n"; done
for n in "$now" $((now + 1)) $((now + 2)); do ln -s /dev/null "$ROC_PORTS/.Mothdex.sh.$n"; done
before=$(ls -l $ROC_PORTS/.Mothdex.sh.*)
bounded_inst --version v1.3.0
check "exit 0, no hang" rc_is 0
check "launcher written" text_is "$(cat $ROC_PORT)" "$ROC_TEMPLATE"
check "random temporary name" random_temp_used
check "planted names untouched" text_is "$(ls -l $ROC_PORTS/.Mothdex.sh.*)" "$before"
for planted in fifo devnull; do
  reset_ports "rocknix-$planted-at-the-name"
  fs_rocknix
  name=$ROC_PORTS/.Mothdex.sh.bbbbbbbbbbbbbbbb
  if [ $planted = fifo ]; then mkfifo $name; else ln -s /dev/null $name; fi
  FAKE_SUFFIX=bbbbbbbbbbbbbbbb
  export FAKE_SUFFIX
  bounded_inst --version v1.3.0
  check "exit 0, never opened" rc_is 0
  check "no launcher" absent $ROC_PORT
  check "skip explained" out_has "launcher: skipped"
done
for bad in short ABCDEFGHIJKLMNOP ../../../tmp/xxx aaaaaaaaaaaaaaa; do
  reset_ports rocknix-bad-random
  fs_rocknix
  FAKE_SUFFIX=$bad
  FAKE_NO_MKTEMP_U=1
  export FAKE_SUFFIX FAKE_NO_MKTEMP_U
  inst --version v1.3.0
  launcher_refused "random source answers $bad"
done
reset_ports rocknix-mktemp-fallback
fs_rocknix
FAKE_SUFFIX=short
export FAKE_SUFFIX
inst --version v1.3.0
check "mktemp -u stands in for a failed read" random_temp_used

# 11: mountinfo only refuses. (printf writes the lines as they are: \040 stays an escape.)
for bad in "" \
  '40 30 179:2 /games-internal/ro\040ms /storage/roms rw - ext4 /dev/mmcblk0p2 rw' \
  '40 30 179:2 /games-internal/roms /storage/roms rw - ext4 /dev/mmc\040blk rw' \
  "40 30 179:2 /other/roms /storage/roms rw - ext4 /dev/mmcblk0p2 rw" \
  "40 30 179:7 /games-internal/roms /storage/roms rw - ext4 /dev/sda1 rw" \
  "41 30 179:2 /roms /storage/roms rw - ext4 /dev/mmcblk0p2 rw" \
  "40 30 179:2 /games-internal/roms /storage/roms rw ext4 /dev/mmcblk0p2 rw" \
  "40 30 179:2 /games-internal/roms /storage/roms rw - ext4" \
  "42 30 0:50 / /storage/roms rw - overlay overlay rw,lowerdir=/tmp/x,upperdir=$U" \
  "42 30 0:50 / /storage/roms rw - overlay overlay rw,lowerdir=$L:/tmp/x,upperdir=$U" \
  "42 30 0:50 / /storage/roms rw - overlay overlay rw,lowerdir=$L,upperdir=$L" \
  "42 30 0:50 / /storage/roms rw - overlay overlay rw,lowerdir=$L" \
  "42 30 0:50 / /storage/roms rw - tmpfs tmpfs rw"; do
  reset_ports rocknix-mountinfo
  fs_rocknix
  mounts "$bad"
  inst --version v1.3.0
  launcher_refused "mountinfo $bad"
done
reset_ports rocknix-overmounted
fs_rocknix
mounts "$INTERNAL_BIND" "50 40 0:60 / /storage/roms rw - tmpfs tmpfs rw"
inst --version v1.3.0
launcher_refused "an unknown mount over a known one"
reset_ports rocknix-real-mountinfo
fs_rocknix
unset FAKE_MOUNTINFO
inst --version v1.3.0
launcher_refused "no entry in the real mountinfo"
for src in $L $U /storage/games-internal /storage/games-external; do
  reset_ports "rocknix-source-$src"
  fs_rocknix
  chmod 0777 "$src"
  inst --version v1.3.0
  launcher_refused "writable fixed source $src"
  chmod 0755 "$src"
done
reset_ports rocknix-source-link
fs_rocknix
rmdir $U
mkdir /storage/other-roms
ln -s /storage/other-roms $U
inst --version v1.3.0
launcher_refused "a fixed source that is a link"

# 12: ports is not a mount point of its own.
reset_ports rocknix-ports-device
fs_rocknix
FAKE_MOUNTED=$ROC_PORTS
export FAKE_MOUNTED
inst --version v1.3.0
launcher_refused "ports on another device"
reset_ports rocknix-ports-mountinfo
fs_rocknix
mounts "$INTERNAL_BIND" "60 40 179:2 /x $ROC_PORTS rw - ext4 /dev/mmcblk0p2 rw"
inst --version v1.3.0
launcher_refused "ports listed as a mount point"

# 9: --profile rocknix alone is not enough.
reset_ports rocknix-profile-without-os-name
fs_rocknix
printf 'NAME="EmuELEC"\nID=emuelec\n' >/etc/os-release
inst --profile rocknix --version v1.3.0
launcher_refused "--profile rocknix on another system"

# 6: the FAT exception, on a stubbed filesystem type.
reset_ports rocknix-fat
fs_rocknix
mkdir -p /storage/bin
chmod 0777 /storage/bin
FAKE_FSTYPE=exfat inst --version v1.3.0
check "rocknix exFAT bin_dir accepted" rc_is 0
check "warned" out_has "has no file permissions"
check "launcher written" test -f $ROC_PORT
for card in mmc sdcard; do
  reset_ports "muos-fat-$card"
  fs_muos mmc sdcard
  mkdir -p "/mnt/$card/bin" /mnt/sdcard/ROMS/Ports
  chmod 0777 "/mnt/$card/bin" /mnt/sdcard/ROMS/Ports
  FAKE_FSTYPE=exfat inst --bin-dir "/mnt/$card/bin" --version v1.3.0
  check "muos exFAT in /mnt/$card accepted" rc_is 0
  check "warned" out_has "has no file permissions"
  check "launcher written" test -x /mnt/sdcard/ROMS/Ports/Mothdex.sh
done
for profile in rocknix muos; do
  reset_ports "$profile-fat-outside"
  mkdir -p /opt/bin /storage /mnt/mmc /mnt/sdcard
  chmod 0777 /opt/bin
  FAKE_FSTYPE=exfat inst --profile $profile --bin-dir /opt/bin --version v1.3.0
  check "$profile: outside its trees refused" rc_not0
  check "$profile: no binary" absent /opt/bin/mothdex
done
for fst in ext2/ext3 FAIL; do
  reset_ports muos-not-fat
  fs_muos mmc
  mkdir -p /mnt/mmc/bin
  chmod 0777 /mnt/mmc/bin
  FAKE_FSTYPE=$fst inst --bin-dir /mnt/mmc/bin --version v1.3.0
  check "muos, filesystem $fst: refused" rc_not0
  check "muos, filesystem $fst: no binary" absent /mnt/mmc/bin/mothdex
done

# The NTFS family holds links, so on these two systems it gets no FAT exception: a launcher written by path under the
# PID name would follow a planted link. The link is planted under the installer's own PID (exec keeps it).
# shellcheck disable=SC2034  # RC is read by rc_is (cases.sh)
planted_pid_inst() { # folder of the launcher
  # shellcheck disable=SC2016  # expanded by the inner shell
  sh -c 'ln -s /tmp/ports-victim "$1/.Mothdex.sh.$$"; exec sh "$2" --version v1.3.0' sh "$1" "$REPO/install.sh" >"$OUT" 2>&1
  RC=$?
}
for fst in ntfs ntfs3 fuseblk; do
  reset_ports "muos-$fst-planted-link"
  fs_muos mmc
  mkdir -p /mnt/mmc/ROMS/Ports
  chmod 0777 /mnt/mmc/ROMS/Ports
  make_victim file
  FAKE_FSTYPE=$fst
  export FAKE_FSTYPE
  planted_pid_inst /mnt/mmc/ROMS/Ports
  check "exit 0" rc_is 0
  check "no launcher" absent /mnt/mmc/ROMS/Ports/Mothdex.sh
  check "skip explained" out_has "launcher skipped"
  victim_unchanged "muos $fst" file

  reset_ports "rocknix-$fst-planted-link"
  fs_rocknix
  printf '%s\n' "$STORAGE_LINE" "35 30 179:9 / /storage/games-external rw - $fst /dev/mmcblk1p1 rw" \
    "41 30 179:9 /roms /storage/roms rw - $fst /dev/mmcblk1p1 rw" >$MOUNTS
  make_victim file
  FAKE_FSTYPE=$fst
  export FAKE_FSTYPE
  planted_pid_inst $ROC_PORTS
  check "exit 0" rc_is 0
  victim_unchanged "rocknix $fst" file
  # only the hardened write of the named folder is left: unpredictable name, no chmod
  check "written by the named-folder procedure" random_temp_used
  check "never chmodded" file_lacks "$FAKE_LOG.chmod" Mothdex.sh

  reset_ports "rocknix-$fst-bin-dir"
  fs_rocknix
  mkdir -p /storage/bin
  chmod 0777 /storage/bin
  FAKE_FSTYPE=$fst
  export FAKE_FSTYPE
  inst --version v1.3.0
  check "$fst bin_dir refused" rc_not0
  check "$fst: no binary" absent /storage/bin/mothdex
done

# The FAT exception needs the system itself, not only --profile.
reset_ports rocknix-fat-on-another-system
fs_rocknix
printf 'NAME="EmuELEC"\nID=emuelec\n' >/etc/os-release
mkdir -p /storage/bin
chmod 0777 /storage/bin
FAKE_FSTYPE=exfat inst --profile rocknix --version v1.3.0
check "--profile rocknix elsewhere: no FAT exception" rc_not0
check "no binary" absent /storage/bin/mothdex
reset_ports muos-fat-on-another-system
mkdir -p /mnt/mmc/ROMS /mnt/mmc/bin
printf 'NAME="EmuELEC"\nID=emuelec\n' >/etc/os-release
chmod 0777 /mnt/mmc/bin
FAKE_FSTYPE=exfat inst --profile muos --bin-dir /mnt/mmc/bin --version v1.3.0
check "--profile muos elsewhere: no FAT exception" rc_not0
check "no binary" absent /mnt/mmc/bin/mothdex

# An existing Ports folder is reused whatever its spelling: no second folder on a card that tells them apart.
for name in ports PORTS; do
  reset_ports "muos-existing-$name"
  fs_muos mmc
  mkdir -p /mnt/mmc/ROMS/$name
  inst --version v1.3.0
  check "launcher in $name" test -x /mnt/mmc/ROMS/$name/Mothdex.sh
  check "no second folder" absent /mnt/mmc/ROMS/Ports
  check "state records it" file_has /mnt/mmc/MUOS/application/Mothdex/.mothdex-install.json "/mnt/mmc/ROMS/$name/Mothdex.sh"
  inst --uninstall
  check "uninstall removes it" absent /mnt/mmc/ROMS/$name/Mothdex.sh
done

# muOS: detection and the launcher on each card; 7: the exec bit.
MUOS_BIN=/mnt/mmc/MUOS/application/Mothdex
for card in mmc sdcard; do
  reset_ports "muos-$card"
  fs_muos mmc "$card"
  port=/mnt/$card/ROMS/Ports/Mothdex.sh
  inst --version v1.3.0
  check "exit 0" rc_is 0
  check "profile muos" out_has "profile: muos"
  check "binaries on SD1" test -x $MUOS_BIN/mothdex-gui
  check "launcher on $card is executable" test -x "$port"
  check "launcher runs the GUI" text_is "$("$port")" "gui "
  check "state records it" file_has $MUOS_BIN/.mothdex-install.json "\"launcher\": \"$port\""
  check "muos does not refresh" absent "$FAKE_LOG.refresh"
  inst --uninstall
  check "uninstall removes it" absent "$port"
done
reset_ports muos-card-added-after-install
fs_muos mmc
inst --version v1.3.0
check "launcher on SD1" test -x /mnt/mmc/ROMS/Ports/Mothdex.sh
mkdir -p /mnt/sdcard/ROMS
inst --uninstall
check "the launcher on the other card goes too" absent /mnt/mmc/ROMS/Ports/Mothdex.sh
reset_ports muos-reinstall-after-sd2
fs_muos mmc
inst --version v1.3.0
check "launcher on SD1" test -x /mnt/mmc/ROMS/Ports/Mothdex.sh
mkdir -p /mnt/sdcard/ROMS
inst --no-launcher --version v1.3.0
check "--no-launcher leaves the old one" test -x /mnt/mmc/ROMS/Ports/Mothdex.sh
inst --version v1.3.0
check "launcher moves to SD2" test -x /mnt/sdcard/ROMS/Ports/Mothdex.sh
check "the SD1 launcher is removed" absent /mnt/mmc/ROMS/Ports/Mothdex.sh
check "removal reported" out_has "Removed /mnt/mmc/ROMS/Ports/Mothdex.sh"
check "state records SD2" file_has $MUOS_BIN/.mothdex-install.json '"launcher": "/mnt/sdcard/ROMS/Ports/Mothdex.sh"'
for kind in unmarked link; do
  reset_ports "muos-other-card-$kind"
  fs_muos mmc sdcard
  mkdir -p /mnt/mmc/ROMS/Ports
  old=/mnt/mmc/ROMS/Ports/Mothdex.sh
  if [ $kind = unmarked ]; then
    echo 'echo mine' >$old
  else
    printf '# mothdex-launcher v3\n' >/tmp/ports-victim
    ln -s /tmp/ports-victim $old
  fi
  before=$(ls -ld $old)
  inst --version v1.3.0
  check "new launcher written" test -x /mnt/sdcard/ROMS/Ports/Mothdex.sh
  check "$kind file on the other card kept" text_is "$(ls -ld $old)" "$before"
done

# A card mounted noexec: busybox as root answers -x from the mode bits, so the mount options decide.
for options in rw,noexec rw,relatime; do
  reset_ports "muos-mount-$options"
  fs_muos mmc sdcard
  printf '%s\n' "20 1 179:1 / / rw,noexec - ext4 /dev/root rw" "50 20 179:3 / /mnt/sdcard $options - exfat /dev/mmcblk1p1 rw" >$MOUNTS
  FAKE_MOUNTINFO=$MOUNTS
  export FAKE_MOUNTINFO
  inst --version v1.3.0
  check "exit 0" rc_is 0
  if [ $options = rw,noexec ]; then
    check "noexec card: no launcher" absent /mnt/sdcard/ROMS/Ports/Mothdex.sh
    check "noexec card: warned" out_has "cannot be made executable"
    check "noexec card: not recorded" file_has $MUOS_BIN/.mothdex-install.json '"launcher": ""'
  else
    check "the card's own options count, not the root's" test -x /mnt/sdcard/ROMS/Ports/Mothdex.sh
  fi
done

reset_ports muos-no-exec-bit
fs_muos mmc
FAKE_NOEXEC_LAUNCHER=1
export FAKE_NOEXEC_LAUNCHER
inst --version v1.3.0
check "exit 0" rc_is 0
check "launcher removed" absent /mnt/mmc/ROMS/Ports/Mothdex.sh
check "warned" out_has "cannot be made executable"
check "not recorded" file_has $MUOS_BIN/.mothdex-install.json '"launcher": ""'
check "no temporary file" no_temp /mnt/mmc/ROMS/Ports

reset_ports ports-cleanup
