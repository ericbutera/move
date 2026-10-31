package uploads

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activities"
	"github.com/google/uuid"
)

var (
	ErrRunning        = errors.New("processing execution already exists; check its result or retry after it finishes")
	ErrActivityUpload = errors.New("choose a nonempty FIT, TCX or GPX activity smaller than 50 MB")
)

type Submitter interface {
	// Start accepts a retained activity for processing.
	Start(context.Context, activities.ImportInput) error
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

func NewService(
	files ActivityFiles, repository activities.Repository, submitter Submitter,
) *Service {
	return &Service{repository: repository, submitter: submitter, files: files}
}

// Submit starts a new attempt from a user’s retained original.
func (service *Service) Submit(ctx context.Context, userID, fileID uuid.UUID) (activities.Command, error) {
	activityFile, err := service.files.File(ctx, userID, fileID)
	if err != nil {
		return activities.Command{}, err
	}

	return service.start(ctx, activityFile)
}

func (service *Service) start(ctx context.Context, activityFile activities.ActivityFile) (activities.Command, error) {
	command := activities.NewCommand(activityFile.UserID, activityFile.ID)

	if err := service.repository.CreateImport(ctx, command); err != nil {
		return activities.Command{}, err
	}

	input := activities.ImportInput{Command: command, File: &activityFile}
	if err := service.submitter.Start(ctx, input); err != nil {
		failure := activities.ImportFailure{Command: command, Message: "Processing could not be started; retry the activity."}

		return activities.Command{}, errors.Join(err, service.repository.FailImport(ctx, failure))
	}

	return command, nil
}

func (service *Service) Status(ctx context.Context, userID, id uuid.UUID) (activities.Result, error) {
	result, err := service.repository.Result(ctx, userID, id)
	if err != nil && !errors.Is(err, activities.ErrNotFound) {
		return result, err
	}

	if err == nil && result.Status != activities.Processing {
		return result, nil
	}

	return service.workflowStatus(ctx, userID, id)
}

// Workflow status exposes interrupted submissions/termination without repairing work on GET.
func (service *Service) workflowStatus(ctx context.Context, userID, id uuid.UUID) (activities.Result, error) {
	status, err := service.submitter.Status(ctx, userID, id)

	return activities.Result{Status: status, Duplicates: []activities.Duplicate{}}, err
}
