package uploads

import (
	"errors"
	"path"
	"slices"
	"strings"
)

var ErrUnsupportedFileType = errors.New("choose a supported activity file")

// ManualUploadExtensions defines the allowed file types for single manual uploads.
// The browser's file picker is generated from this same list.
func ManualUploadExtensions() []string {
	return []string{".fit", ".gpx", ".tcx"}
}

// ManualUploadExtension returns only an allowed lowercase suffix, never a basename or path.
func ManualUploadExtension(filename string) (string, error) {
	extension := strings.ToLower(path.Ext(filename))
	if !slices.Contains(ManualUploadExtensions(), extension) {
		return "", ErrUnsupportedFileType
	}

	return extension, nil
}
