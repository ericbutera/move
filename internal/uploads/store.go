package uploads

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/ericbutera/move/internal/activities"
	"github.com/google/uuid"
	"github.com/tus/tusd/v2/pkg/filestore"
	"github.com/tus/tusd/v2/pkg/handler"
)

// ActivityStore prepares completed tus originals for the shared native activities.
type ActivityStore struct {
	repository activities.Repository
	fileStore  filestore.FileStore
}

func NewActivityStore(directory string, repository activities.Repository) *ActivityStore {
	store := filestore.New(directory)
	store.DirModePerm, store.FileModePerm = 0o700, 0o600

	return &ActivityStore{repository: repository, fileStore: store}
}

func (store *ActivityStore) Prepare(ctx context.Context, command activities.Command) (activities.ActivityFile, error) {
	info, err := store.info(ctx, command.UserID, command.FileID)
	if err != nil {
		return activities.ActivityFile{}, err
	}

	if info.Offset != info.Size || info.Size == 0 {
		return activities.ActivityFile{}, ErrIncomplete
	}

	return store.seal(ctx, command.UserID, info)
}

func (store *ActivityStore) info(ctx context.Context, userID, fileID uuid.UUID) (handler.FileInfo, error) {
	upload, err := store.fileStore.GetUpload(ctx, fileID.String())
	if err != nil {
		return handler.FileInfo{}, activities.ErrNotFound
	}

	info, err := upload.GetInfo(ctx)
	if err != nil {
		return info, err
	}

	if info.MetaData["user"] != userID.String() {
		return handler.FileInfo{}, activities.ErrNotFound
	}

	return info, nil
}

func (store *ActivityStore) seal(
	ctx context.Context, userID uuid.UUID, info handler.FileInfo,
) (activities.ActivityFile, error) {
	fileID, err := uuid.Parse(info.ID)
	if err != nil {
		return activities.ActivityFile{}, err
	}

	existing, lookupErr := store.repository.File(ctx, userID, fileID)
	if lookupErr == nil {
		return existing, nil
	}

	if !errors.Is(lookupErr, activities.ErrNotFound) {
		return activities.ActivityFile{}, lookupErr
	}

	file, err := os.Open(filepath.Join(store.fileStore.Path, info.ID))
	if err != nil {
		return activities.ActivityFile{}, err
	}
	defer file.Close()

	hash := sha256.New()

	size, err := io.Copy(hash, file)
	if err != nil {
		return activities.ActivityFile{}, err
	}

	if size != info.Size {
		return activities.ActivityFile{}, ErrIncomplete
	}

	if err = file.Chmod(0o400); err != nil {
		return activities.ActivityFile{}, err
	}

	source := activities.ActivityFile{
		ID: fileID, UserID: userID, Filename: info.MetaData["filename"],
		SHA256: hex.EncodeToString(hash.Sum(nil)), Size: size,
	}

	return source, store.repository.Retain(ctx, source)
}
