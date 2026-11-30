### Fixed

- T-124: uninstall removes the `.mothdex-update.lock` file that `mothdex upgrade` leaves in the install folder.
- T-124: without a valid install state, a reinstall adopts the shortcut that is provably its own instead of creating
  `mthd` beside it, removes any other default shortcut of its own once the new state is written, and uninstall removes
  them (never a PATH entry).
- T-124: a reinstall that installs the GUI no longer removes notices from a `mothdex-licenses` folder that holds an
  entry the installer did not write: the whole folder stays as it is, with a warning. `--no-gui`, a release the machine
  is not eligible for and uninstall still remove the known notices and keep the other entries, with a warning.
- T-124: when the install state cannot be written, the installers remove the shortcut that run created and keep the
  previous one.
