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

## Phase 4 – Apps
- `catalog/apps.yaml` with about 50 curated apps
- Homebrew detection and bootstrap (with `brew analytics off`), install status, installing several apps at once with progress

## Phase 5 – Distribution → v1.0.0
- `install.sh`, README install section, demo GIF
- Release PR `develop` → `main`; the merge publishes `v1.0.0`
- Switch to the issue-based workflow: tighten the `develop` ruleset (PR + CI required)

## Later
- Profiles (export/import selections), audit report export, Homebrew tap, more languages
- Revert to the exact earlier value for `defaults` settings (from the backup), instead of the catalog's revert command
