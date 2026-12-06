// Package catalog embeds the settings and apps catalogs and provides
// strict decoding and shared validation helpers for them.
package catalog

import (
	"bytes"
	_ "embed"

	"go.yaml.in/yaml/v3"
)

// Settings is the raw settings catalog (settings.yaml).
//
//go:embed settings.yaml
var Settings []byte

// Apps is the raw apps catalog (apps.yaml).
//
//go:embed apps.yaml
var Apps []byte

// Decode parses YAML into out and rejects unknown fields, so typos in
// catalog entries fail instead of being silently ignored.
func Decode(data []byte, out any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	return decoder.Decode(out)
}
