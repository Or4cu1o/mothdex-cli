### Changed

- T-134: `mothdex-gui` wakes up much less while idle where SDL2 was polling every millisecond (cli#125): drivers
  such as KMSDRM, offscreen and dummy, and any driver with a game pad open. It now looks for events every 16 ms
  while in use and every 50 ms after 5 seconds without one, so the first press after a pause can wait up to 50 ms.
