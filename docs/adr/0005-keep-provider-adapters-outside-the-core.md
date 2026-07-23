# Keep provider adapters outside the core

The `ga` core owns shim installation, provider selection, configuration, routing, and contract validation, but no GitLab translation. The official `ga-provider-gitlab` adapter is a separate executable implementing the same Compatibility Contract as Custom Providers, preventing privileged provider-specific paths. It ships in the same distribution package as `ga`, while its native `glab` dependency remains external on `PATH`.
