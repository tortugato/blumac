package catalog

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var idPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Problems collects every validation error of a catalog, so contributors
// see all issues at once instead of fixing them one by one.
type Problems struct {
	errs []error
}

// EntryLabel names an entry in error messages: its ID, or its position if the ID is missing.
func EntryLabel(index int, id string) string {
	if id == "" {
		return fmt.Sprintf("entry #%d", index+1)
	}
	return id
}

// Add records a problem for the given entry.
func (p *Problems) Add(entry, format string, args ...any) {
	p.errs = append(p.errs, fmt.Errorf("%s: %s", entry, fmt.Sprintf(format, args...)))
}

// Require records a problem if value is blank.
func (p *Problems) Require(entry, field, value string) {
	if strings.TrimSpace(value) == "" {
		p.Add(entry, "missing %s", field)
	}
}

// OneOf records a problem if value is not one of allowed.
func (p *Problems) OneOf(entry, field, value string, allowed ...string) {
	if !slices.Contains(allowed, value) {
		p.Add(entry, "%s %q must be one of: %s", field, value, strings.Join(allowed, ", "))
	}
}

// RequireHTTPS records a problem if url is not an https:// link.
func (p *Problems) RequireHTTPS(entry, field, url string) {
	if !strings.HasPrefix(url, "https://") {
		p.Add(entry, "%s %q must be an https:// link", field, url)
	}
}

// CheckIDs records missing, malformed and duplicate IDs.
func (p *Problems) CheckIDs(ids []string) {
	seen := make(map[string]bool, len(ids))
	for i, id := range ids {
		entry := EntryLabel(i, id)
		switch {
		case id == "":
			p.Add(entry, "missing id")
		case !idPattern.MatchString(id):
			p.Add(entry, "id must be a lowercase slug (a-z, 0-9, hyphens)")
		case seen[id]:
			p.Add(entry, "duplicate id")
		}
		seen[id] = true
	}
}

// Err returns all recorded problems joined, or nil if there are none.
func (p *Problems) Err() error {
	return errors.Join(p.errs...)
}
