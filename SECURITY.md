# Security Policy

## Supported Versions

`ga` is pre-1.0. Security fixes target the latest `main`.

## Reporting a Vulnerability

Please report security issues privately rather than opening a public issue.
On GitLab, use the project's **Confidential issue** feature, or contact a
maintainer directly.

Include:

- A description of the issue and its impact
- Steps to reproduce or a proof of concept
- Affected version or commit

We aim to acknowledge reports within a few business days and will coordinate a
fix and disclosure timeline with you.

## Scope notes

`ga` never stores provider credentials and relies on each provider's native CLI
for authentication (ADR-0013/0014). Reports about credential handling across
providers are especially welcome.
