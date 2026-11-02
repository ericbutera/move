package bucket_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/google/uuid"
)

func TestRawReferenceValidation(t *testing.T) {
	t.Parallel()

	storage, err := bucket.OpenLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := storage.Close(); err != nil {
			t.Error(err)
		}
	})

	source, err := storage.WriteRawActivity(t.Context(), uuid.New(), "ride.fit", ".fit", []byte("original"))
	if err != nil {
		t.Fatal(err)
	}

	source.SHA256 = strings.Repeat("0", 64)
	if _, err := storage.ReadRawActivity(t.Context(), source); !errors.Is(err, activity.ErrInvalidRecording) {
		t.Fatal("wrong source hash accepted")
	}

	source.RawActivity += "/../../outside"
	if _, err := storage.ReadRawActivity(t.Context(), source); !errors.Is(err, activity.ErrInvalidReference) {
		t.Fatal("path traversal accepted")
	}
}
