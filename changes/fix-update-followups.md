### Fixed

- T-121: Treat cancellation during update checks as canceled, and safely clean stale licence staging folders under the update lock, recovering a valid backup if installed notices are missing.
- T-121: Report invalid versions and channels and unmanaged installs before requiring noninteractive upgrade confirmation; clarify that a missing GUI release leaves the previous version installed.
- T-121: Cover the ownership gate for FAT and exFAT installs.
