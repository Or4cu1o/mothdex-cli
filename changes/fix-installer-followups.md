### Fixed

- T-124: uninstall removes the `.mothdex-update.lock` file that `mothdex upgrade` leaves in the install folder.
- T-124: without a valid install state, a reinstall adopts the shortcut that is provably its own instead of creating
  `mthd` beside it, and uninstall removes it (never a PATH entry).
- T-124: a reinstall no longer removes notices from a `mothdex-licenses` folder that holds an entry the installer did
  not write: the whole folder stays as it is, with a warning.
- T-124: when the install state cannot be written, the installers remove the shortcut that run created and keep the
  previous one.
