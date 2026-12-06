# blumac

**Blue team for your Mac.** Harden macOS and set up a fresh machine from one terminal UI.

> 🚧 **Early development.** Nothing to install yet. See the [roadmap](docs/ROADMAP.md).

## What it will do
- **Settings:** see the live security and privacy status of your Mac. Apply the *Recommended* or *Expert* preset, or choose settings yourself. Every change shows its exact command and can be undone.
- **Apps:** install a curated selection of about 50 apps through Homebrew, from security tools and private browsers to password managers and productivity apps.
- **One command:** a single line in Terminal downloads, verifies and starts blumac.

## Principles
1. **Security > Privacy > Convenience.** Protections such as Gatekeeper, XProtect and SIP stay on, even though they talk to Apple.
2. **Transparent:** every setting shows its commands and links its sources.
3. **Reversible:** every change can be rolled back.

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
