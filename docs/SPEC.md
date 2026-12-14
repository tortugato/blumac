# blumac – Project Specification

> **blumac** = *blue team* + *mac*. The blue team are the defenders in security. A terminal UI to harden and set up a fresh Mac. You start it with one command.

## 1. Goal
One command on a fresh Mac opens a full-screen terminal UI. From there you can:
1. **Harden the system:** review the live status of security and privacy settings, then apply a preset or pick settings one by one. Every change can be undone.
2. **Install apps:** pick from a curated catalog of about 50 Homebrew apps (browsers, security tools, password managers, productivity, …) and install them in one go.

Inspired by Chris Titus's [WinUtil](https://github.com/ChrisTitusTech/winutil) and [linutil](https://github.com/ChrisTitusTech/linutil), and built for macOS.

## 2. Guiding principles
1. **Security > Privacy > Convenience.** No preset ever lowers security to gain privacy. A few expert settings trade some security for privacy (e.g. Location Services off, which disables Find My Mac): they are marked ⚠, say what you lose, and are only ever selected by hand. Gatekeeper, XProtect, SIP and automatic security updates are only *checked*, never disabled, even though they talk to Apple.
2. **Transparent:** every setting shows its exact check, apply and revert commands, and links a source (Apple docs, drduh guide, CIS benchmark, …).
3. **Reversible:** every change that blumac applies can be undone. Before applying, it records the previous state: in memory for the session, or, if you choose, in a backup file you can restore later. blumac never stores anything on your Mac on its own.
4. **Safe by default:** dry-run mode, a confirmation before applying, and no hidden network calls besides Homebrew and the GitHub release download.
5. **Data-driven:** settings and apps live in YAML catalogs. Contributors add entries there without touching Go code.

