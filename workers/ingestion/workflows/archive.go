package workflows

import (
	"errors"
	"strconv"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	BulkUploadWorkflow    = "upload.bulk"
	ArchiveBatchActivity  = "archive.read-batch"
	ArchiveReportActivity = "archive.record-batch"
	ArchiveFinishActivity = "archive.finish-report"
	archiveBatchSize      = 50
	maxArchiveErrors      = 20
)

// BulkUpload awaits the provider workflow; its compact result is available to the owner via Temporal.
func BulkUpload(ctx workflow.Context, source activity.Import, archiveWorkflow string) (activity.ArchiveResult, error) {
	if err := activity.ValidateArchivePayload([]any{source, activity.ArchiveCursor{}}); err != nil {
		return activity.ArchiveResult{}, archivePayloadError(err)
	}

	var result activity.ArchiveResult

	cursor := activity.ArchiveCursor{}
	err := workflow.ExecuteChildWorkflow(ctx, archiveWorkflow, source, cursor).Get(ctx, &result)

	return result, err
}

// ExtractActivities imports one bounded page and continues the provider workflow with compact state.
// Native Activity retries handle I/O; per-file invalid inputs do not discard successful activities.
func ExtractActivities(ctx workflow.Context, source activity.Import, cursor activity.ArchiveCursor,
	extractionActivity string,
) (activity.ArchiveResult, error) {
	if err := activity.ValidateArchivePayload([]any{source, cursor}); err != nil {
		return activity.ArchiveResult{}, archivePayloadError(err)
	}

	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Minute, HeartbeatTimeout: 30 * time.Second,
	})
	if cursor.Manifest.URI == "" {
		if err := workflow.ExecuteActivity(ctx, extractionActivity, source).Get(ctx, &cursor.Manifest); err != nil {
			return cursor.Result, err
		}

		cursor.Result.Provider = cursor.Manifest.Provider
		cursor.Result.Total, cursor.Result.Skipped = cursor.Manifest.Total, cursor.Manifest.Skipped
	}

	// These bounded, idempotent steps retry from workflow history; only the long
	// extraction Activity requires a heartbeat timeout and entry checkpoint.
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 5 * time.Minute})

	version := workflow.GetVersion(ctx, "external-archive-report-index", workflow.DefaultVersion, 1)
	if version != workflow.DefaultVersion && len(cursor.Reports) > 0 {
		if err := migrateArchiveReports(ctx, source, &cursor); err != nil {
			return cursor.Result, err
		}
	}

	batch, err := readArchiveBatch(ctx, source, cursor)
	if err != nil {
		return cursor.Result, err
	}

	items, err := importArchivePage(ctx, batch.Entries, &cursor.Result)
	if err != nil {
		return cursor.Result, err
	}

	if err := recordArchivePage(ctx, source, &cursor, items, version); err != nil {
		return cursor.Result, err
	}

	if !batch.Done {
		cursor.Offset = batch.Next

		if err := activity.ValidateArchivePayload([]any{source, cursor}); err != nil {
			return cursor.Result, archivePayloadError(err)
		}

		return cursor.Result, workflow.NewContinueAsNewError(ctx, workflow.GetInfo(ctx).WorkflowType.Name, source, cursor)
	}

	return finishArchiveResult(ctx, source, cursor, version)
}

