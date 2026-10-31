package uploads

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	"github.com/ericbutera/move/internal/activities"
	activityfiles "github.com/ericbutera/move/internal/activities/files"
	"github.com/google/uuid"
)

const MaxActivityUploadSize int64 = 50_000_000 - 1

// ValidateActivityUpload accepts one supported activity smaller than 50 MB.
func ValidateActivityUpload(filename string, size int64) error {
	if size <= 0 || size > MaxActivityUploadSize {
		return ErrActivityUpload
	}

	switch strings.ToLower(filepath.Ext(filename)) {
	case ".fit", ".tcx", ".gpx":
		return nil
	default:
		return ErrActivityUpload
	}
}

// UploadActivity accepts one complete request. It does not expose transfer offsets or resume.
func (service *Service) UploadActivity(
	ctx context.Context, ownerID uuid.UUID, filename string, data []byte,
) (activities.Command, error) {
	if ownerID == uuid.Nil {
		return activities.Command{}, activities.ErrNotFound
	}

	if err := ValidateActivityUpload(filename, int64(len(data))); err != nil {
		return activities.Command{}, err
	}

	recordedAt, err := activityfiles.ActivityDate(ctx, data)
	if err != nil {
		return activities.Command{}, errors.Join(ErrActivityUpload, err)
	}

	activityFile := activities.NewActivityFile(ownerID, uploadFilename(filename), data, recordedAt)

	activityFile, err = service.files.Put(ctx, activityFile, data)
	if err != nil {
		return activities.Command{}, err
	}

	return service.start(ctx, activityFile)
}

func uploadFilename(filename string) string {
	filename = filepath.Base(filename)
	if filename == "." || filename == "" {
		return "upload"
	}

	return filename
}
