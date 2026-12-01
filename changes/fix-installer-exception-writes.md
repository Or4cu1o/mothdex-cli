### Security

- T-140: hardening of `install.sh` on share partitions without file permissions (exFAT, FAT, NTFS): files are written
  there under random temporary names, never overwriting what already holds the name, and renamed into place. On a
  system without a working `mv -T` or `/dev/urandom` such a folder is now refused with the reason. Nothing is
  chmodded there (the mount gives the mode), so a share whose mount does not make files executable is refused too. On muOS, a `Ports`
  folder that is a symbolic link is no longer searched for old launchers.
