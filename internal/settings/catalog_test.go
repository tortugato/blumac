package settings

import (
	"testing"

	"github.com/tortugato/blumac/catalog"
)

func TestEmbeddedCatalogIsValid(t *testing.T) {
	if _, err := Load(catalog.Settings); err != nil {
		t.Fatal(err)
	}
}
