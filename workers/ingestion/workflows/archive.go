package workflows

import (
	"errors"
	"strconv"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	BulkUploadWorkflow    = "upload.bulk"
	ArchiveReportActivity = "archive.record-batch"
	ArchiveProgressQuery  = "archive.progress"
	maxArchiveErrors      = 20
)

// ImportArchive settles one bounded batch before continuing with only its next cursor and counts.
// The published extraction supplies stable ordering; every original uses the shared ActivityImport DAG.
func ImportArchive(ctx workflow.Context, source activity.Import, workspace activity.ArchiveWorkspace,
	cursor activity.ArchiveCursor, provider activity.Provider, readActivity string,
) (activity.ArchiveResult, error) {
	if err := validateArchiveCursor(source, workspace, cursor, provider); err != nil {
		return activity.ArchiveResult{}, archivePayloadError(err)
	}

	cursor.Result.Provider = provider
	if err := workflow.SetQueryHandler(ctx, ArchiveProgressQuery, func() (activity.ArchiveResult, error) {
		return cursor.Result, nil
	}); err != nil {
		return cursor.Result, err
	}

	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 5 * time.Minute, HeartbeatTimeout: 30 * time.Second, WaitForCancellation: true,
	})

	var batch activity.ArchiveBatch

	reading := workflow.ExecuteActivity(ctx, readActivity, source, workspace, cursor.Position)
	if err := reading.Get(ctx, &batch); err != nil {
		return cursor.Result, err
	}

	if err := validateArchiveBatch(source, cursor.Position, batch); err != nil {
		return cursor.Result, archivePayloadError(err)
	}

	cursor.Result.Total += len(batch.Entries)

	cursor.Result.Skipped += batch.Skipped
	if cursor.Result.Total > archive.MaxActivities || cursor.Result.Skipped > archive.MaxEntries {
		return cursor.Result, archivePayloadError(archive.Invalid("too many archive records"))
	}

	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 5 * time.Minute})

	items, err := importArchiveBatch(ctx, batch.Entries, &cursor.Result)
	if err != nil {
		return cursor.Result, err
	}

	if err := recordArchiveBatch(ctx, source, &cursor.Result, items); err != nil {
		return cursor.Result, err
	}

	cursor.Position = batch.Next
	if err := activity.ValidateArchivePayload([]any{source, workspace, cursor}); err != nil {
		return activity.ArchiveResult{}, archivePayloadError(err)
	}

	if !batch.Done {
		return cursor.Result, workflow.NewContinueAsNewError(ctx,
			workflow.GetInfo(ctx).WorkflowType.Name, source, workspace, cursor)
	}

	return finishArchiveResult(cursor.Result)
}

func validateArchiveCursor(source activity.Import, workspace activity.ArchiveWorkspace,
	cursor activity.ArchiveCursor, provider activity.Provider,
) error {
	if err := activity.ValidateArchivePayload([]any{source, workspace, cursor}); err != nil {
		return err
	}

	if err := archive.ValidatePosition(cursor.Position); err != nil {
		return err
	}

	result := cursor.Result
	if result.Total < 0 || result.Total > archive.MaxActivities || result.Processed < 0 || result.Failed < 0 ||
		result.Processed+result.Failed != result.Total || result.Skipped < 0 || result.Skipped > archive.MaxEntries ||
		len(result.Errors) > maxArchiveErrors || (result.Provider != "" && result.Provider != provider) {
		return archive.Invalid("invalid settled archive counts")
	}

	return nil
}

func validateArchiveBatch(source activity.Import, position activity.ArchivePosition,
	batch activity.ArchiveBatch,
) error {
	if err := activity.ValidateArchivePayload(batch); err != nil {
		return err
	}

	if err := archive.ValidatePosition(batch.Next); err != nil {
		return err
	}

	if len(batch.Entries) > archive.BatchSize || batch.Skipped < 0 ||
		len(batch.Entries)+batch.Skipped > archive.BatchSize || batch.Next.Members < position.Members ||
		batch.Next.Part < position.Part ||
		(!batch.Done && batch.Next.Part == position.Part && batch.Next.Index <= position.Index) {
		return archive.Invalid("invalid archive batch progress")
	}

	return validateArchiveEntries(source, position, batch.Entries)
}

func validateArchiveEntries(source activity.Import, position activity.ArchivePosition,
	entries []activity.ArchiveEntry,
) error {
	last := position.Members + position.Index - 1
	for _, entry := range entries {
		if entry.Index <= last || (entry.Source == nil) == (entry.Error == "") ||
			(entry.Source != nil && entry.Source.UserID != source.UserID) {
			return archive.Invalid("invalid archive batch entry")
		}

		last = entry.Index
	}

	return nil
}

func importArchiveBatch(ctx workflow.Context, entries []activity.ArchiveEntry, result *activity.ArchiveResult,
) ([]activity.ArchiveItemResult, error) {
	items := make([]activity.ArchiveItemResult, 0, len(entries))
	for _, entry := range entries {
		item := activity.ArchiveItemResult{
			Index: entry.Index, Filename: entry.Filename, Source: entry.Source, Error: entry.Error,
		}
		if entry.Source != nil && item.Error == "" {
			child := workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{
				WorkflowID:          workflow.GetInfo(ctx).WorkflowExecution.ID + "/activity/" + strconv.Itoa(entry.Index),
				WaitForCancellation: true,
			})

			importing := workflow.ExecuteChildWorkflow(child, ImportWorkflow, activity.Import(*entry.Source))

			err := importing.Get(ctx, &item.RecordingID)
			if temporal.IsCanceledError(err) || ctx.Err() != nil {
				return nil, err
			}

			if err != nil {
				item.Error = archiveFailure(err)
			}
		}

		if item.Error != "" {
			result.Failed++
			if len(result.Errors) < maxArchiveErrors {
				result.Errors = append(result.Errors, activity.ArchiveError{Filename: item.Filename, Message: item.Error})
			}
		} else {
			result.Processed++
		}

		items = append(items, item)
	}

	return items, nil
}

func archiveFailure(err error) string {
	if applicationError, ok := errors.AsType[*temporal.ApplicationError](err); ok {
		message := applicationError.Message()
		if len(message) > 128 {
			message = message[:128]
		}

		return message
	}

	return "Activity import failed; the original is retained for retry"
}

func recordArchiveBatch(ctx workflow.Context, source activity.Import, result *activity.ArchiveResult,
	items []activity.ArchiveItemResult,
) error {
	if len(items) == 0 {
		return nil
	}

	batch := activity.ArchiveReportBatch{Source: source, Previous: result.Report, Items: items}
	if err := activity.ValidateArchivePayload(batch); err != nil {
		return archivePayloadError(err)
	}

	var reference activity.ObjectReference
	if err := workflow.ExecuteActivity(ctx, ArchiveReportActivity, batch).Get(ctx, &reference); err != nil {
		return err
	}

	result.Report = &reference

	return nil
}

func archivePayloadError(err error) error {
	return temporal.NewNonRetryableApplicationError(err.Error(), "InvalidArchive", nil)
}

func finishArchiveResult(result activity.ArchiveResult) (activity.ArchiveResult, error) {
	if result.Total == 0 {
		return result, archivePayloadError(archive.Invalid("no activity recordings found"))
	}

	// Exactly 2% is allowed. Archive metadata/settings are excluded from this denominator.
	if result.Failed*100 > result.Total*2 {
		return result, temporal.NewNonRetryableApplicationError("More than 2% of activity files could not be imported",
			"ArchiveFailed", nil, result)
	}

	return result, nil
}
