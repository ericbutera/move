package uploads

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/ericbutera/move/internal/importer"
	"github.com/google/uuid"
	"github.com/tus/tusd/v2/pkg/filestore"
	"github.com/tus/tusd/v2/pkg/handler"
)

// RecordingStore prepares completed tus originals for the shared native importer.
type RecordingStore struct {
	repository importer.Repository
	fileStore  filestore.FileStore
}

func NewRecordingStore(directory string, repository importer.Repository) *RecordingStore {
	store := filestore.New(directory)
	store.DirModePerm, store.FileModePerm = 0o700, 0o600

	return &RecordingStore{repository: repository, fileStore: store}
}

func (store *RecordingStore) Prepare(ctx context.Context, command importer.Command) (importer.Source, error) {
	info, err := store.info(ctx, command.OwnerID, command.SourceID)
	if err != nil {
		return importer.Source{}, err
	}

	if info.Offset != info.Size || info.Size == 0 {
		return importer.Source{}, ErrIncomplete
	}

	return store.seal(ctx, command.OwnerID, info)
}

func (store *RecordingStore) info(ctx context.Context, ownerID, sourceID uuid.UUID) (handler.FileInfo, error) {
	upload, err := store.fileStore.GetUpload(ctx, sourceID.String())
	if err != nil {
		return handler.FileInfo{}, importer.ErrNotFound
	}

	info, err := upload.GetInfo(ctx)
	if err != nil {
		return info, err
	}

	if info.MetaData["owner"] != ownerID.String() {
		return handler.FileInfo{}, importer.ErrNotFound
	}

	return info, nil
}

func (store *RecordingStore) seal(
	ctx context.Context, ownerID uuid.UUID, info handler.FileInfo,
) (importer.Source, error) {
	sourceID, err := uuid.Parse(info.ID)
	if err != nil {
		return importer.Source{}, err
	}

	existing, lookupErr := store.repository.Source(ctx, ownerID, sourceID)
	if lookupErr == nil {
		return existing, nil
	}

	if !errors.Is(lookupErr, importer.ErrNotFound) {
		return importer.Source{}, lookupErr
	}

	file, err := os.Open(filepath.Join(store.fileStore.Path, info.ID))
	if err != nil {
		return importer.Source{}, err
	}
	defer file.Close()

	hash := sha256.New()

	size, err := io.Copy(hash, file)
	if err != nil {
		return importer.Source{}, err
	}

	if size != info.Size {
		return importer.Source{}, ErrIncomplete
	}

	if err = file.Chmod(0o400); err != nil {
		return importer.Source{}, err
	}

	source := importer.Source{
		ID: sourceID, OwnerID: ownerID, Filename: info.MetaData["filename"],
		SHA256: hex.EncodeToString(hash.Sum(nil)), Size: size,
	}

	return source, store.repository.Retain(ctx, source)
}
