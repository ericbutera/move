package importer

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/google/uuid"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

var (
	ErrMismatchedPublication = errors.New("import returned mismatched publication result")
	ErrInvalidCommand        = errors.New("invalid activity import identity")
)

const (
	ExtractActivity = "recording.extract-metadata"
	PublishActivity = "activity.publish-metadata"
)

type Extractor interface {
	Extract(context.Context, Source) (Metadata, error)
}

type Activities struct {
	repository Repository
	extractor  Extractor
}

func NewActivities(repository Repository, extractor Extractor) *Activities {
	return &Activities{repository: repository, extractor: extractor}
}

func (activities *Activities) Extract(ctx context.Context, command Command) (Metadata, error) {
	source, err := activities.repository.Source(ctx, command.OwnerID, command.SourceID)
	if err != nil {
		return Metadata{}, err
	}

	metadata, err := activities.extractor.Extract(ctx, source)
	if errors.Is(err, ErrInvalidSource) {
		return Metadata{}, temporal.NewNonRetryableApplicationError(
			"Recording has invalid or ambiguous timing/format", activityimport.InvalidSourceErrorType, ErrInvalidSource,
		)
	}

	return metadata, err
}

func (activities *Activities) Publish(ctx context.Context, input Publication) (Result, error) {
	if input.Metadata.Start.IsZero() || input.Metadata.End.Before(input.Metadata.Start) {
		return Result{}, ErrInvalidSource
	}

	return activities.repository.Publish(ctx, input.Command, input.Metadata)
}

type Publication struct {
	Command  Command
	Metadata Metadata
}

func Register(runner worker.Worker, activities *Activities) {
	runner.RegisterWorkflowWithOptions(Workflow, workflow.RegisterOptions{Name: WorkflowName})
	runner.RegisterActivityWithOptions(activities.Extract, activity.RegisterOptions{Name: ExtractActivity})
	runner.RegisterActivityWithOptions(activities.Publish, activity.RegisterOptions{Name: PublishActivity})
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
	if err := workflow.ExecuteActivity(ctx, ExtractActivity, command).Get(ctx, &metadata); err != nil {
		return Result{}, err
	}

	var result Result

	publication := Publication{Command: command, Metadata: metadata}
	if err := workflow.ExecuteActivity(ctx, PublishActivity, publication).Get(ctx, &result); err != nil {
		return Result{}, err
	}

	if result.Command != command || (result.Status != Imported && result.Status != RejectedDuplicate) {
		return Result{}, ErrMismatchedPublication
	}

	return result, nil
}
