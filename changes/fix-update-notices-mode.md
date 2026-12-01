### Security

- T-141: hardened the file writes of `mothdex upgrade`. Notices are written with their final mode: any mode is applied
  through the open file, never by path, and no mode is changed on file systems without permission bits. Writes and
  moves stay inside the install folder.
