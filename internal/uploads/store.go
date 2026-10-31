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

func (store *ActivityStore) Prepare(ctx context.Context, command activities.Command) (activities.Source, error) {
	info, err := store.info(ctx, command.OwnerID, command.SourceID)
	if err != nil {
		return activities.Source{}, err
	}

	if info.Offset != info.Size || info.Size == 0 {
		return activities.Source{}, ErrIncomplete
	}

	return store.seal(ctx, command.OwnerID, info)
}

func (store *ActivityStore) info(ctx context.Context, ownerID, sourceID uuid.UUID) (handler.FileInfo, error) {
	upload, err := store.fileStore.GetUpload(ctx, sourceID.String())
	if err != nil {
		return handler.FileInfo{}, activities.ErrNotFound
	}

	info, err := upload.GetInfo(ctx)
	if err != nil {
		return info, err
	}

	if info.MetaData["owner"] != ownerID.String() {
		return handler.FileInfo{}, activities.ErrNotFound
	}

	return info, nil
}

func (store *ActivityStore) seal(
	ctx context.Context, ownerID uuid.UUID, info handler.FileInfo,
) (activities.Source, error) {
	sourceID, err := uuid.Parse(info.ID)
	if err != nil {
		return activities.Source{}, err
	}

	existing, lookupErr := store.repository.Source(ctx, ownerID, sourceID)
	if lookupErr == nil {
		return existing, nil
	}

	if !errors.Is(lookupErr, activities.ErrNotFound) {
		return activities.Source{}, lookupErr
	}

	file, err := os.Open(filepath.Join(store.fileStore.Path, info.ID))
	if err != nil {
		return activities.Source{}, err
	}
	defer file.Close()

	hash := sha256.New()

	size, err := io.Copy(hash, file)
	if err != nil {
		return activities.Source{}, err
	}

	if size != info.Size {
		return activities.Source{}, ErrIncomplete
	}

	if err = file.Chmod(0o400); err != nil {
		return activities.Source{}, err
	}

	source := activities.Source{
		ID: sourceID, OwnerID: ownerID, Filename: info.MetaData["filename"],
		SHA256: hex.EncodeToString(hash.Sum(nil)), Size: size,
	}

	return source, store.repository.Retain(ctx, source)
}
