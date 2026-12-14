# blumac

[![Release](https://img.shields.io/github/v/tag/tortugato/blumac?sort=semver&label=release&color=blue)](https://github.com/tortugato/blumac/releases)
[![CI](https://github.com/tortugato/blumac/actions/workflows/ci.yml/badge.svg?branch=develop)](https://github.com/tortugato/blumac/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/tortugato/blumac/develop?logo=go&color=00ADD8)](go.mod)
[![Platform](https://img.shields.io/badge/platform-macOS-black?logo=apple)](docs/SPEC.md)
[![License: MIT](https://img.shields.io/github/license/tortugato/blumac?color=green)](LICENSE)
[![Conventional Commits](https://img.shields.io/badge/Conventional%20Commits-1.0.0-fe5196?logo=conventionalcommits&logoColor=white)](https://www.conventionalcommits.org)

**Blue team for your Mac.** Harden macOS and set up a fresh machine from one terminal UI.

![blumac in dry-run mode: settings checks, the details of one setting, presets, tweaks and apps](docs/demo.gif)

> 🚧 **Preview (0.x).** Works, but expect rough edges. See the [roadmap](docs/ROADMAP.md).

## Install
blumac runs on macOS 26 and 27. It is one universal binary (Apple silicon and Intel) from [GitHub Releases](https://github.com/tortugato/blumac/releases). It is not signed or notarized by Apple yet, so check the download yourself.

> ⚠ **Don't trust any install method 100%.** blumac changes security settings and asks for admin rights. The safest way is to read the source and [build it yourself](#build-from-source). Next best is the verified install below. The quick start trusts the script; without the GitHub CLI it checks only the checksum, which comes from the same place as the download.

**Quick start:** one command downloads the latest release to a temporary folder, verifies it and starts blumac. The folder is deleted when blumac quits.

```sh
sh -c "$(curl -fsSL https://github.com/tortugato/blumac/releases/latest/download/install.sh)"
```

- Checks the SHA-256 checksum; with the [GitHub CLI](https://cli.github.com) logged in, also that GitHub Actions built the archive from this repository. If a check fails, nothing runs.
- Options go after the command: `sh -c "$(curl …)" - --dry-run` only runs the checks, `- --install` keeps blumac in `~/.local/bin`, `- --release 1.0.0` picks a fixed release.
- Read the [script](scripts/install.sh) first: it is short.

**Verified install:** also checks that GitHub Actions built the archive from this repository.

```sh
version=0.1.0
base="https://github.com/tortugato/blumac/releases/download/v$version"
archive="blumac_${version}_darwin_universal.tar.gz"
curl -fL -O "$base/$archive" -O "$base/checksums.txt"
shasum -a 256 -c --ignore-missing checksums.txt
gh attestation verify "$archive" --repo tortugato/blumac
mkdir blumac && tar -xzf "$archive" -C blumac
./blumac/blumac
```

- `shasum` checks that the archive matches the release's checksums.
- `gh attestation verify` (needs the [GitHub CLI](https://cli.github.com)) checks that GitHub Actions built the archive from this repository.
- If you downloaded with a browser, macOS blocks the unsigned binary; remove the quarantine flag first: `xattr -d com.apple.quarantine blumac/blumac`.

### Build from source
Needs Go (version in `go.mod`). Review the code at the release tag, then build:

```sh
git clone --branch v0.1.0 https://github.com/tortugato/blumac.git
cd blumac
go build -ldflags "-X main.version=0.1.0" -o blumac ./cmd/blumac
./blumac
```

## What it will do
- **Settings:** see the live security and privacy status of your Mac. Apply the *Recommended* or *Expert* preset, or choose settings yourself. Every change shows its exact command and can be undone.
- **Tweaks:** tidy up the Dock, Finder and desktop (empty Dock, column view, no desktop icons) and use Touch ID for sudo. Picked by hand, in their own tab.
- **Apps:** install and remove a curated selection of 87 apps through Homebrew, from security tools and private browsers to password managers, messengers and developer tools. Every app shows a privacy score from 1 to 5, built from facts you can check.
- **One command:** a single line in Terminal downloads, verifies and starts blumac.

## Principles
1. **Security > Privacy > Convenience.** Protections such as Gatekeeper, XProtect and SIP stay on, even though they talk to Apple. The few expert settings that trade security for privacy are marked ⚠ and never part of a preset.
2. **Transparent:** every setting shows its commands and links its sources.
3. **Reversible:** every change can be rolled back.

## Development
Requires Go 1.27.5 or newer (see `go.mod`). blumac targets macOS only.

```sh
go run ./cmd/blumac            # start the TUI (click a tab, tab or 1/2/3 to switch; q quit)
go run ./cmd/blumac --dry-run  # run all checks, never change anything
go test ./...                  # tests, including catalog validation
golangci-lint run              # lint (CI uses v2.15.0)
```

Single settings from the command line, e.g. to test a catalog entry (`blumac -h` for all options):

```sh
go run ./cmd/blumac list                       # all settings with their IDs
go run ./cmd/blumac info <id>                  # what the detail view shows, with the current state
go run ./cmd/blumac check <id>...              # exits 1 if one is not applied
go run ./cmd/blumac apply --backup b.json <id> # saves the state before to a new b.json, then applies
go run ./cmd/blumac revert --backup b.json <id>
```

Settings that need admin rights work only in the TUI for now. Without `--backup` nothing is saved, so `revert` can only turn back tweaks; security and privacy settings need the backup from `apply`.

### Settings and Tweaks tabs
Both tabs work the same way; Tweaks starts with nothing selected, and its preset button switches between *None* and *All*.

| Key | Action |
|---|---|
| `↑↓` `←→` (or `hjkl`) | move; `←→` switch columns on wide windows |
| `space` | select or unselect a setting (the selection becomes *Custom*) |
| `p` | next preset: Recommended → Expert → None (Tweaks: None → All) |
| `enter` / `esc` | open / close the detail view with commands, check output and sources |
| `a` / `r` | apply / revert the selection, or the setting under the cursor if nothing is selected |
| `b` | restore from a backup file (`ctrl+o` opens the Finder file dialog) |

Every button and row can also be clicked. Apply asks whether to save a backup first; the backup file is only written if you choose so.

Settings that need admin rights ask once per blumac session: macOS shows the Touch ID dialog, or blumac asks for your password in a dialog of its own. blumac never leaves the screen for it. A small helper (blumac itself, started in a pseudo-terminal it owns) holds the sudo login and runs the admin commands with `sudo -n`; it ends when blumac quits. Nothing is stored and sudo's configuration is not changed.

Safari and Mail settings need Full Disk Access for your terminal (macOS 27+). blumac asks for it at launch or when you change such a setting, opens System Settings for you, and removes the access again when it quits or before Homebrew runs. To clean up after a crash, it keeps only your terminal's bundle ID in `~/Library/Caches/blumac` until the access is removed.

### Apps tab
Lists the apps by category with their install status (✓ installed, ✓ installed without Homebrew, ○ not installed) and privacy score (▰▰▰▰▱). Nothing is selected at the start; the *Recommended* preset picks the security core (LuLu, BlockBlock, OverSight, KnockKnock, KeePassXC, Mullvad Browser) that is not installed yet.

| Key | Action |
|---|---|
| `↑↓` `←→` (or `hjkl`) | move; `←→` switch columns on wide windows |
| `space` | select or unselect an app |
| `p` | next preset: None → Recommended |
| `enter` / `esc` | open / close the detail view with privacy facts, brew commands and links |
| `i` / `u` | install / uninstall the selection, or the app under the cursor if nothing is selected |
| `h` | Get Homebrew, if it is missing |

- **Install** updates Homebrew's package lists once, then installs one app after another. Apps that need admin rights install first, together, so macOS asks only once for Touch ID (or blumac for your password). Everything runs in the background; blumac never leaves the screen.
- **Uninstall** runs `brew uninstall --zap`, which also removes the settings and data the package lists. If some of them are in folders macOS protects, blumac removes the app without `--zap` and leaves those files. blumac then looks in `~/Library` for leftovers named after the app or its bundle ID, shows them, and moves them to the Trash only if you confirm.
- **Get Homebrew** runs Homebrew's official installer, pinned to one commit and checked against its SHA-256, in the terminal, then turns Homebrew's analytics off.
- Only packages from Homebrew's own repositories are used, never third-party taps.

**Privacy score:** every app starts at 1 and gets a point for each of: open source · no telemetry (or only if you agree) · your data stays on your Mac or is end-to-end encrypted · no account needed (or optional or anonymous). The facts come from the makers' privacy policies and docs; see [SPEC §6](docs/SPEC.md#6-apps-catalog).

The catalogs live in [`catalog/`](catalog) and are embedded into the binary. CI checks them on every push.

**Releases** happen automatically when `develop` is merged into `main`. The version comes from the [Conventional Commits](https://www.conventionalcommits.org/) since the last tag (see [SPEC §9](docs/SPEC.md#9-branching--releases)).

## Documentation
- [Project specification](docs/SPEC.md)
- [Roadmap](docs/ROADMAP.md)
- [Contributing](CONTRIBUTING.md) · [Security policy](SECURITY.md) · [Code of Conduct](CODE_OF_CONDUCT.md)

## Credits
- [drduh/macOS-Security-and-Privacy-Guide](https://github.com/drduh/macOS-Security-and-Privacy-Guide), the main source for many settings
- [Chris Titus Tech's WinUtil and linutil](https://github.com/ChrisTitusTech), which inspired the concept
- [Charm](https://charm.sh), for Bubble Tea and Lip Gloss

## License
[MIT](LICENSE)
