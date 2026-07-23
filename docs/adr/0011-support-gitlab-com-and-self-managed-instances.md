# Support GitLab.com and self-managed instances

The official GitLab adapter supports both GitLab.com and self-managed GitLab instances from version 1. Host and account resolution is delegated to `glab` using its repository remotes and authentication configuration, rather than hardcoding `gitlab.com`; this keeps the adapter aligned with GitLab's native multi-host behavior.
