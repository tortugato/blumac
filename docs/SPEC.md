# blumac – Project Specification

> **blumac** = *blue team* + *mac*. The blue team are the defenders in security. A terminal UI to harden and set up a fresh Mac. You start it with one command.

## 1. Goal
One command on a fresh Mac opens a full-screen terminal UI. From there you can:
1. **Harden the system:** review the live status of security and privacy settings, then apply a preset or pick settings one by one. Every change can be undone.
2. **Install apps:** pick from a curated catalog of about 50 Homebrew apps (browsers, security tools, password managers, productivity, …) and install them in one go.

Inspired by Chris Titus's [WinUtil](https://github.com/ChrisTitusTech/winutil) and [linutil](https://github.com/ChrisTitusTech/linutil), and built for macOS.

## 2. Guiding principles
1. **Security > Privacy > Convenience.** A setting must never lower security to gain privacy. Gatekeeper, XProtect, SIP and automatic security updates are only *checked*, never disabled, even though they talk to Apple.
2. **Transparent:** every setting shows its exact check, apply and revert commands, and links a source (Apple docs, drduh guide, CIS benchmark, …).
3. **Reversible:** every change that blumac applies can be undone. Before applying, it records the previous value.
4. **Safe by default:** dry-run mode, a confirmation before applying, and no hidden network calls besides Homebrew and the GitHub release download.
5. **Data-driven:** settings and apps live in YAML catalogs. Contributors add entries there without touching Go code.

## 3. Tech stack
| Area | Choice |
|---|---|
| Language | Go (latest stable) |
| Terminal UI | [Bubble Tea](https://github.com/charmbracelet/bubbletea), Bubbles, Lip Gloss |
| Catalogs | YAML embedded in the program with `go:embed` |
| Tests / lint | `go test`, `golangci-lint` |
| Release | GoReleaser in GitHub Actions on every merge into `main`: universal macOS build (arm64 + amd64), SHA-256 checksums, GitHub build provenance records. Version from Conventional Commits ([svu](https://github.com/caarlos0/svu)) |
| Install | `install.sh` (short, readable POSIX sh) attached to every release |

## 4. Architecture
```mermaid
flowchart LR
    user(["User"]) -->|"one-line install (curl, sh)"| installer["install.sh"]
    installer -->|"download + verify checksum"| binary["blumac binary"]
    binary --> tui["TUI: Bubble Tea"]
    tui --> settingsPane["Settings screen"]
    tui --> appsPane["Apps screen"]
    settingsPane --> engine["Settings engine"]
    appsPane --> brew["Homebrew adapter"]
    engine --> catalogSettings[("settings.yaml")]
    brew --> catalogApps[("apps.yaml")]
    engine --> undo[("Undo store: ~/.local/state/blumac")]
    engine --> privilege["Privilege helper: one sudo prompt + keep-alive"]
```

Planned layout:
```
cmd/blumac/            entry point
internal/tui/          Bubble Tea models (one file per screen)
internal/settings/     loading, status checks, matchers, apply/revert
internal/apps/         Homebrew adapter (detect, install, uninstall)
internal/privilege/    sudo session handling
internal/undo/         snapshot persistence
catalog/settings.yaml  settings catalog
catalog/apps.yaml      apps catalog
scripts/install.sh     one-line installer
```

## 5. Settings catalog
Each entry:
```yaml
- id: firewall-enable                # stable slug, never renamed
  title: Enable Application Firewall
  description: …
  domain: security                   # security | privacy | preference
  tier: recommended                  # recommended | expert | check-only
  security_impact: raises            # raises | neutral  (lowers is rejected by CI)
  group: Network & Remote Access
  requires_admin: true
  macos: { min: "14.0" }             # optional version range
  check:  { command: "…", match: { type: equals, value: "1" } }
  apply:  "…"
  revert: "…"                        # required unless tier = check-only
  references: ["https://github.com/drduh/macOS-Security-and-Privacy-Guide#firewall"]
```
- **Presets:** *Recommended* = every `tier: recommended`. *Expert* = Recommended plus `tier: expert`. *Custom* = your own selection.
- **check-only** entries (Gatekeeper, SIP, XProtect, FileVault status, …) are reported and never changed automatically.
- CI checks the catalog: unique IDs, required fields, a `revert` where needed, and no `security_impact: lowers`.

### Seed content
This catalog builds on 47 settings from the author's earlier private prototype (sources: drduh guide, Apple docs). They've been reviewed against principle 1:
- **Moves to `expert` with a warning:** *Disable Location Services globally*. It also breaks **Find My Mac**, which is a security feature.
- **Moves to `domain: preference`:** Finder tweaks (hidden files, extensions, auto-empty trash, reopen windows).
- **New `check-only` entries:** Gatekeeper, SIP, XProtect / background security updates, FileVault.
- **New candidates:** firewall stealth mode, Lockdown Mode (expert, manual), a reminder to use a standard (non-admin) account.

## 6. Apps catalog
About 50 apps in roughly 10 categories: Browsers, Security & Monitoring, Passwords, VPN & Network, Messaging, Mail & Calendar, Notes & Productivity, Developer, Utilities, Media.
```yaml
- id: lulu
  name: LuLu
  cask: lulu                         # or: formula: …
  category: Security & Monitoring
  recommended: true
  description: Free, open-source outbound firewall by Objective-See.
  privacy_note: No telemetry.
  homepage: https://objective-see.org/products/lulu.html
```
The Apps screen shows install status, lets you pick several apps and install them in one Homebrew run, and offers to install Homebrew itself if it's missing.

## 7. Distribution & trust
- `curl -fsSL https://github.com/tortugato/blumac/releases/latest/download/install.sh | sh`
- `install.sh` detects the architecture, downloads the release binary, verifies its SHA-256 checksum, puts it in `~/.local/bin` (no sudo) and starts it.
- Alternatives: a Homebrew tap (later), or manual download plus `gh attestation verify`.
- macOS (2026+) warns when you paste commands into Terminal. That's expected; the docs explain what the script does.

## 8. Project privacy rules (maintainers)
- Only the handle `tortugato` and GitHub noreply addresses appear in commits and files.
- Builds run only in CI with `-trimpath`. No Apple Developer ID signing (its certificate shows a legal name) and no custom domain.
- Screenshots and recordings never show shell prompts, hostnames or usernames.

## 9. Branching & releases
**Until v1.0 (bootstrap):** maintainers commit directly to `develop`, bundling related work into larger, meaningful commits. There's no issue tracking and there are no feature branches. `develop` is protected only against force pushes and deletion. v1.0 ships when the maintainers are happy with it: `develop` → PR into `main`. The merge publishes `v1.0.0` automatically.

**From v1.0 on (issue-based):**
- Every change starts from an issue → branch `feature/*`, `fix/*` or `docs/*` → PR into `develop` (squash merge, CI must pass).
- `develop` → PR into `main` for a release (merge commit). The release workflow then picks the version from the Conventional Commits since the last tag (`fix` → patch, `feat` → minor, `!` / `BREAKING CHANGE` → major), creates the `vX.Y.Z` tag, builds and publishes. Without `fix`, `feat` or breaking commits there's no release.

**Always:** `main` only changes through PRs. `v*` tags can only be created by maintainers and by the release workflow (through a deploy key). `develop` is the default branch, so contributor PRs target it automatically.