## 3. Tech stack
| Area | Choice |
|---|---|
| macOS | 26 and 27 (`settings.TestedMacOS`). The header shows the version; on others it warns *untested*, and everything still works |
| Language | Go (latest stable) |
| Terminal UI | [Bubble Tea](https://github.com/charmbracelet/bubbletea), Bubbles, Lip Gloss |
| Catalogs | YAML embedded in the program with `go:embed` |
| Tests / lint | `go test`, `golangci-lint` |
| Release | GoReleaser in GitHub Actions on every merge into `main`: universal macOS build (arm64 + amd64), SHA-256 checksums, GitHub build provenance records. Version from Conventional Commits ([svu](https://github.com/caarlos0/svu)) |
| Install | `scripts/install.sh` (short, readable POSIX sh) attached to every release and listed in `checksums.txt` |

## 4. Architecture
```mermaid
flowchart LR
    user(["User"]) -->|"one-line install (curl, sh)"| installer["install.sh"]
    installer -->|"download + verify checksum"| binary["blumac binary"]
    binary --> tui["TUI: Bubble Tea"]
    tui --> settingsPane["Settings and Tweaks tabs"]
    tui --> appsPane["Apps screen"]
    settingsPane --> engine["Settings engine"]
    appsPane --> brew["Homebrew adapter"]
    engine --> catalogSettings[("catalog/settings/*.yaml")]
    brew --> catalogApps[("apps.yaml")]
    engine --> undo["Undo journal: in memory, optional JSON backup"]
    engine --> privilege["Admin helper: one sudo login in blumac's pseudo-terminal + keep-alive"]
```

Planned layout:
```
cmd/blumac/            entry point
internal/tui/          Bubble Tea models (one file per screen)
internal/settings/     loading, status checks, matchers, apply/revert
internal/apps/         Homebrew adapter (detect, install, uninstall)
internal/privilege/    admin helper: sudo login, admin commands, keep-alive
internal/pty/          pseudo-terminals for sudo (admin helper, brew)
internal/undo/         undo journal, backup export/import
catalog/settings/      settings catalog, one file per group
catalog/apps.yaml      apps catalog
scripts/install.sh     one-line installer
```

## 5. Settings catalog
The catalog is split into one file per group in `catalog/settings/`. The number prefix sets the order of the groups:
```yaml
# catalog/settings/03-firewall.yaml
group: Firewall
settings:
  - id: firewall-enable                # stable slug, never renamed
    title: Enable Application Firewall
    description: …
    domain: security                   # security | privacy | preference
    tier: recommended                  # recommended | expert | check-only | tweak
    optional: false                    # check-only: true shows a failed check as optional (e.g. Lockdown Mode)
    security_impact: raises            # raises | neutral | lowers (lowers: expert only, with a warning)
    warning: "…"                       # optional: what breaks or what you give up; required for lowers
    requires_admin: true
    requires_full_disk_access: false   # optional: true if the setting lives in an app container (Safari, Mail)
    macos: { min: "14.0" }             # optional version range
    check:
      command: "…"                     # runs as the user
      requires_admin: false            # optional: true only if a normal user can't read the state
      available: "…"                   # optional: exits 0 if this Mac can have the setting (e.g. Touch ID hardware)
      match: { type: equals, value: "1" }  # equals | contains | not_contains | regex
    apply:  "…"
    revert: "…"                        # required unless tier = check-only
    references: ["https://github.com/drduh/macOS-Security-and-Privacy-Guide#firewall"]
```
- **Commands** run with `/bin/sh -e` and a fixed `PATH` of system tools, so tools from Homebrew or GNU coreutils can't change the result. A check that exits with an error counts as *not applied*; the output is trimmed before matching.
- **Checks fail closed:** a check never turns its own failure into the passing value. Where a missing key means the macOS default, it uses `defaults_or FALLBACK read …`, which prints the fallback only when the key or domain does not exist and fails on any other error. A test runs every security check without any tools and expects it not to pass.
- **Shell helpers** available to every script: `defaults_or`, `previous_line N` (line N of `$BLUMAC_PREVIOUS`) and `refuse_link PATH` (fails if PATH is a symlink or hard link, for root writes into folders others can write).
- **Full Disk Access:** settings of sandboxed apps (Safari, Mail) live in their app container, which macOS only opens to a terminal with Full Disk Access. Without it their check shows *Needs Full Disk Access* and never runs, and apply and revert refuse. At launch blumac asks for the permissions that checks need (admin rights, Full Disk Access; *Skip* asks again at the first change that needs them). For the access it opens System Settings › Full Disk Access and waits until it works ("click *Later*", no restart needed). Session only: from the moment blumac opens System Settings, any access the terminal gets is blumac's to remove. It removes it when it quits (also on SIGHUP, SIGTERM, SIGINT) and before Homebrew runs, so no installer script gets it, and checks from a new process that it is gone; if not, Homebrew does not run and blumac says to turn it off by hand. A note with only the terminal's bundle ID in `~/Library/Caches/blumac/full-disk-access` lets the next launch remove access left behind by a killed blumac. Access the terminal had before blumac asked is never touched. The command line only explains how to turn the access on.
- **Not available on this Mac:** a setting outside its `macos` range, or whose `check.available` command fails, is shown but can't be selected and doesn't count towards the totals.
- **Root:** `apply` and `revert` run through `sudo` when `requires_admin` is set. Per-user preferences (`defaults write com.apple.x`) belong in entries without it, otherwise they would change root's preferences.
- **Revert** brings back the state from before the change: `revert` gets the check output recorded before apply (session or backup) in `$BLUMAC_PREVIOUS` and restores it, e.g. each firewall option, each pmset power source, the earlier umask or computer name. A check that accepts several *not applied* states prints enough to restore each. Security and privacy settings are only reverted with such a record; without one (blumac never changed the setting, or the session ended without a backup) Revert leaves them alone and the dialog lists them. Its **Turn off anyway** button (`f`), with a warning, sends them to the macOS default instead, which can be weaker than before (e.g. SSH server or guest login on); the computer name has no default and still refuses. Tweaks without a record go back to the macOS default (`defaults delete`).
- **Backup before applying:** Apply lists the settings it will change and asks whether to back up their current state. *Save and apply* writes a JSON file (default `~/blumac-backup-<date>-<time>.json`, readable only by you, never overwritten) that a later session can import; *Apply without backup* keeps the record in memory for this session only. The file holds setting IDs, times and the earlier check output, never commands.
- **Restore:** *Restore backup* loads such a file (typed path, or the Finder file dialog). The settings in it that are applied now get selected, so *Revert* brings back the state from the backup.
- **Dry run:** `blumac --dry-run` runs every check, but apply and revert only report what they would do.
- **Command line:** `blumac list | info | check | apply | revert <id>...` works on single settings without the TUI, e.g. to test catalog entries. `info` prints what the detail view shows. `apply --backup FILE` first saves the state before to a new FILE (as *Save and apply*), and `revert --backup FILE` loads it; without it nothing is saved. `--dry-run` works as in the TUI. Exit codes: 0 done, 1 a check does not pass or a change failed or is not confirmed, 2 usage. Settings with `requires_admin` are refused for now (no password prompt outside the TUI).
- **Presets:** *Recommended* = every `tier: recommended` setting that is not applied yet. *Expert* = Recommended plus `tier: expert`, except settings that lower security. *None* = nothing. *Custom* = your own selection.
- **Tweaks:** `tier: tweak` entries (Dock, Finder view, desktop, dialogs, Touch ID for sudo) are about looks and comfort, not security. They have their own **Tweaks** tab, start unselected, and no security preset ever selects them; its preset button only switches between *None* and *All*. A tweak that is not applied is never shown as a problem.
- **check-only** entries (Gatekeeper, SIP, XProtect, FileVault status, …) are reported and never changed automatically. Their `title` is the statement when the check passes (*FileVault is on*); `title_not_met` is required and is shown when it fails (*FileVault is off*).
- CI checks the catalog: unique IDs, required fields, a `revert` where needed, and `security_impact: lowers` only on expert settings that have a `warning`.

### Settings screen
- **List:** the checks first (read-only, change them in System Settings), then one panel per group in catalog order, with expert and optional entries below a dashed divider. Two columns from 124 terminal columns on, so the list rarely scrolls. The cursor starts on the first setting that can change.
- **Buttons and keys:** preset (`p`), Apply (`a`), Revert (`r`), Restore backup (`b`). Apply and Revert act on the selection, or on the setting under the cursor if nothing is selected. Every button shows its key and can be clicked.
- **Detail view** (`enter`): description, status, facts (tier, group, impact, admin, macOS range), the check command with its output, the apply and revert commands, and the sources as clickable links.
- **Running changes:** one sudo login when a setting needs admin rights, kept alive for the session; then one setting after another with progress above the footer. Tabs can't be switched until the run is done. The outcome stays there until the next key or click; a dialog lists any failures.
- **Tweaks tab:** the same screen for the `tier: tweak` entries; both tabs share the undo journal and the sudo session.
- **Admin helper:** sudo ties its cached login to the terminal and to the session that logged in, so a fresh pseudo-terminal per command would ask every time. On the first change that needs admin rights (and no sudo login exists yet), blumac starts itself as a helper (hidden first argument `__blumac-admin-helper`) in a pseudo-terminal it owns, as the leader of a new session. The helper runs `sudo -v` there: macOS shows the Touch ID dialog, or sudo asks for the password, and blumac shows the same masked password dialog as the Apps tab and types the answer into sudo's prompt (wrong password: try again; esc or three wrong passwords: nothing is changed). Admin checks, changes and the keep-alive then go to the helper as argv over a private socket pair (never through the terminal); it runs each with `sudo -n --` as its own child, with empty stdin, and returns stdout, stderr and the exit status. A request carries its deadline, so the helper ends a command blumac gave up on. The helper ends when blumac quits (the socket and the terminal close). Without a helper, admin commands run with `sudo -n` in blumac's own terminal as before: they never prompt and fail if there is no login. Nothing is written to disk; no sudoers change, no askpass.

### Seed content
The catalog started from 47 settings of the author's earlier private prototype. Each was reviewed against principle 1, the [drduh guide](https://github.com/drduh/macOS-Security-and-Privacy-Guide), the [NIST macOS Security Compliance Project](https://github.com/usnistgov/macos_security) (`tahoe` rules) and [sunknudsen's archived guides](https://github.com/sunknudsen/guides/tree/main/archive), and its check was tested on macOS 27:
- **Dropped:** disabling automatic updates (lowers security); limiting FileVault to the current user and locking typing data (not reversible); QuickLook cache (unreliable check); Spotlight indexing (little gain); NTP via pool.ntp.org (no security gain); Telnet (removed from macOS); cold boot `pmset` tweaks (Intel only; Apple silicon keeps keys in the Secure Enclave); Bluetooth setup assistant and console login (no current source); Homebrew analytics (moves to the Apps screen).
- **check-only:** FileVault, Gatekeeper, SIP, automatic security updates (incl. XProtect data), password right after sleep, automatic login off.
- **macOS up to date** (check-only, added later): reads `RecommendedUpdates` and `LastSuccessfulDate` from `com.apple.SoftwareUpdate`, the result of macOS's own background check; blumac does not go online. Waiting updates are listed by name; a background check older than 14 days counts as unknown.
- **Expert with a warning:** Bonjour advertisements (break AirPlay and AirPrint), signed-app firewall exceptions (break AirDrop).
- **Lowers security (⚠, expert, never in a preset):** turning off Location Services and staying off the network while asleep (TCP keepalive), because both stop **Find My Mac** from locating, locking or erasing a lost Mac. Power Nap is a separate expert setting, which Find My does not need.
- **`domain: preference`:** Finder tweaks (extensions, hidden files, auto-empty Trash).
- **Tweaks tab** (added later, from the author's nix-darwin config and an earlier "clean look" script): Touch ID for sudo (`/etc/pam.d/sudo_local`, left alone when another tool such as nix-darwin manages it); empty Dock, no recent apps, autohide, minimize into the app icon, scale effect, no launch bounce, fixed Spaces order; Finder column view, status and path bar, full path in the title, search the current folder; no desktop icons or drives; no reopened windows after login, expanded save and print dialogs. Left out: *recent tags off* (no source) and TextEdit in plain text (sandboxed apps keep their preferences in a container that the terminal may only write to with Full Disk Access).
- **New:** firewall stealth mode, wake for network access, generic computer name, CUPS job history, Lockdown Mode, standard account, stored password hint (the last three check-only).
- **Batch 1** (mSCP `tahoe` rules, checks tested on macOS 27): Screen Sharing, File Sharing (SMB) and its guest access, Remote Apple Events, Content Caching, Media Sharing, Apache, UUCP and NFS servers off; AirPlay Receiver off (expert); private home folder; no hot corner that disables the screen saver; automatic macOS and App Store updates and Internet Sharing off (check-only). Left out: firewall logging (`socketfilterfw` has no logging mode on macOS 27), Apple Intelligence, ChatGPT extension and Spotlight suggestions (only a configuration profile sets them reliably), Remote Management and encrypted Time Machine backups (check needs root, revert only by hand), admin rights for System Settings panes (long `authorizationdb` edits, hard to revert).
- **Batch 2** (tested on macOS 27): SSH prefers post-quantum key exchange (check-only), AirDrop off completely (expert), Automatic Visual Look Up in screenshots off (a missing key means off, so revert writes 1), *Improve Siri & Apple Intelligence* off (check-only, 27+: macOS keeps the choice in an opt-in history only it writes; the old `Siri Data Sharing Opt-In Status` keys apply up to 26). Left out: message summaries (Apple Intelligence off on the test Mac), `Siri.agent` (gone on 27), a privacy permissions overview (no `tccutil list` on 27; needs Full Disk Access).
- **Safari & Mail** (27+, need Full Disk Access, tested on 27): warn about fraudulent websites, no automatic opening of "safe" downloads, full website address, Protect Mail Activity (privacy). Mail keeps its three privacy options in one number, `LoadRemoteContent-v2` (bit 8 = Protect off, 4 = Hide IP off, 2 = Block remote content on); apply writes 1, as Mail does, and revert restores the recorded number.

## 6. Apps catalog
87 apps in 12 categories: Browsers, Security & Monitoring, Passwords & 2FA, VPN & Network, Messaging, Mail & Calendar, Notes & Productivity, Developer, AI, Files & Sync, Utilities, Media. Categories appear in the order of their first entry.
```yaml
- id: lulu
  name: LuLu
  cask: lulu                         # or: formula: …
  category: Security & Monitoring
  recommended: true                  # part of the Recommended preset
  description: Free, open-source outbound firewall by Objective-See.
  privacy_note: No telemetry.
  privacy: {open_source: true, telemetry: none, data: local, account: none}
  homepage: https://objective-see.org/products/lulu.html
```
Rules, checked by validation in CI:
- every field except `recommended` is required; exactly one of `cask` or `formula`;
- packages come only from Homebrew's own repositories (homebrew/cask, homebrew/core); a name with `/` (a third-party tap) is rejected;
- every privacy fact is required and must be one of the values below.

### Privacy score
The score runs from 1 to 5: every app starts at 1 (so the lowest score still reads as a score), and each good fact adds 1. The facts are checkable from the maker's privacy policy, docs or source code:

| Fact | Values | Good |
|---|---|---|
| `open_source` | `true`, `false` (a closed app around an open core is `false`) | `true` |
| `telemetry` | `none`, `opt-in`, `default` (on until you turn it off) | `none`, `opt-in` |
| `data` | `none` (keeps no data of yours, e.g. a firewall or no-logs VPN), `local`, `e2ee`, `cloud` (readable by the maker) | all but `cloud` |
| `account` | `none`, `optional`, `anonymous` (a random account number, no e-mail or phone), `required` | all but `required` |

The list shows the score as a bar (▰▰▰▰▱): green from 4, yellow at 3, red below. The detail view lists the facts with ✓ and ✗. It is a privacy score, not a security rating: code quality and past vulnerabilities can't be judged fairly from a catalog.

### Apps screen
- **Status:** one `brew info --json=v2` call for all casks and one for all formulae (about 2 s), in a fixed environment (`env -i`, analytics and auto-update off). Apps found in `/Applications` or `~/Applications` that Homebrew did not install show as *installed without Homebrew* and are left alone.
- **Admin rights:** read from the cask: a `pkg` or `installer` needs sudo to install; `launchctl`, `pkgutil`, `kext`, scripts with `sudo: true`, `delete` (brew always deletes with sudo) and `rmdir` outside the home folder need it to remove. `trash` does not: brew moves files to the Trash without sudo and only warns about any it can't move.
- **Pseudo-terminal:** brew clears any cached sudo login before steps that need admin rights, and sudo asks (Touch ID or password) only on a terminal. So blumac runs every install and uninstall in a pseudo-terminal of its own: sudo asks there, macOS shows the Touch ID dialog, and blumac keeps the screen. If sudo asks for the password instead (Touch ID cancelled or not set up), blumac shows a password dialog and types the answer into sudo's prompt; the password is not stored, and echo is off, so it never appears in the output blumac reads. brew's current output line shows as progress.
- **Install:** `brew update` once, then all apps that need admin rights in one `brew install` (one Touch ID prompt), then the others one after another. One call reports only whether all apps worked, so blumac then asks `brew info` which of them changed.
- **Uninstall:** the app's bundle ID is read first, then `brew uninstall --zap` runs. If the zap reaches a folder macOS protects (e.g. Zoom's in `~/Library/Application Support/CloudDocs`), brew stops with a Full Disk Access error and keeps the cask listed, though the app is gone; blumac then runs `brew uninstall` once more without `--zap` for the casks brew still lists, and the protected files stay. Afterwards blumac lists entries in `~/Library` (Application Support, Caches, Containers, Group Containers, Preferences, Logs, Saved Application State, HTTPStorages, WebKit, LaunchAgents and others) whose name is the bundle ID, starts or ends with it, or is the app's name. A name that is itself the bundle ID of another app on the Mac (asked from Spotlight) is skipped, e.g. `com.brave.Browser.beta` when removing Brave. After you confirm the list, the entries go to the Trash with `/usr/bin/trash`, so they can be put back.
- **Get Homebrew:** downloads the official `install.sh` from github.com/Homebrew/install at a pinned commit, checks its SHA-256 and runs it in the terminal with a minimal environment, then runs `brew analytics off`. A new installer version means updating the commit and checksum in `internal/apps/homebrew.go` after reading the diff.
- **Dry run:** shows what would be installed or removed, including the leftovers, and changes nothing.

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
