# Build the CLI in Go

The core and official adapters are implemented as Go executables. Go provides single-binary delivery, straightforward macOS and Windows cross-compilation, direct standard-stream and child-process control, and mature packaging paths without requiring a runtime; these properties fit a CLI shim more closely than optimizing for framework richness.
