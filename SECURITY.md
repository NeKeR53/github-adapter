# Security Policy

## Supported Versions

`ga` is pre-1.0. Security fixes target the latest `main`.

## Reporting a Vulnerability

Please report security issues privately rather than opening a public issue.
Use GitHub's [private vulnerability reporting][pvr] on this repository, or
contact a maintainer directly.

[pvr]: https://docs.github.com/code-security/security-advisories/guidance-on-reporting-and-writing-information-about-vulnerabilities/privately-reporting-a-security-vulnerability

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
