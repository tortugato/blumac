# Roadmap

Until v1.0, work is committed directly to `develop` in larger commits that each bundle one phase or topic. From v1.0 on, every change starts from an issue and reaches `develop` by pull request (see [SPEC §9](SPEC.md#9-branching--releases)).

## Phase 0 – Repository foundation ✅
- Spec, roadmap, community files (CONTRIBUTING, Code of Conduct, SECURITY, templates)
- Branch rulesets for `main`, `develop` and `v*` tags

## Phase 1 – Skeleton, CI & release pipeline ✅
- Go module, `cmd/blumac`, an empty Bubble Tea app with screen navigation
- CI: `go build`, `go test`, `golangci-lint`, `govulncheck`, catalog validation
- Dependabot (Go modules + GitHub Actions); CI becomes a required check in the rulesets
- Release workflow: every merge into `main` releases automatically (version from Conventional Commits, GoReleaser, universal binary, checksums, build provenance)

## Phase 2 – Settings engine ✅
- Port and review the seed catalog into `catalog/settings/`, one file per group (new schema, see SPEC §5)
- Status checks and matchers, apply, revert, undo journal (in memory, optional JSON backup), dry run
- Settings tab: read-only grouped list with live status (preview of Phase 3)
- Privilege helper: one sudo prompt, kept alive for the session

## Phase 3 – Settings screen ✅
- Grouped list with live status in two columns, presets (Recommended / Expert / None / Custom), detail view with commands, check output and sources
- Apply and revert with progress and an outcome line; before applying, ask whether to save a backup; restore from a backup file (with the Finder file dialog)
- Check titles that follow the state (*FileVault is on* / *off*)
- Tweaks tab: Dock, Finder view, desktop and dialog tweaks and Touch ID for sudo (`tier: tweak`), selected only by hand

## Phase 4 – Apps ✅
- `catalog/apps.yaml` with 87 curated apps in 12 categories, only from Homebrew's own repositories
- Apps tab: install status, presets None / Recommended, detail view with brew commands and links
- Install and uninstall with progress; uninstall with `--zap` and leftovers from `~/Library` moved to the Trash after confirming
- Get Homebrew: official installer pinned to a commit and SHA-256, then `brew analytics off`
- Privacy score 1–5 from four checkable facts per app

## Phase 4.5 – Temporary Full Disk Access ✅
- Safari & Mail group (macOS 27+): fraud warning, no auto-open of downloads, full website address, Protect Mail Activity; entries have `requires_full_disk_access: true`
- At launch blumac asks for the permissions that checks need (admin rights, Full Disk Access), or later when a change needs them; the dialog walks through System Settings step by step
- blumac removes the access when it quits and before Homebrew runs, also when it was turned on after Cancel, and checks that it is gone; a note in `~/Library/Caches/blumac` lets the next launch remove it after a crash. Access the terminal had before blumac asked stays
- Security audit of the change; its leads are fixed
- Later: privacy permissions overview, i.e. apps with access to microphone, camera, photos, Full Disk Access …, and removing the ones you don't want (TCC database readable with Full Disk Access)

## Preview → v0.1.0
- README install section: download, checksum, build provenance (`gh attestation verify`)
- Release workflow: no persisted credentials, deploy key only in the tag step, no Go cache
- First release PR `develop` → `main`; the merge publishes `v0.1.0`

## Command line
- `blumac list`, `info`, `check`, `apply`, `revert` for single settings, e.g. to test catalog entries; `--backup FILE` carries the state before from apply to revert
- Later: admin settings from the command line (sudo password prompt in the terminal)

## Settings batch 1
- 14 settings from the NIST mSCP `tahoe` rules: sharing services off (Screen Sharing, SMB and its guest access, Remote Apple Events, Content Caching, Media Sharing, Apache, UUCP, NFS), AirPlay Receiver off (expert), private home folder, safe hot corners; checks for automatic updates and Internet Sharing

## macOS versions
- Support macOS 26 and 27: the header shows the version and warns on untested ones; the catalog is checked for differences between both
- *macOS is up to date* check from macOS's own background update check (no network)

## Settings batch 2 (macOS 27)
- SSH prefers post-quantum key exchange (check-only), AirDrop off completely (expert), Automatic Visual Look Up in screenshots off
- *Improve Siri & Apple Intelligence* off (check-only on 27, which ignores the old keys); the old setting is limited to macOS 26
- Later: message summaries (need Apple Intelligence on to test); privacy permissions overview (see Phase 4.5)

## Phase 5 – Distribution → v1.0.0
- ✅ `scripts/install.sh`, attached to every release: runs blumac from a temporary folder after checksum and (with `gh`) provenance checks; `--install` keeps it in `~/.local/bin`
- ✅ Demo GIF in the README
- Release PR `develop` → `main`; the merge publishes `v1.0.0`
- ✅ Switch to the issue-based workflow: the `develop` ruleset requires a PR and green CI

## Later
- Startup items overview: launch agents and daemons, login items and other persistence, each with its signer and an optional VirusTotal hash lookup (opt-in, own API key, hashes only); together with the privacy permissions overview (see Phase 4.5)
- Profiles (export/import selections), audit report export, Homebrew tap, more languages
- Revert to the exact earlier value for `defaults` settings (from the backup), instead of the catalog's revert command
- *All* preset in the Settings tab: every setting that is not applied yet (open: whether ⚠ settings that lower security stay hand-picked only)
