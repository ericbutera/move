package activities

import (
	"bytes"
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

// Put preserves the first locator and filename when the same user uploads identical bytes.
func (store *ActivityFiles) Put(
	ctx context.Context, activityFile activities.ActivityFile, data []byte,
) (activities.ActivityFile, error) {
	return store.PutReader(ctx, activityFile, bytes.NewReader(data))
}

// PutReader verifies streamed bytes before publishing an immutable original.
func (store *ActivityFiles) PutReader(
	ctx context.Context, activityFile activities.ActivityFile, content io.Reader,
) (activities.ActivityFile, error) {
	existing, err := store.repository.ActivityFile(ctx, activityFile.UserID, activityFile.ID)
	if err == nil {
		if existing.SHA256 != activityFile.SHA256 || existing.Size != activityFile.Size {
			return activities.ActivityFile{}, activities.ErrInvalidActivityFile
		}

		return existing, nil
	}

	if !errors.Is(err, activities.ErrNotFound) {
		return activities.ActivityFile{}, err
	}

	err = store.write(ctx, activityFile, content)
	if gcerrors.Code(err) == gcerrors.FailedPrecondition {
		activityFile, err = store.existingObject(ctx, activityFile)
	}

	if err != nil {
		return activities.ActivityFile{}, err
	}

	return activityFile, store.repository.SaveActivityFile(ctx, activityFile)
}

func (store *ActivityFiles) write(ctx context.Context, file activities.ActivityFile, content io.Reader) error {
	writeCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	writer, err := store.bucket.NewWriter(writeCtx, file.ObjectKey, &blob.WriterOptions{
		ContentType: "application/octet-stream", IfNotExist: true,
		Metadata: map[string]string{"filename": file.Filename, "sha256": file.SHA256},
	})
	if err != nil {
		return err
	}

	digest := sha256.New()

	size, err := io.Copy(writer, io.TeeReader(io.LimitReader(content, file.Size+1), digest))
	if err == nil && (size != file.Size || hex.EncodeToString(digest.Sum(nil)) != file.SHA256) {
		err = activities.ErrInvalidActivityFile
	}

	if err != nil {
		cancel()

		return errors.Join(err, writer.Close())
	}

	return writer.Close()
}

func (store *ActivityFiles) existingObject(
	ctx context.Context, activityFile activities.ActivityFile,
) (activities.ActivityFile, error) {
	reader, err := store.bucket.NewReader(ctx, activityFile.ObjectKey, nil)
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

	attributes, err := store.bucket.Attributes(ctx, activityFile.ObjectKey)
	if err != nil {
		return activities.ActivityFile{}, err
	}

	if filename := attributes.Metadata["filename"]; filename != "" {
		activityFile.Filename = filename
	}

	return activityFile, nil
}

func (store *ActivityFiles) ActivityFile(
	ctx context.Context, userID, fileID uuid.UUID,
) (activities.ActivityFile, error) {
	return store.repository.ActivityFile(ctx, userID, fileID)
}
