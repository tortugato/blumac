package apps

import (
	"testing"

	"github.com/tortugato/blumac/catalog"
)

func TestEmbeddedCatalogIsValid(t *testing.T) {
	if _, err := Load(catalog.Apps); err != nil {
		t.Fatal(err)
	}
}