func importArchivePage(ctx workflow.Context, entries []activity.ArchiveEntry, result *activity.ArchiveResult,
) ([]activity.ArchiveItemResult, error) {
	items := make([]activity.ArchiveItemResult, 0, len(entries))
	for _, entry := range entries {
		item := activity.ArchiveItemResult{
			Index: entry.Index, Filename: entry.Filename, Source: entry.Source, Error: entry.Error,
		}
		if entry.Source != nil && item.Error == "" {
			child := workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{
				WorkflowID: workflow.GetInfo(ctx).WorkflowExecution.ID + "/activity/" + strconv.Itoa(entry.Index),
			})

			importing := workflow.ExecuteChildWorkflow(child, ImportWorkflow, activity.Import(*entry.Source))

			err := importing.Get(ctx, &item.RecordingID)
			if errors.Is(err, workflow.ErrCanceled) {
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
		if len(message) > 512 {
			message = message[:512]
		}

		return message
	}

	return "Activity import failed; the original is retained for retry"
}

func recordArchivePage(ctx workflow.Context, source activity.Import, cursor *activity.ArchiveCursor,
	items []activity.ArchiveItemResult, version workflow.Version,
) error {
	batch := activity.ArchiveReportBatch{Source: source, Items: items}
	if version != workflow.DefaultVersion {
		batch.Version, batch.Previous = 1, cursor.ReportIndex
	}

	if err := activity.ValidateArchivePayload(batch); err != nil {
		return archivePayloadError(err)
	}

	var reference activity.ObjectReference
	if err := workflow.ExecuteActivity(ctx, ArchiveReportActivity, batch).Get(ctx, &reference); err != nil {
		return err
	}

	if version == workflow.DefaultVersion {
		cursor.Reports = append(cursor.Reports, reference)
	} else {
		cursor.ReportIndex = &reference
	}

	return nil
}

func migrateArchiveReports(ctx workflow.Context, source activity.Import, cursor *activity.ArchiveCursor) error {
	if err := activity.ValidateArchivePayload([]any{source, cursor.Reports}); err != nil {
		return archivePayloadError(err)
	}

	var index activity.ObjectReference
	if err := workflow.ExecuteActivity(ctx, ArchiveFinishActivity, source, cursor.Reports).Get(ctx, &index); err != nil {
		return err
	}

	cursor.ReportIndex, cursor.Reports = &index, nil

	return nil
}

func archivePayloadError(err error) error {
	return temporal.NewNonRetryableApplicationError(err.Error(), "InvalidArchive", nil)
}

func readArchiveBatch(ctx workflow.Context, source activity.Import, cursor activity.ArchiveCursor,
) (activity.ArchiveBatch, error) {
	var batch activity.ArchiveBatch

	if err := activity.ValidateArchivePayload([]any{source, cursor.Manifest, cursor.Offset}); err != nil {
		return activity.ArchiveBatch{}, archivePayloadError(err)
	}

	reading := workflow.ExecuteActivity(ctx, ArchiveBatchActivity, source, cursor.Manifest, cursor.Offset)
	if err := reading.Get(ctx, &batch); err != nil {
		return activity.ArchiveBatch{}, err
	}

	if len(batch.Entries) > archiveBatchSize || (!batch.Done && batch.Next <= cursor.Offset) {
		return activity.ArchiveBatch{}, temporal.NewNonRetryableApplicationError(
			"invalid extraction page", "InvalidArchive", nil,
		)
	}

	if err := activity.ValidateArchivePayload(batch); err != nil {
		return activity.ArchiveBatch{}, archivePayloadError(err)
	}

	return batch, nil
}

func finishArchiveResult(ctx workflow.Context, source activity.Import, cursor activity.ArchiveCursor,
	version workflow.Version,
) (activity.ArchiveResult, error) {
	if version == workflow.DefaultVersion {
		if err := migrateArchiveReports(ctx, source, &cursor); err != nil {
			return cursor.Result, err
		}
	}

	cursor.Result.Report = cursor.ReportIndex
	if err := activity.ValidateArchivePayload(cursor.Result); err != nil {
		return cursor.Result, archivePayloadError(err)
	}

	// Exactly 2% is allowed. Archive metadata/settings are excluded from this denominator.
	if cursor.Result.Total > 0 && cursor.Result.Failed*100 > cursor.Result.Total*2 {
		return cursor.Result, temporal.NewNonRetryableApplicationError("More than 2% of activity files could not be imported",
			"ArchiveFailed", nil, cursor.Result)
	}

	return cursor.Result, nil
}
