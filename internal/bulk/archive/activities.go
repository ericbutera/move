package archive

import (
	"path"
	"strings"
)

// ActivityFile identifies native activity files within Garmin's uploaded-files layout.
func ActivityFile(name string) bool {
	name = strings.TrimSuffix(strings.ToLower(name), ".gz")
	switch path.Ext(name) {
	case ".fit", ".tcx", ".gpx":
		return true
	default:
		return false
	}
}
