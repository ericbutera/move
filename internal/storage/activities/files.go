package activities

import (
	"bytes"
	"context"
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

// PutReader saves the accepted bytes once, restoring a copy removed after a failed import.
func (store *ActivityFiles) PutReader(
	ctx context.Context, activityFile activities.ActivityFile, content io.Reader,
) (activities.ActivityFile, error) {
	existing, err := store.repository.ActivityFile(ctx, activityFile.UserID, activityFile.ID)
	if err == nil {
		if existing.SHA256 != activityFile.SHA256 || existing.Size != activityFile.Size {
			return activities.ActivityFile{}, activities.ErrInvalidActivityFile
		}

		if err := store.restoreObject(ctx, existing, content); err != nil {
			return activities.ActivityFile{}, err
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

	size, err := io.Copy(writer, io.LimitReader(content, file.Size+1))
	if err == nil && size != file.Size {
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
	attributes, err := store.bucket.Attributes(ctx, activityFile.ObjectKey)
	if err != nil {
		return activities.ActivityFile{}, err
	}

	if attributes.Size != activityFile.Size {
		return activities.ActivityFile{}, activities.ErrInvalidActivityFile
	}

	if filename := attributes.Metadata["filename"]; filename != "" {
		activityFile.Filename = filename
	}

	return activityFile, nil
}

func (store *ActivityFiles) ActivityFile(
	ctx context.Context, userID, fileID uuid.UUID,
) (activities.ActivityFile, error) {
	file, err := store.repository.ActivityFile(ctx, userID, fileID)
	if err != nil {
		return activities.ActivityFile{}, err
	}

	exists, err := store.bucket.Exists(ctx, file.ObjectKey)
	if err != nil {
		return activities.ActivityFile{}, err
	}

	if !exists {
		return activities.ActivityFile{}, activities.ErrNotFound
	}

	return file, nil
}

func (store *ActivityFiles) restoreObject(
	ctx context.Context, file activities.ActivityFile, content io.Reader,
) error {
	exists, err := store.bucket.Exists(ctx, file.ObjectKey)
	if err != nil || exists {
		return err
	}

	err = store.write(ctx, file, content)
	if gcerrors.Code(err) == gcerrors.FailedPrecondition {
		return nil
	}

	return err
}
