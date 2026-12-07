package apps

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"time"
)

// The official Homebrew installer, pinned to one commit of github.com/Homebrew/install
// and checked against its SHA-256, so blumac runs exactly the script that was reviewed.
const (
	InstallerCommit = "d17e74230425aaad45f4c5da9c7d563744cb9b80" // 2026-12-02
	installerURL    = "https://raw.githubusercontent.com/Homebrew/install/" + InstallerCommit + "/install.sh"
	installerSHA256 = "1a3e980f037257256f665a6dd3a67091d6f760e62459ea73c1bbd2e454c6530b"
	// maxInstallerSize bounds the download; the script is about 36 KB.
	maxInstallerSize = 1 << 20
	downloadTimeout  = time.Minute
)

// installerWrapper runs the installer ($1) and waits for Return afterwards, so its
// closing notes stay readable before blumac takes the screen back.
const installerWrapper = `/bin/bash -c "$1"; status=$?
printf '\nPress Return to go back to blumac. '
read -r _
exit $status`

// DownloadInstaller fetches the pinned installer and checks its SHA-256.
func DownloadInstaller(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, installerURL, nil)
	if err != nil {
		return "", err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed: %s", response.Status)
	}
	script, err := io.ReadAll(io.LimitReader(response.Body, maxInstallerSize))
	if err != nil {
		return "", err
	}
	return string(script), checkInstaller(script)
}

// checkInstaller makes sure the script is the reviewed one.
func checkInstaller(script []byte) error {
	sum := sha256.Sum256(script)
	if hex.EncodeToString(sum[:]) != installerSHA256 {
		return fmt.Errorf("the installer does not match its SHA-256 checksum, so blumac did not run it")
	}
	return nil
}

// InstallerCommand runs the installer in the terminal, where it asks for the password
// and for confirmation itself. Its environment is minimal, so variables such as
// HOMEBREW_BREW_GIT_REMOTE in the user's shell cannot redirect the download.
func InstallerCommand(script string) *exec.Cmd {
	cmd := exec.Command("/bin/bash", "-c", installerWrapper, "blumac", script) // #nosec G204 -- checked against installerSHA256
	cmd.Env = append([]string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "LANG=en_US.UTF-8", "HOMEBREW_NO_ANALYTICS=1"},
		userEnvironment("HOME", "USER", "LOGNAME", "TMPDIR", "TERM")...)
	return cmd
}
