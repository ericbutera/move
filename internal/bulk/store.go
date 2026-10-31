package bulk

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/ericbutera/move/internal/bulk/archive"
	"github.com/tus/tusd/v2/pkg/filestore"
	"github.com/tus/tusd/v2/pkg/handler"
)

// Store owns archive bytes; native activity originals are retained separately by the worker.
type Store struct{ Files filestore.FileStore }

func NewStore(directory string) (*Store, error) {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, err
	}

	files := filestore.New(directory)
	files.DirModePerm, files.FileModePerm = 0o700, 0o600

	return &Store{Files: files}, nil
}

func (store *Store) Info(ctx context.Context, key Key) (handler.FileInfo, error) {
	file, err := store.Files.GetUpload(ctx, key.ID.String())
	if err != nil {
		return handler.FileInfo{}, ErrNotFound
	}

	info, err := file.GetInfo(ctx)
	if err != nil {
		return info, err
	}

	if info.MetaData["owner"] != key.OwnerID.String() {
		return handler.FileInfo{}, ErrNotFound
	}

	return info, nil
}

func (store *Store) Complete(ctx context.Context, key Key) error {
	info, err := store.Info(ctx, key)
	if err != nil {
		return err
	}

	if info.Size <= 0 || info.Size > archive.MaxUploadSize || info.Offset != info.Size {
		return ErrIncomplete
	}

	location := filepath.Join(store.Files.Path, key.ID.String())
	if err = os.Chmod(location, 0o400); err != nil {
		return err
	}

	file, err := os.Open(location)
	if err != nil {
		return err
	}

	return errors.Join(file.Sync(), file.Close())
}
