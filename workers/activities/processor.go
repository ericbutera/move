package activities

import (
	"context"
	"errors"

	activitymodel "github.com/ericbutera/move/internal/activities"
	"go.temporal.io/sdk/temporal"
)

type Parser interface {
	ParseActivityFile(context.Context, activitymodel.ActivityFile) (activitymodel.ParsedActivity, error)
}

type Processor struct {
	repository activitymodel.Repository
	parser     Parser
}

// NewProcessor connects ActivityFile parsing and Activity persistence for the ProcessActivity workflow.
func NewProcessor(repository activitymodel.Repository, parser Parser) *Processor {
	return &Processor{repository: repository, parser: parser}
}

// ParseActivityFile reads the ActivityFile into a ParsedActivity. Invalid activities are terminal failures;
// retrying unchanged bytes cannot repair their format or timing.
func (processor *Processor) ParseActivityFile(
	ctx context.Context, input activitymodel.ImportInput,
) (activitymodel.ParsedActivity, error) {
	command := input.Command

	activityFile, err := processor.repository.ActivityFile(ctx, command.UserID, command.ActivityFileID)
	if err != nil {
		return activitymodel.ParsedActivity{}, err
	}

	if input.ActivityFile != activityFile {
		return activitymodel.ParsedActivity{}, temporal.NewNonRetryableApplicationError(
			"ActivityFile does not match the saved original",
			activitymodel.InvalidActivityErrorType, activitymodel.ErrInvalidActivityFile,
		)
	}

	parsedActivity, err := processor.parser.ParseActivityFile(ctx, activityFile)
	if errors.Is(err, activitymodel.ErrInvalidActivityFile) {
		return activitymodel.ParsedActivity{}, temporal.NewNonRetryableApplicationError(
			"Activity has invalid or ambiguous timing/format",
			activitymodel.InvalidActivityErrorType, activitymodel.ErrInvalidActivityFile,
		)
	}

	return parsedActivity, err
}

// SaveActivity validates the extracted timing and saves the activity using the shared duplicate rules.
func (processor *Processor) SaveActivity(
	ctx context.Context, input activitymodel.SaveActivityInput,
) (activitymodel.Result, error) {
	if input.ParsedActivity.Start.IsZero() || input.ParsedActivity.End.Before(input.ParsedActivity.Start) {
		return activitymodel.Result{}, activitymodel.ErrInvalidActivityFile
	}

	return processor.repository.SaveActivity(ctx, input.Command, input.ParsedActivity)
}

// FailImport records an exhausted processing failure without changing a committed outcome.
func (processor *Processor) FailImport(ctx context.Context, failure activitymodel.ImportFailure) error {
	return processor.repository.FailImport(ctx, failure)
}
