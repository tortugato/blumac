# blumac

[![Release](https://img.shields.io/github/v/tag/tortugato/blumac?sort=semver&label=release&color=blue)](https://github.com/tortugato/blumac/releases)
[![CI](https://github.com/tortugato/blumac/actions/workflows/ci.yml/badge.svg?branch=develop)](https://github.com/tortugato/blumac/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/tortugato/blumac/develop?logo=go&color=00ADD8)](go.mod)
[![Platform](https://img.shields.io/badge/platform-macOS-black?logo=apple)](docs/SPEC.md)
[![License: MIT](https://img.shields.io/github/license/tortugato/blumac?color=green)](LICENSE)
[![Conventional Commits](https://img.shields.io/badge/Conventional%20Commits-1.0.0-fe5196?logo=conventionalcommits&logoColor=white)](https://www.conventionalcommits.org)

**Blue team for your Mac.** Harden macOS and set up a fresh machine from one terminal UI.

> 🚧 **Early development.** Nothing to install yet. See the [roadmap](docs/ROADMAP.md).

## What it will do
- **Settings:** see the live security and privacy status of your Mac. Apply the *Recommended* or *Expert* preset, or choose settings yourself. Every change shows its exact command and can be undone.
- **Tweaks:** tidy up the Dock, Finder and desktop (empty Dock, column view, no desktop icons) and use Touch ID for sudo. Picked by hand, in their own tab.
- **Apps:** install a curated selection of about 50 apps through Homebrew, from security tools and private browsers to password managers and productivity apps.
- **One command:** a single line in Terminal downloads, verifies and starts blumac.

## Principles
1. **Security > Privacy > Convenience.** Protections such as Gatekeeper, XProtect and SIP stay on, even though they talk to Apple. The few expert settings that trade security for privacy are marked ⚠ and never part of a preset.
2. **Transparent:** every setting shows its commands and links its sources.
3. **Reversible:** every change can be rolled back.

## Development
Requires Go 1.27.4 or newer (see `go.mod`). blumac targets macOS only.

```sh
go run ./cmd/blumac            # start the TUI (click a tab, tab or 1/2/3 to switch; q quit)
go run ./cmd/blumac --dry-run  # run all checks, never change anything
go test ./...                  # tests, including catalog validation
golangci-lint run              # lint (CI uses v2.15.0)
```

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
