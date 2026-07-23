# Isolate compatibility configuration by provider

GitHub mode delegates `gh config` to the native GitHub CLI, while the GitLab adapter stores its `gh`-compatible local settings under `ga` without reading or mutating GitHub's configuration. GitLab authentication remains owned by `glab`; isolation prevents a compatibility command executed for one provider from changing another provider's behavior or credentials.
