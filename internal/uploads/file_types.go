package uploads

import (
	"errors"
	"slices"

	"github.com/ericbutera/move/internal/activity"
)

var ErrUnsupportedFileType = errors.New("choose a supported activity file")

// ManualUploadExtensions defines the allowed file types for single manual uploads.
// The browser's file picker is generated from this same list.
func ManualUploadExtensions() []string {
	return activity.ManualExtensions()
}

// ManualUploadExtension returns only an allowed lowercase suffix, never a basename or path.
func ManualUploadExtension(filename string) (string, error) {
	extension, _ := activity.FileExtension(filename)
	if !slices.Contains(ManualUploadExtensions(), extension) {
		return "", ErrUnsupportedFileType
	}

	return extension, nil
}
