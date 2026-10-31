// Package bulk implements archive I/O Activities and the bulk worker runtime.
package bulk

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/bulk/archive"
	"github.com/ericbutera/move/internal/core/observability"
	garmin "github.com/ericbutera/move/internal/integrations/garmin/archive"
	strava "github.com/ericbutera/move/internal/integrations/strava/archive"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
)

type Processor struct {
	repository bulk.Repository
	retention  *Retention
	logger     *slog.Logger
	failures   observability.Counter
}

func NewProcessor(
	repository bulk.Repository, retention *Retention, logger *slog.Logger, metrics observability.Registry,
) *Processor {
	return &Processor{
		repository: repository, retention: retention, logger: logger, failures: metrics.Counter("failures_total"),
	}
}

func (processor *Processor) Begin(ctx context.Context, input bulk.Run) (bulk.Progress, error) {
	return processor.repository.Begin(ctx, input)
}

func (processor *Processor) Page(ctx context.Context, input bulk.Run) (bulk.Page, error) {
	progress, err := processor.repository.Progress(ctx, input.Key)
	if err != nil {
		return bulk.Page{}, err
	}

	if progress.Job.AttemptID != input.AttemptID {
		return bulk.Page{}, bulk.ErrProgress
	}

	items, err := processor.repository.Pending(ctx, input.Key, progress.Job.Next)
	for index := range items {
		items[index].AttemptID = input.AttemptID
	}

	return bulk.Page{Progress: progress, Items: items}, err
}

func (processor *Processor) Save(ctx context.Context, input bulk.Outcome) (bulk.Progress, error) {
	progress, err := processor.repository.SaveOutcome(ctx, input)
	if err == nil && input.Error != "" {
		processor.failures.Add(ctx, 1, observability.Labels{
			"provider": string(progress.Job.Provider), "reason": "invalid_activity",
		})
		processor.logger.WarnContext(ctx, "Bulk activity rejected", "job_id", input.Item.JobID, "item_id", input.Item.ID,
			"workflow_id", activity.GetInfo(ctx).WorkflowExecution.ID, "reason", "invalid_activity")
	}

	return progress, err
}

func (processor *Processor) Finish(ctx context.Context, input bulk.Final) error {
	if err := processor.repository.Finish(ctx, input); err != nil {
		return err
	}

	if input.Status == bulk.Failed {
		processor.failures.Add(ctx, 1, observability.Labels{"provider": "archive", "reason": input.Reason})
		processor.logger.ErrorContext(ctx, "Bulk import stopped", "job_id", input.ID,
			"workflow_id", activity.GetInfo(ctx).WorkflowExecution.ID, "reason", input.Reason)
	}

	return nil
}

func (processor *Processor) ScanGarmin(ctx context.Context, input bulk.Run) (bulk.Progress, error) {
	return processor.scan(ctx, input, bulk.Garmin, garmin.Scan)
}

func (processor *Processor) ScanStrava(ctx context.Context, input bulk.Run) (bulk.Progress, error) {
	return processor.scan(ctx, input, bulk.Strava, strava.Scan)
}

func (processor *Processor) scan(
	ctx context.Context, input bulk.Run, provider bulk.Provider, scan func(context.Context, *archive.BatchWriter) error,
) (bulk.Progress, error) {
	job, err := processor.repository.Job(ctx, input.Key)
	if err != nil {
		return bulk.Progress{}, err
	}

	if job.AttemptID != input.AttemptID {
		return bulk.Progress{}, bulk.ErrProgress
	}

	if job.Provider != provider {
		return bulk.Progress{}, bulk.ErrProvider
	}

	if job.Inventoried {
		return processor.repository.Progress(ctx, input.Key)
	}

	location := filepath.Join(processor.retention.archives, input.ID.String())

	reader, err := archive.Open(location)
	if err != nil {
		return bulk.Progress{}, archiveFailure(err)
	}
	defer reader.Close()

	if err = archive.ValidateMembers(&reader.Reader); err != nil {
		return bulk.Progress{}, archiveFailure(err)
	}

	detected, err := DetectProvider(&reader.Reader)
	if err != nil {
		return bulk.Progress{}, archiveFailure(err)
	}

	if detected != provider {
		return bulk.Progress{}, archiveFailure(archive.ErrArchive)
	}

	writer := archive.NewBatchWriter(archive.Request{Path: location, Resume: job.Scan}, &reader.Reader, string(provider),
		func(batch archive.Batch) error {
			if len(batch.Entries) > 0 {
				if saveErr := processor.repository.SaveInventory(ctx, input, batch); saveErr != nil {
					return saveErr
				}
			}

			activity.RecordHeartbeat(ctx, batch.Next)

			return ctx.Err()
		})
	if err = scan(ctx, writer); err != nil {
		return bulk.Progress{}, archiveFailure(err)
	}

	if _, err = writer.Finish(); err != nil {
		return bulk.Progress{}, archiveFailure(err)
	}

	return processor.repository.InventoryComplete(ctx, input)
}

func (processor *Processor) RetainGarmin(ctx context.Context, item bulk.Item) (activityimport.Command, error) {
	return processor.retention.Retain(ctx, item, bulk.Garmin)
}

func (processor *Processor) RetainStrava(ctx context.Context, item bulk.Item) (activityimport.Command, error) {
	return processor.retention.Retain(ctx, item, bulk.Strava)
}

func archiveFailure(err error) error {
	if errors.Is(err, archive.ErrArchive) {
		return temporal.NewNonRetryableApplicationError(
			"Unsupported, mixed or oversized provider archive", bulk.InvalidArchive, nil,
		)
	}

	return err
}
