// Package uploads accepts resumable recordings and submits immutable references to Temporal.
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

var ErrIncomplete = errors.New("upload must finish before import")

type Submitter interface {
	Start(context.Context, importer.Command) error
	Status(context.Context, importer.Command) (string, error)
}

type Service struct {
	repository importer.Repository
	submitter  Submitter
	store      filestore.FileStore
	handler    *handler.Handler
}

func (service *Service) Submit(ctx context.Context, input importer.Command) (importer.Command, error) {
	info, err := service.info(ctx, input.OwnerID, input.SourceID)
	if err != nil {
		return importer.Command{}, err
	}

	if info.Offset != info.Size || info.Size == 0 {
		return importer.Command{}, ErrIncomplete
	}

	source, err := service.seal(ctx, input.OwnerID, info)
	if err != nil {
		return importer.Command{}, err
	}

	command := importer.NewCommand(input.OwnerID, source.ID, input.AllowDuplicates)

	return command, service.submitter.Start(ctx, command)
}

func (service *Service) seal(ctx context.Context, ownerID uuid.UUID, info handler.FileInfo) (importer.Source, error) {
	sourceID, err := uuid.Parse(info.ID)
	if err != nil {
		return importer.Source{}, err
	}

	existing, lookupErr := service.repository.Source(ctx, ownerID, sourceID)
	if lookupErr == nil {
		return existing, nil
	}

	if !errors.Is(lookupErr, importer.ErrNotFound) {
		return importer.Source{}, lookupErr
	}

	file, err := os.Open(filepath.Join(service.store.Path, info.ID))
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

	return source, service.repository.Retain(ctx, source)
}

func (service *Service) Status(ctx context.Context, command importer.Command) (importer.Result, error) {
	if _, err := service.repository.Source(ctx, command.OwnerID, command.SourceID); err != nil {
		return importer.Result{}, err
	}

	result, err := service.repository.Result(ctx, command)
	if !errors.Is(err, importer.ErrNotFound) {
		return result, err
	}

	status, err := service.submitter.Status(ctx, command)

	return importer.Result{Command: command, Status: status, Duplicates: []importer.Duplicate{}}, err
}

func (service *Service) List(
	ctx context.Context, ownerID uuid.UUID, cursor importer.Cursor,
) ([]importer.Activity, error) {
	return service.repository.List(ctx, ownerID, cursor)
}
