// Package catalog embeds the settings and apps catalogs and provides
// strict decoding and shared validation helpers for them.
package catalog

import (
	"bytes"
	"embed"
	"io/fs"

	"go.yaml.in/yaml/v3"
)

// settingsFS holds the settings catalog: one file per group.
//
//go:embed settings/*.yaml
var settingsFS embed.FS

// Apps is the raw apps catalog (apps.yaml).
//
//go:embed apps.yaml
var Apps []byte

// File is one catalog file.
type File struct {
	Name string
	Data []byte
}

// SettingsFiles returns the settings catalog files sorted by name,
// which is the order of the groups.
func SettingsFiles() ([]File, error) {
	return readYAMLFiles(settingsFS, "settings")
}

func readYAMLFiles(fsys fs.FS, dir string) ([]File, error) {
	names, err := fs.Glob(fsys, dir+"/*.yaml") // sorted by name
	if err != nil {
		return nil, err
	}
	files := make([]File, len(names))
	for i, name := range names {
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		files[i] = File{Name: name, Data: data}
	}
	return files, nil
}

// Decode parses YAML into out and rejects unknown fields, so typos in
// catalog entries fail instead of being silently ignored.
func Decode(data []byte, out any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	return decoder.Decode(out)
}
