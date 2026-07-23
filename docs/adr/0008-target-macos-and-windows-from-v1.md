# Target macOS and Windows from v1

Version 1 supports macOS and Windows, with Linux outside the initial product scope. Shim installation and transparent delegation must therefore be designed for both POSIX executable lookup and Windows `.exe`/`PATH` behavior from the start; postponing Windows would allow Unix-only process assumptions to become expensive to remove.
