package activities

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"

	"github.com/ericbutera/move/internal/activities"
	"github.com/google/uuid"
	"gocloud.dev/blob"
	"gocloud.dev/gcerrors"
)

// ActivityFiles writes immutable activity files once; import stages only read them.
type ActivityFiles struct {
	bucket     *blob.Bucket
	repository activities.Repository
}

func NewActivityFiles(bucket *blob.Bucket, repository activities.Repository) *ActivityFiles {
	return &ActivityFiles{bucket: bucket, repository: repository}
}

// Put preserves the first locator and filename when the same owner uploads identical bytes.
func (store *ActivityFiles) Put(
	ctx context.Context, activityFile activities.ActivityFile, data []byte,
) (activities.ActivityFile, error) {
	existing, err := store.repository.File(ctx, activityFile.OwnerID, activityFile.ID)
	if err == nil {
		if existing.SHA256 != activityFile.SHA256 || existing.Size != activityFile.Size {
			return activities.ActivityFile{}, activities.ErrInvalidActivityFile
		}

		activityFile = existing
	} else if !errors.Is(err, activities.ErrNotFound) {
		return activities.ActivityFile{}, err
	}

	err = store.bucket.WriteAll(ctx, activityFile.Key(), data, &blob.WriterOptions{
		ContentType: "application/octet-stream", IfNotExist: true,
		Metadata: map[string]string{"filename": activityFile.Filename, "sha256": activityFile.SHA256},
	})
	if gcerrors.Code(err) == gcerrors.FailedPrecondition {
		activityFile, err = store.existingObject(ctx, activityFile)
	}

	if err != nil {
		return activities.ActivityFile{}, err
	}

	return activityFile, store.repository.Retain(ctx, activityFile)
}

func (store *ActivityFiles) existingObject(
	ctx context.Context, activityFile activities.ActivityFile,
) (activities.ActivityFile, error) {
	reader, err := store.bucket.NewReader(ctx, activityFile.Key(), nil)
	if err != nil {
		return activities.ActivityFile{}, err
	}
	defer reader.Close()

	digest := sha256.New()

	if _, err = io.Copy(digest, io.LimitReader(reader, activityFile.Size+1)); err != nil {
		return activities.ActivityFile{}, err
	}

	if reader.Size() != activityFile.Size || hex.EncodeToString(digest.Sum(nil)) != activityFile.SHA256 {
		return activities.ActivityFile{}, activities.ErrInvalidActivityFile
	}

	attributes, err := store.bucket.Attributes(ctx, activityFile.Key())
	if err != nil {
		return activities.ActivityFile{}, err
	}

	if filename := attributes.Metadata["filename"]; filename != "" {
		activityFile.Filename = filename
	}

	return activityFile, nil
}

func (store *ActivityFiles) File(ctx context.Context, ownerID, fileID uuid.UUID) (activities.ActivityFile, error) {
	return store.repository.File(ctx, ownerID, fileID)
}

// Prepare preserves the registered Temporal step for old histories; retention now finishes before submission.
func (store *ActivityFiles) Prepare(
	ctx context.Context, command activities.Command,
) (activities.ActivityFile, error) {
	return store.File(ctx, command.OwnerID, command.FileID)
}
