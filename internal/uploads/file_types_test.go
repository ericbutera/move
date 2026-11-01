package uploads_test

import (
	"errors"
	"testing"

	"github.com/ericbutera/move/internal/uploads"
)

func TestManualUploadExtension(t *testing.T) {
	t.Parallel()

	for _, upload := range []struct{ filename, extension string }{
		{filename: "..\\..\\ride.GPX", extension: ".gpx"},
		{filename: "../../another.gpx", extension: ".gpx"},
		{filename: "ride.fit", extension: ".fit"},
		{filename: "ride.tcx", extension: ".tcx"},
	} {
		extension, err := uploads.ManualUploadExtension(upload.filename)
		if err != nil {
			t.Fatal(err)
		}

		if extension != upload.extension {
			t.Errorf("unexpected extension for %q: %q", upload.filename, extension)
		}
	}

	for _, filename := range []string{"ride.exe", "ride.gpx/../../escape", "ride.gpx\\escape"} {
		_, err := uploads.ManualUploadExtension(filename)
		if !errors.Is(err, uploads.ErrUnsupportedFileType) {
			t.Errorf("expected unsupported file type for %q, got %v", filename, err)
		}
	}
}
