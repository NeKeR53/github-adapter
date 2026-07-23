# Keep repository provider selection uncommitted

`ga use` stores the Repository Selection in local `.git/config`, while the Global Default lives in user configuration. A committed repository file would improve portability but could cause an untrusted checkout to select and execute a Custom Provider from `PATH`; selection therefore remains an explicit local choice and never travels with repository content.
