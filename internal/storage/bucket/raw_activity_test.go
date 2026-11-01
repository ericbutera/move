package bucket_test

import (
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/google/uuid"
	"gocloud.dev/blob"
	"gocloud.dev/blob/fileblob"
)

func TestWriteRawActivity(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()

	storage, err := bucket.OpenLocal(directory)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := storage.Close(); err != nil {
			t.Error(err)
		}
	})

	reader, err := fileblob.OpenBucket(directory, nil)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := reader.Close(); err != nil {
			t.Error(err)
		}
	})

	userID := uuid.MustParse("c26756d4-47ce-440e-bc74-9811f3059ff8")

	const hash = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"

	for _, upload := range []struct{ filename, extension string }{
		{filename: "Morning ride.gpx", extension: ".gpx"},
		{filename: "Renamed ride.gpx", extension: ".gpx"},
		{filename: "Morning ride.fit", extension: ".fit"},
		{filename: "Morning \"Ride\" — Départ.tcx", extension: ".tcx"},
	} {
		activity, err := storage.WriteRawActivity(t.Context(), userID, upload.filename, upload.extension, []byte("abc"))
		if err != nil {
			t.Fatal(err)
		}

		filename := filepath.Join(directory, userID.String(), "ba", hash+upload.extension)

		uri := (&url.URL{Scheme: "file", Path: filename}).String()
		if activity.UserID != userID || activity.SHA256 != hash || activity.RawActivity != uri {
			t.Errorf("unexpected Import for %q: %+v", upload.filename, activity)
		}

		if activity.OriginalFilename != upload.filename {
			t.Errorf("original filename payload lost: %q", activity.OriginalFilename)
		}

		assertFilenameMetadata(t, reader, filepath.Join(userID.String(), "ba", hash+upload.extension), upload.filename)

		data, err := os.ReadFile(filename)
		if err != nil {
			t.Fatal(err)
		}

		if string(data) != "abc" {
			t.Errorf("stored bytes changed: %q", data)
		}
	}
}

func assertFilenameMetadata(t *testing.T, reader *blob.Bucket, key, filename string) {
	t.Helper()

	attributes, err := reader.Attributes(t.Context(), key)
	if err != nil {
		t.Fatal(err)
	}

	if attributes.Metadata["original_filename"] != filename {
		t.Errorf("original filename metadata lost: %+v", attributes.Metadata)
	}

	disposition, parameters, err := mime.ParseMediaType(attributes.ContentDisposition)
	if err != nil {
		t.Fatal(err)
	}

	if disposition != "attachment" || parameters["filename"] != filename {
		t.Errorf("download filename lost: %q", attributes.ContentDisposition)
	}
}
