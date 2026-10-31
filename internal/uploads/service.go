// Package uploads accepts resumable recordings and reserves their server-side processing.
package uploads

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activities"
	"github.com/tus/tusd/v2/pkg/handler"
)

var ErrIncomplete = errors.New("upload must finish before import")

type Submitter interface {
	Start(context.Context, activities.Command) error
	Status(context.Context, activities.Command) (string, error)
}

type Service struct {
	repository activities.Repository
	submitter  Submitter
	recordings *ActivityStore
	handler    *handler.Handler
}

// Submit is an explicit retry or duplicate-permission action, not the upload handoff.
func (service *Service) Submit(ctx context.Context, input activities.Command) (activities.Command, error) {
	source, err := service.recordings.Prepare(ctx, input)
	if err != nil {
		return activities.Command{}, err
	}

	command := activities.NewCommand(input.OwnerID, source.ID, input.AllowDuplicates)

	return command, service.submitter.Start(ctx, command)
}

func (service *Service) Status(ctx context.Context, command activities.Command) (activities.Result, error) {
	if _, err := service.recordings.info(ctx, command.OwnerID, command.SourceID); err != nil {
		return activities.Result{}, err
	}

	result, err := service.repository.Result(ctx, command)
	if !errors.Is(err, activities.ErrNotFound) {
		return result, err
	}

	status, err := service.submitter.Status(ctx, command)

	return activities.Result{Command: command, Status: status, Duplicates: []activities.Duplicate{}}, err
}
