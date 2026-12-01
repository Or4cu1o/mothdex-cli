### Added

- T-138: ROCKNIX and muOS profiles and installer support (#115). Both are unconfirmed: built from the systems'
  sources, not tried on a device. On ROCKNIX the installer writes the Port into `/storage/roms/ports`, which the system
  keeps world-writable, only as root and after its checks pass, and warns that whoever can write there can replace it.
- T-138: the profile field `roms.scanned_roots` lists further ROM roots where launcher folders are refused.

### Changed

- T-138: the folders that never receive downloads now include `heroic`, `moonlight`, `mplayer`, `scripts`, `script`,
  `port`, `apps`, `app`, `external` and `external ports`, compared ignoring case, spaces, `-`, `_` and `+`. A
  `profile.folders` override or `-o` into one of them under a ROM root now needs another folder or
  `--allow-executable`. An existing `profile.folders` override that uses one of the newly denied names is skipped with a
  warning.
