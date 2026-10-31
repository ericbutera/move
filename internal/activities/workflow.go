package activities

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

var (
	ErrMismatchedImport = errors.New("import returned mismatched publication result")
	ErrInvalidCommand   = errors.New("invalid activity import identity")
)

const (
	ExtractMetadataActivity = "recording.extract-metadata"
	SaveActivityName        = "activity.publish-metadata"
)

type Extractor interface {
	ExtractMetadata(context.Context, Source) (Metadata, error)
}

type Processor struct {
	repository Repository
	extractor  Extractor
}

func NewProcessor(repository Repository, extractor Extractor) *Processor {
	return &Processor{repository: repository, extractor: extractor}
}

func (activities *Processor) ExtractMetadata(ctx context.Context, command Command) (Metadata, error) {
	source, err := activities.repository.Source(ctx, command.OwnerID, command.SourceID)
	if err != nil {
		return Metadata{}, err
	}

	metadata, err := activities.extractor.ExtractMetadata(ctx, source)
	if errors.Is(err, ErrInvalidSource) {
		return Metadata{}, temporal.NewNonRetryableApplicationError(
			"Recording has invalid or ambiguous timing/format", "invalid_recording", ErrInvalidSource,
		)
	}

	return metadata, err
}

func (activities *Processor) SaveActivity(ctx context.Context, input SaveActivityInput) (Result, error) {
	if input.Metadata.Start.IsZero() || input.Metadata.End.Before(input.Metadata.Start) {
		return Result{}, ErrInvalidSource
	}

	return activities.repository.SaveActivity(ctx, input.Command, input.Metadata)
}

type SaveActivityInput struct {
	Command  Command
	Metadata Metadata
}

func Register(runner worker.Worker, activities *Processor) {
	runner.RegisterWorkflowWithOptions(Workflow, workflow.RegisterOptions{Name: WorkflowName})
	runner.RegisterActivityWithOptions(activities.ExtractMetadata, activity.RegisterOptions{Name: ExtractMetadataActivity})
	runner.RegisterActivityWithOptions(activities.SaveActivity, activity.RegisterOptions{Name: SaveActivityName})
}

func Workflow(ctx workflow.Context, command Command) (Result, error) {
	expected := NewCommand(command.OwnerID, command.SourceID, command.AllowDuplicates)
	if command.OwnerID == uuid.Nil || command.SourceID == uuid.Nil || command != expected {
		return Result{}, temporal.NewNonRetryableApplicationError(
			"Invalid activity import identity", "invalid_import", ErrInvalidCommand,
		)
	}

	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Minute, ScheduleToCloseTimeout: 24 * time.Hour,
	})

	var metadata Metadata
	if err := workflow.ExecuteActivity(ctx, ExtractMetadataActivity, command).Get(ctx, &metadata); err != nil {
		return Result{}, err
	}

	var result Result

	publication := SaveActivityInput{Command: command, Metadata: metadata}
	if err := workflow.ExecuteActivity(ctx, SaveActivityName, publication).Get(ctx, &result); err != nil {
		return Result{}, err
	}

	if result.Command != command || (result.Status != Imported && result.Status != RejectedDuplicate) {
		return Result{}, ErrMismatchedImport
	}

	return result, nil
}
