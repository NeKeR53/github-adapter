# Never reinterpret credentials across providers

GitHub mode passes `GH_TOKEN` and `GITHUB_TOKEN` to the native `gh`, while the official GitLab adapter relies on `glab`, `GITLAB_TOKEN`, or `GLAB_TOKEN` and never reuses GitHub credentials as GitLab credentials. Custom adapters receive the inherited environment under the user's trust; provider-specific token separation prevents accidental credential disclosure to a different hosting service.
