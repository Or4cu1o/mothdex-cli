# Writes into a folder trusted only by an exception (profiles.md section 4; sourced by cases.sh after rocknix-muos.sh,
# whose helpers it uses). Links and pipes planted at names that can be guessed are neither written through, chmodded,
# executed nor removed. The filesystem type is stubbed: the NTFS family holds links and shows every folder as 0777.

BATO_BIN=/userdata/system/bin
BATO_PORTS=/userdata/roms/ports
RECAL_BIN=/recalbox/share/system/bin
VICTIM=/tmp/ex-victim
GUESSED=".mothdex-exec-test .mothdex.new .mothdex-gui.new .mothdex-licenses.new .Mothdex.sh"

reset_share() {
  reset_ports "$1"
  rm -rf "$VICTIM" /tmp/ex-dir /opt/ex-bin
}
make_ex_victim() { # file or dir
  if [ "$1" = dir ]; then mkdir "$VICTIM"; else echo precious >"$VICTIM"; fi
  chmod 0700 "$VICTIM"
}
ex_victim_unchanged() { # label, file or dir
  check "$1: victim mode unchanged" mode_is "$VICTIM" 700
  if [ "$2" = dir ]; then
    check "$1: nothing written into the folder" test -z "$(ls -A "$VICTIM")"
  else
    check "$1: victim content unchanged" text_is "$(cat "$VICTIM")" precious
  fi
}
share() { # folder... : each one 0777
  for d in "$@"; do
    mkdir -p "$d"
    chmod 0777 "$d"
  done
}
regular() { [ -f "$1" ] && [ ! -L "$1" ]; }
# No chmod at all on a path of the shares: the mode comes from the mount, and a chmod by path could be redirected.
no_chmod_on_shares() { ! grep -Eq ' /(userdata|recalbox|storage|mnt)/' "$FAKE_LOG.chmod" 2>/dev/null; }
cli_executable() { [ -x $BATO_BIN/mothdex ]; }
both_executable() { [ -x "$1/mothdex" ] && [ -x "$1/mothdex-gui" ]; }

# Plants "<name>.<pid of the installer>" for every guessable name in each folder (exec keeps the pid), then installs.
# shellcheck disable=SC2034  # RC is read by rc_is (cases.sh)
planted_inst() { # kind (link, dirlink, fifo), folders, install.sh arguments...
  kind=$1
  dirs=$2
  shift 2
  for real in /usr/bin/timeout /bin/timeout; do
    if [ -x "$real" ]; then break; fi
  done
  : >"$FAKE_LOG.chmod" # only the installer's own calls count
  # shellcheck disable=SC2016  # expanded by the inner shell
  "$real" 60 sh -c 'kind=$1 dirs=$2 names=$3 victim=$4; shift 4
    for d in $dirs; do for n in $names; do
      if [ "$kind" = fifo ]; then mkfifo "$d/$n.$$"; else ln -s "$victim" "$d/$n.$$"; fi
    done; done
    exec sh "$@"' sh "$kind" "$dirs" "$GUESSED" "$VICTIM" "$REPO/install.sh" "$@" >"$OUT" 2>&1
  RC=$?
}
planted_left() { # folder, count: the planted names are all still there
  [ "$(find "$1" -maxdepth 1 \( -type l -o -type p \) -name '.*' | grep -c .)" -eq "$2" ]
}

for fst in ntfs ntfs3 fuseblk exfat; do
  for kind in link dirlink fifo; do
    victim='file'
    if [ $kind = dirlink ]; then victim=dir; fi
    reset_share "batocera-$fst-planted-$kind"
    fs_batocera
    share $BATO_BIN $BATO_PORTS
    make_ex_victim $victim
    FAKE_FSTYPE=$fst
    export FAKE_FSTYPE
    planted_inst "$kind" "$BATO_BIN $BATO_PORTS" --version v1.3.0
    check "exit 0, no hang" rc_is 0
    ex_victim_unchanged "$fst $kind" $victim
    check "CLI is a regular file" regular $BATO_BIN/mothdex
    check "GUI is a regular file" regular $BATO_BIN/mothdex-gui
    check "both executable" both_executable $BATO_BIN
    check "notices installed" regular $BATO_BIN/mothdex-licenses/NotoSans-OFL-1.1.txt
    check "state written" regular $BATO_BIN/.mothdex-install.json
    check "state records the launcher" file_has $BATO_BIN/.mothdex-install.json "\"launcher\": \"$BATO_PORTS/Mothdex.sh\""
    check "launcher is the template" text_is "$(cat $BATO_PORTS/Mothdex.sh)" "$V3_TEMPLATE"
    check "no chmod on the share" no_chmod_on_shares
    check "binaries renamed with mv -T" file_has "$FAKE_LOG.mv" "$BATO_BIN/mothdex-gui"
    check "planted names untouched in bin_dir" planted_left $BATO_BIN 5
    check "planted names untouched in ports" planted_left $BATO_PORTS 5
  done
