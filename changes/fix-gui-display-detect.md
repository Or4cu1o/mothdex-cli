### Fixed

- T-123: a `mothdex-gui` that exits 8 no longer reports the code `internal`: it says `sdl_unavailable` or
  `no_display`, with what to do. SDL starting with another driver than `--driver` asked for, and a failure after the
  window and its renderer exist, now exit 1 (`internal`) instead of 8. A driver that SDL cannot start still exits 8
  (`no_display`).
- T-123: `SDL_VIDEO_DRIVER` (the SDL3 name) no longer turns the no-display check off when SDL2 did not read it, so the
  GUI does not run unseen. `SDL_VIDEODRIVER` and `SDL_VIDEO_DRIVER` count when they name the driver SDL chose.
