package uploads

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activities"
	"github.com/google/uuid"
)

var (
	ErrIncomplete     = errors.New("upload must finish before import")
	ErrRunning        = errors.New("processing execution already exists; check its result or retry after it finishes")
	ErrActivityUpload = errors.New("choose a nonempty FIT, TCX or GPX activity smaller than 50 MB")
)

type Submitter interface {
	// Start accepts a retained activity for processing.
	Start(context.Context, activities.Command) error
	Status(context.Context, uuid.UUID, uuid.UUID) (string, error)
}

type ActivityFiles interface {
	Put(context.Context, activities.ActivityFile, []byte) (activities.ActivityFile, error)
	File(context.Context, uuid.UUID, uuid.UUID) (activities.ActivityFile, error)
}

type Service struct {
	repository activities.Repository
	submitter  Submitter
	files      ActivityFiles
}

func NewService(files ActivityFiles, repository activities.Repository, submitter Submitter) *Service {
	return &Service{repository: repository, submitter: submitter, files: files}
}

// Submit starts a new attempt from an user's retained original.
func (service *Service) Submit(ctx context.Context, userID, fileID uuid.UUID) (activities.Command, error) {
	activityFile, err := service.files.File(ctx, userID, fileID)
	if err != nil {
		return activities.Command{}, err
	}

	return service.start(ctx, activityFile)
}

func (service *Service) start(ctx context.Context, activityFile activities.ActivityFile) (activities.Command, error) {
	command := activities.NewCommand(activityFile.UserID, activityFile.ID)

	return command, service.submitter.Start(ctx, command)
}

func (service *Service) Status(ctx context.Context, userID, id uuid.UUID) (activities.Result, error) {
	result, err := service.repository.Result(ctx, userID, id)
	if !errors.Is(err, activities.ErrNotFound) {
		return result, err
	}

	status, err := service.submitter.Status(ctx, userID, id)

	return activities.Result{Status: status, Duplicates: []activities.Duplicate{}}, err
}