done
for kind in link fifo; do
  reset_share "recalbox-ntfs3-planted-$kind"
  fs_recalbox
  share $RECAL_BIN
  make_ex_victim file
  FAKE_FSTYPE=ntfs3
  export FAKE_FSTYPE
  planted_inst "$kind" $RECAL_BIN --version v1.3.0
  check "exit 0, no hang" rc_is 0
  ex_victim_unchanged "recalbox $kind" file
  check "CLI and GUI installed" both_executable $RECAL_BIN
  check "no chmod on the share" no_chmod_on_shares
  check "recalbox has no launcher" test -z "$(find /recalbox -name Mothdex.sh)"
  check "planted names untouched" planted_left $RECAL_BIN 5

  reset_share "generic-ntfs3-planted-$kind"
  fs_batocera
  share $BATO_BIN
  make_ex_victim file
  FAKE_FSTYPE=ntfs3
  export FAKE_FSTYPE
  planted_inst "$kind" $BATO_BIN --profile generic --bin-dir $BATO_BIN --version v1.3.0
  check "generic gets no exception" rc_not0
  check "no binary" absent $BATO_BIN/mothdex
  ex_victim_unchanged "generic $kind" file
  check "planted names untouched" planted_left $BATO_BIN 5
done

# Even a link at the very random name (a stubbed source) is refused by the check and the noclobber write.
SUFFIX_X=cccccccccccccccc
for name in .mothdex-exec-test .mothdex.new .mothdex-gui.new .mothdex-licenses.new .mothdex-install.json.new; do
  victim='file'
  if [ $name = .mothdex-licenses.new ]; then victim=dir; fi
  reset_share "batocera-at-the-name-$name"
  fs_batocera
  share $BATO_BIN
  make_ex_victim $victim
  ln -s $VICTIM "$BATO_BIN/$name.$SUFFIX_X"
  FAKE_FSTYPE=ntfs3
  FAKE_SUFFIX=$SUFFIX_X
  export FAKE_FSTYPE FAKE_SUFFIX
  bounded_inst --bin-dir $BATO_BIN --version v1.3.0
  ex_victim_unchanged "$name" $victim
  case $name in
    .mothdex-licenses.new) check "$name: reported" out_has "licence notices not installed" ;;
    .mothdex-install.json.new) check "$name: reported" out_has "mothdex upgrade will not be available" ;;
    *) check "$name: the install stops" rc_not0 ;;
  esac
done
for kind in link fifo; do
  reset_share "batocera-launcher-at-the-name-$kind"
  fs_batocera
  share $BATO_PORTS
  make_ex_victim file
  if [ $kind = link ]; then ln -s $VICTIM $BATO_PORTS/.Mothdex.sh.$SUFFIX_X; else mkfifo $BATO_PORTS/.Mothdex.sh.$SUFFIX_X; fi
  FAKE_FSTYPE=ntfs3
  FAKE_SUFFIX=$SUFFIX_X
  export FAKE_FSTYPE FAKE_SUFFIX
  bounded_inst --version v1.3.0
  check "exit 0, never opened" rc_is 0
  ex_victim_unchanged "launcher $kind" file
  check "no launcher" absent $BATO_PORTS/Mothdex.sh
  check "skip explained" out_has "launcher: skipped"
done

