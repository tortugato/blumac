package settings

import (
	"os/exec"
	"testing"

	"github.com/tortugato/blumac/catalog"
	"github.com/tortugato/blumac/internal/shell"
)

func TestEmbeddedCatalogIsValid(t *testing.T) {
	embeddedSettings(t)
}

// Every catalog script must parse, so a typo fails here and not on a user's Mac.
func TestCatalogScriptsParse(t *testing.T) {
	for _, setting := range embeddedSettings(t) {
		for name, script := range map[string]string{"check": setting.Check.Command, "apply": setting.Apply, "revert": setting.Revert} {
			output, err := exec.Command("/bin/sh", "-n", "-c", shell.Helpers+script).CombinedOutput() // #nosec G204 -- scripts come from the embedded catalog
			if err != nil {
				t.Errorf("%s %s: %v: %s", setting.ID, name, err, output)
			}
		}
	}
}

// embeddedSettings loads and validates the embedded settings catalog.
func embeddedSettings(t *testing.T) []Setting {
	t.Helper()
	files, err := catalog.SettingsFiles()
	if err != nil {
		t.Fatal(err)
	}
	settings, err := Load(files)
	if err != nil {
		t.Fatal(err)
	}
	return settings
}
