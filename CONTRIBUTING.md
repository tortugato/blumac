# Contributing to blumac

Thanks for helping make Macs safer! Please read the [project spec](docs/SPEC.md) first, especially the principles.

## Ways to contribute
- **Propose a setting:** open a *Setting proposal* issue. Include the check, apply and revert commands and at least one source.
- **Suggest an app:** open an *App request* issue. Include the Homebrew cask or formula and a note on telemetry.
- **Report a bug:** use the *Bug report* template.
- **Security issues:** never in public issues. See [SECURITY.md](SECURITY.md).
- **Questions and ideas:** use [Discussions](../../discussions).

## Rules for settings
A setting is accepted only if it:
1. **does not lower security** (security > privacy > convenience),
2. has a reliable `check`, an `apply`, and a `revert` (unless it's check-only),
3. is tested on a supported macOS version (state which one in the PR),
4. links a credible source (Apple docs, drduh guide, NIST mSCP, CIS benchmark, vendor docs).

Settings live in `catalog/settings/`, one file per group. Add a new entry to the file of its group; schema and conventions are in [SPEC §5](docs/SPEC.md#5-settings-catalog).

## Rules for apps
- Must be available from Homebrew's own repositories (`cask` or `formula`); no third-party taps.
- Prefer open-source or privacy-respecting apps. Note any telemetry honestly in `privacy_note`.
- Fill in the four `privacy` facts (see [SPEC §6](docs/SPEC.md#privacy-score)) and link the privacy policy or docs you took them from in the PR.

## Workflow
> **Before v1.0:** the codebase is changing fast and maintainers commit directly to `develop`. Ideas and proposals are very welcome as issues or Discussions. Please ask before starting a large PR.

1. Fork the repo and create a branch from `develop`: `feature/<short-name>`, `fix/<short-name>` or `docs/<short-name>`.
2. Use [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:`, `chore:` …). They decide the next version number: `fix` → patch, `feat` → minor, `!` → major.
3. Run the checks locally: `go test ./...` and `golangci-lint run`.
4. Open a PR **into `develop`** (GitHub suggests `main`, the default branch: change the base), fill in the template and make sure CI passes. CI fails PRs into `main`.
5. A maintainer reviews it. PRs are squash-merged.

Releases: `develop` is merged into `main` by a release PR. The merge tags `vX.Y.Z` and publishes the release automatically.

## Your privacy
Your commits are public. To hide your email, enable *Keep my email addresses private* in your GitHub email settings and commit with your `…@users.noreply.github.com` address.

## Code style
- Go: `gofmt` / `goimports`, small functions with one job each, clear English names.
- Keep comments short and useful.
- By contributing, you agree to license your work under the [MIT License](LICENSE) and to follow the [Code of Conduct](CODE_OF_CONDUCT.md).
