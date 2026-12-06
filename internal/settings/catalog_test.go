package settings

import (
	"testing"

	"github.com/tortugato/blumac/catalog"
)

func TestEmbeddedCatalogIsValid(t *testing.T) {
	files, err := catalog.SettingsFiles()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Load(files); err != nil {
		t.Fatal(err)
	}
}
