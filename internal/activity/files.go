package activity

import (
	"path"
	"slices"
	"strings"
)

// MaxFileBytes is the shared limit for a native recording, before parsing.
const MaxFileBytes = 50 * 1024 * 1024

const (
	ExtensionFIT  = ".fit"
	ExtensionGPX  = ".gpx"
	ExtensionTCX  = ".tcx"
	ExtensionJSON = ".json"
	ExtensionCSV  = ".csv"
	ExtensionZIP  = ".zip"
)

// ManualExtensions is the single allowlist exported to the browser file picker.
func ManualExtensions() []string { return []string{ExtensionFIT, ExtensionGPX, ExtensionTCX} }

// FileExtension recognizes native recordings and provider JSON. Archives unwrap
// gzip first; the concrete workflow switch still decides which loader to call.
func FileExtension(filename string) (string, bool) {
	extension := strings.ToLower(path.Ext(filename))

	return extension, extension == ExtensionJSON || slices.Contains(ManualExtensions(), extension)
}
