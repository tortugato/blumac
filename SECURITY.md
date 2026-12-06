# Security Policy

blumac changes system settings and installs software, so we take security reports seriously.

## Reporting a vulnerability
**Please do not open a public issue.** Report privately through GitHub:
**Security → [Report a vulnerability](../../security/advisories/new)**.

Please include:
- affected version or commit, and your macOS version and hardware (Apple silicon or Intel)
- steps to reproduce and the impact you expect
- a suggested fix, if you have one

We aim to acknowledge reports within **7 days** and to agree on a disclosure date with you.

## In scope
- The installer (`install.sh`) and the release or verification process
- Command injection or privilege escalation through blumac
- Settings that **weaken** security, or revert commands that leave a Mac less secure than before
- Undo snapshots or logs exposing sensitive data

## Supported versions
Only the latest release is supported until 1.0.