# Without what the procedure needs, the folder is refused with the reason.
for missing in mv random; do
  reset_share "batocera-no-$missing"
  fs_batocera
  share $BATO_BIN
  FAKE_FSTYPE=ntfs3
  export FAKE_FSTYPE
  if [ $missing = mv ]; then
    FAKE_NO_MV_T=1
    export FAKE_NO_MV_T
    why="no working mv -T"
  else
    FAKE_SUFFIX=short
    FAKE_NO_MKTEMP_U=1
    export FAKE_SUFFIX FAKE_NO_MKTEMP_U
    why="no source of random names"
  fi
  inst --bin-dir $BATO_BIN --version v1.3.0
  check "bin_dir refused" rc_not0
  check "says why" out_has "$why"
  check "nothing written" test -z "$(ls -A $BATO_BIN)"
  chmod 0755 $BATO_BIN
  share $BATO_PORTS
  inst --version v1.3.0
  check "only the ports folder is shared: installed" rc_is 0
  check "launcher skipped" absent $BATO_PORTS/Mothdex.sh
  check "says why for the launcher" out_has "$why: launcher skipped"
done

# Folders are not created through a link that others could have planted.
reset_share batocera-link-on-the-way-to-bin
mkdir -p /usr/share/batocera /userdata/roms /tmp/ex-dir
echo 1 >/usr/share/batocera/batocera.version
chmod 0777 /userdata
ln -s /tmp/ex-dir /userdata/system
FAKE_FSTYPE=ntfs3
export FAKE_FSTYPE
inst --version v1.3.0
check "refused" rc_not0
check "says why" out_has "a symbolic link on the way"
check "nothing created behind the link" test -z "$(ls -A /tmp/ex-dir)"
chmod 0755 /userdata
reset_share batocera-link-on-the-way-to-ports
fs_batocera
rm -rf /userdata/roms
mkdir -p /tmp/ex-dir/roms
chmod 0777 /userdata
ln -s /tmp/ex-dir/roms /userdata/roms
FAKE_FSTYPE=ntfs3
export FAKE_FSTYPE
inst --bin-dir /opt/ex-bin --version v1.3.0
check "installed" rc_is 0
check "no folder created behind the link" absent /tmp/ex-dir/roms/ports
check "launcher skipped" out_has "launcher skipped"
chmod 0755 /userdata

# Nothing is executed or chmodded to learn whether an exception folder can run programs: the mount table and the mode a
# new file comes out with say so. With --bin-dir the install is refused with the reason.
for case_name in no-mount-exec noexec-mount; do
  reset_share "batocera-$case_name"
  fs_batocera
  share $BATO_BIN
  FAKE_FSTYPE=exfat
  export FAKE_FSTYPE
  if [ $case_name = no-mount-exec ]; then
    FAKE_NO_MOUNT_EXEC=1
    export FAKE_NO_MOUNT_EXEC
    why="does not make new files executable"
  else
    printf '%s\n' "20 1 179:1 / /userdata rw,noexec - exfat /dev/mmcblk0p2 rw" >"$MOUNTS"
    FAKE_MOUNTINFO=$MOUNTS
    export FAKE_MOUNTINFO
    why="it is mounted noexec"
  fi
  : >"$FAKE_LOG.chmod"
  inst --bin-dir $BATO_BIN --version v1.3.0
  check "refused" rc_not0
  check "says why" out_has "$why"
  check "nothing left" test -z "$(ls -A $BATO_BIN)"
  check "no chmod on the share" no_chmod_on_shares
