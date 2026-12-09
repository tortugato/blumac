package settings

import (
	"strconv"
	"strings"
)

// TestedMacOS is the range of macOS versions the catalog is tested on; blumac warns on others.
var TestedMacOS = VersionRange{Min: "26", Max: "27"}

// Supports reports whether the range includes the macOS version (e.g. "27.2.1").
// Bounds are inclusive and as precise as written: max "14" includes 14.6.
// An unknown version ("") is treated as supported.
func (r *VersionRange) Supports(version string) bool {
	if r == nil || version == "" {
		return true
	}
	current := parseVersion(version)
	if r.Min != "" && compareVersions(current, parseVersion(r.Min)) < 0 {
		return false
	}
	if r.Max != "" {
		maximum := parseVersion(r.Max)
		if compareVersions(current[:min(len(current), len(maximum))], maximum) > 0 {
			return false
		}
	}
	return true
}

func parseVersion(version string) []int {
	parts := strings.Split(version, ".")
	numbers := make([]int, len(parts))
	for i, part := range parts {
		numbers[i], _ = strconv.Atoi(part) // the catalog validates the format
	}
	return numbers
}

// compareVersions compares component by component; missing components count as 0.
func compareVersions(a, b []int) int {
	for i := range max(len(a), len(b)) {
		if difference := component(a, i) - component(b, i); difference != 0 {
			return difference
		}
	}
	return 0
}

func component(version []int, i int) int {
	if i < len(version) {
		return version[i]
	}
	return 0
}
