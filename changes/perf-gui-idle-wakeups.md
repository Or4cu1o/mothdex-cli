### Changed

- T-134: `mothdex-gui` wakes up much less while idle on Linux handhelds and with video drivers that cannot block
  (cli#125), where SDL2 was polling every millisecond: KMSDRM, offscreen and dummy, and x11 or wayland with a game
  pad open. It now looks for events every 16 ms while in use and every 50 ms after 5 seconds without one, so the
  first press after a pause can wait up to 50 ms. Windows is unchanged.