done
reset_share batocera-noexec-mount-falls-back
fs_batocera
share $BATO_BIN
printf '%s\n' "20 1 179:1 / $BATO_BIN rw,noexec - exfat /dev/mmcblk0p2 rw" >"$MOUNTS"
FAKE_FSTYPE=exfat
FAKE_MOUNTINFO=$MOUNTS
export FAKE_FSTYPE FAKE_MOUNTINFO
inst --no-gui --version v1.3.0
check "default bin_dir mounted noexec: falls back" rc_is 0
check "installed in the fallback" test -x "$HOME/.local/bin/mothdex"
check "says it fell back, as before" out_has "$BATO_BIN cannot run programs (noexec or no permission bits): using $HOME/.local/bin"
check "and why" out_has "it is mounted noexec"
reset_share batocera-no-mount-exec-falls-back
fs_batocera
share $BATO_BIN
FAKE_FSTYPE=exfat
FAKE_NO_MOUNT_EXEC=1
export FAKE_FSTYPE FAKE_NO_MOUNT_EXEC
inst --version v1.3.0
check "default bin_dir without the exec bit: falls back" rc_is 0
check "CLI and GUI in the fallback" test -x "$HOME/.local/bin/mothdex" -a -x "$HOME/.local/bin/mothdex-gui"
check "says it fell back, as before" out_has "$BATO_BIN cannot run programs (noexec or no permission bits): using $HOME/.local/bin"
check "and why" out_has "does not make new files executable"
check "nothing left in the share" test -z "$(ls -A $BATO_BIN)"
for fst in exfat rocknix-exfat; do
  reset_share "no-chmod-$fst"
  if [ $fst = exfat ]; then
    fs_muos mmc
    mkdir -p /mnt/mmc/bin /mnt/mmc/ROMS/Ports
    chmod 0777 /mnt/mmc/bin /mnt/mmc/ROMS/Ports
    : >"$FAKE_LOG.chmod"
    FAKE_FSTYPE=exfat inst --bin-dir /mnt/mmc/bin --version v1.3.0
    port=/mnt/mmc/ROMS/Ports/Mothdex.sh
  else
    fs_rocknix
    share /storage/bin
    : >"$FAKE_LOG.chmod"
    FAKE_FSTYPE=exfat inst --version v1.3.0
    port=$ROC_PORT
  fi
  check "$fst: installed" rc_is 0
  check "$fst: launcher written" test -f "$port"
  check "$fst: no chmod on the share" no_chmod_on_shares
done
reset_share muos-no-mount-exec-launcher
fs_muos mmc
mkdir -p /mnt/mmc/ROMS/Ports
chmod 0777 /mnt/mmc/ROMS/Ports
FAKE_FSTYPE=exfat
FAKE_NO_MOUNT_EXEC=1
export FAKE_FSTYPE FAKE_NO_MOUNT_EXEC
inst --version v1.3.0
check "installed" rc_is 0
check "no launcher without the exec bit" absent /mnt/mmc/ROMS/Ports/Mothdex.sh
check "warned" out_has "cannot be made executable"
check "no temporary file" no_temp /mnt/mmc/ROMS/Ports

# A folder holding a final name is refused before anything is written, so nothing is half installed.
for name in mothdex mothdex-gui; do
  reset_share "batocera-folder-named-$name"
  fs_batocera
  share $BATO_BIN "$BATO_BIN/$name"
  FAKE_FSTYPE=exfat
  export FAKE_FSTYPE
  inst --version v1.3.0
  check "refused" rc_not0
  check "says why" out_has "$BATO_BIN/$name is a folder"
  check "nothing else written" text_is "$(ls -A $BATO_BIN)" "$name"
  check "the folder is left empty" test -z "$(ls -A "$BATO_BIN/$name")"
  check "no launcher" absent $BATO_PORTS/Mothdex.sh
  check "nothing downloaded" no_downloads
done
reset_share batocera-folder-named-gui-without-gui
fs_batocera
share $BATO_BIN $BATO_BIN/mothdex-gui
FAKE_FSTYPE=exfat
export FAKE_FSTYPE
inst --no-gui --version v1.3.0
check "--no-gui does not need that name" rc_is 0
check "CLI installed" cli_executable

# muOS: a Ports folder that is a link is not searched for old launchers.
reset_share muos-linked-ports-folder
fs_muos mmc sdcard
mkdir -p /tmp/ex-dir
printf '# mothdex-launcher v3\n' >/tmp/ex-dir/Mothdex.sh
ln -s /tmp/ex-dir /mnt/mmc/ROMS/Ports
inst --version v1.3.0
check "install keeps what is behind the link" regular /tmp/ex-dir/Mothdex.sh
inst --uninstall
check "uninstall keeps it too" regular /tmp/ex-dir/Mothdex.sh

# Normal folders are written as before: the procedure of the exception is not used.
for system in batocera emuelec generic; do
  reset_share "normal-$system"
  case $system in
    batocera) fs_batocera ;;
    emuelec) fs_emuelec ;;
  esac
  inst --version v1.3.0
  check "exit 0" rc_is 0
  check "no mv -T on a normal folder" absent "$FAKE_LOG.mv"
done

reset_share exception-writes-cleanup
