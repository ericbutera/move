// Package uploads accepts resumable recordings and reserves their server-side processing.
package uploads

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/importer"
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
	recordings *RecordingStore
	handler    *handler.Handler
}

// Submit is an explicit retry or duplicate-permission action, not the upload handoff.
func (service *Service) Submit(ctx context.Context, input importer.Command) (importer.Command, error) {
	source, err := service.recordings.Prepare(ctx, input)
	if err != nil {
		return importer.Command{}, err
	}

	command := importer.NewCommand(input.OwnerID, source.ID, input.AllowDuplicates)

	return command, service.submitter.Start(ctx, command)
}

func (service *Service) Status(ctx context.Context, command importer.Command) (importer.Result, error) {
	if _, err := service.recordings.info(ctx, command.OwnerID, command.SourceID); err != nil {
		return importer.Result{}, err
	}

	result, err := service.repository.Result(ctx, command)
	if !errors.Is(err, importer.ErrNotFound) {
		return result, err
	}

	status, err := service.submitter.Status(ctx, command)

	return importer.Result{Command: command, Status: status, Duplicates: []importer.Duplicate{}}, err
}
