# Separate deterministic CI from live provider tests

Normal CI validates routing, translations, process behavior, and contract fixtures against a fake `glab` executable without network access. Destructive end-to-end coverage runs separately, manually or on a schedule, against dedicated GitLab sandbox resources and never against a user's repository; this preserves deterministic pull-request checks while still testing real provider behavior.
