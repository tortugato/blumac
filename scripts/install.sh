#!/bin/sh
# Downloads a blumac release, verifies it and starts it from a temporary folder,
# which is deleted when blumac quits. Nothing stays on the Mac.
#
#   sh -c "$(curl -fsSL https://github.com/tortugato/blumac/releases/latest/download/install.sh)"
#
# Options:
#   --install          keep the binary in ~/.local/bin instead of starting it
#   --release X.Y.Z    a fixed release instead of the latest
#   anything else      passed to blumac, e.g. --dry-run
#
# Checks: the SHA-256 checksum always; with the GitHub CLI (gh) logged in, also
# that GitHub Actions built the archive from this repository.
set -eu

REPOSITORY="tortugato/blumac"
INSTALL_DIRECTORY="$HOME/.local/bin"

fail() {
	echo "blumac install: $*" >&2
	exit 1
}

download() {
	/usr/bin/curl --proto '=https' --tlsv1.2 -fsSL "$@"
}

# The latest release, read from the redirect of /releases/latest.
latest_release() {
	url=$(download -o /dev/null -w '%{url_effective}' "https://github.com/$REPOSITORY/releases/latest")
	echo "${url##*/v}"
}

check_release() {
	echo "$1" | /usr/bin/grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' || fail "not a release number: $1"
}

# Compares the archive with its line in checksums.txt; a missing line fails.
verify_checksum() {
	expected=$(/usr/bin/awk -v name="$1" '$2 == name { print $1 }' checksums.txt)
	[ -n "$expected" ] || fail "$1 is not in checksums.txt"
	actual=$(/usr/bin/shasum -a 256 "$1" | /usr/bin/awk '{ print $1 }')
	[ "$expected" = "$actual" ] || fail "checksum mismatch for $1"
	echo "✓ checksum"
}

verify_provenance() {
	if command -v gh >/dev/null 2>&1 && gh auth status >/dev/null 2>&1; then
		gh attestation verify "$1" --repo "$REPOSITORY" >/dev/null || fail "provenance check failed for $1"
		echo "✓ built by GitHub Actions from $REPOSITORY"
	else
		echo "! provenance not checked: needs the GitHub CLI (gh), logged in"
	fi
}

install_binary() {
	/bin/mkdir -p "$INSTALL_DIRECTORY"
	/usr/bin/install -m 0755 blumac "$INSTALL_DIRECTORY/blumac"
	echo "✓ installed $INSTALL_DIRECTORY/blumac"
	case ":$PATH:" in
	*":$INSTALL_DIRECTORY:"*) ;;
	*) echo "! $INSTALL_DIRECTORY is not in your PATH" ;;
	esac
}

main() {
	[ "$(/usr/bin/uname -s)" = "Darwin" ] || fail "blumac runs on macOS only"

	install=false
	release=""
	while [ $# -gt 0 ]; do
		case "$1" in
		--install) install=true ;;
		--release)
			[ $# -ge 2 ] || fail "--release needs a number, e.g. 1.0.0"
			release="$2"
			shift
			;;
		*) break ;;
		esac
		shift
	done

	[ -n "$release" ] || release=$(latest_release)
	check_release "$release"
	archive="blumac_${release}_darwin_universal.tar.gz"
	base="https://github.com/$REPOSITORY/releases/download/v$release"

	directory=$(/usr/bin/mktemp -d)
	trap '/bin/rm -rf "$directory"' EXIT
	trap 'exit 130' INT TERM
	cd "$directory"

	echo "Downloading blumac $release"
	download -o "$archive" "$base/$archive"
	download -o checksums.txt "$base/checksums.txt"
	verify_checksum "$archive"
	verify_provenance "$archive"
	/usr/bin/tar -xzf "$archive" blumac

	if [ "$install" = true ]; then
		install_binary
	elif [ -t 0 ]; then
		./blumac "$@"
	else
		# Piped into sh: blumac reads the keyboard from the terminal.
		./blumac "$@" </dev/tty
	fi
}

main "$@"
