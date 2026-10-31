package activities

import (
	"context"
	"errors"

	activitymodel "github.com/ericbutera/move/internal/activities"
	"go.temporal.io/sdk/temporal"
)

type Extractor interface {
	ExtractMetadata(context.Context, activitymodel.ActivityFile) (activitymodel.Metadata, error)
}

type Processor struct {
	repository activitymodel.Repository
	extractor  Extractor
}

// NewProcessor connects activity extraction and persistence for the ProcessActivity workflow.
func NewProcessor(repository activitymodel.Repository, extractor Extractor) *Processor {
	return &Processor{repository: repository, extractor: extractor}
}

// ExtractMetadata reads the retained activity and extracts its metadata. Invalid activities are terminal failures;
// retrying unchanged bytes cannot repair their format or timing.
func (processor *Processor) ExtractMetadata(
	ctx context.Context, input activitymodel.ImportInput,
) (activitymodel.Metadata, error) {
	command := input.Command

	activityFile, err := processor.repository.File(ctx, command.UserID, command.FileID)
	if err != nil {
		return activitymodel.Metadata{}, err
	}

	if input.File != nil && *input.File != activityFile {
		return activitymodel.Metadata{}, temporal.NewNonRetryableApplicationError(
			"Activity file reference does not match the retained original",
			activitymodel.InvalidActivityErrorType, activitymodel.ErrInvalidActivityFile,
		)
	}

	metadata, err := processor.extractor.ExtractMetadata(ctx, activityFile)
	if errors.Is(err, activitymodel.ErrInvalidActivityFile) {
		return activitymodel.Metadata{}, temporal.NewNonRetryableApplicationError(
			"Activity has invalid or ambiguous timing/format",
			activitymodel.InvalidActivityErrorType, activitymodel.ErrInvalidActivityFile,
		)
	}

	return metadata, err
}

// SaveActivity validates the extracted timing and saves the activity using the shared duplicate rules.
func (processor *Processor) SaveActivity(
	ctx context.Context, input activitymodel.SaveActivityInput,
) (activitymodel.Result, error) {
	if input.Metadata.Start.IsZero() || input.Metadata.End.Before(input.Metadata.Start) {
		return activitymodel.Result{}, activitymodel.ErrInvalidActivityFile
	}

	return processor.repository.SaveActivity(ctx, input.Command, input.Metadata)
}

// FailImport records an exhausted processing failure without changing a committed outcome.
func (processor *Processor) FailImport(ctx context.Context, failure activitymodel.ImportFailure) error {
	return processor.repository.FailImport(ctx, failure)
}
