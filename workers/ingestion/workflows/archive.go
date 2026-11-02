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

	var batch activity.ArchiveBatch

	reading := workflow.ExecuteActivity(ctx, ArchiveBatchActivity, source, cursor.Manifest, cursor.Offset)
	if err := reading.Get(ctx, &batch); err != nil {
		return cursor.Result, err
	}

	if len(batch.Entries) > archiveBatchSize || (!batch.Done && batch.Next <= cursor.Offset) {
		return cursor.Result, temporal.NewNonRetryableApplicationError("invalid extraction page", "InvalidArchive", nil)
	}

	items, err := importArchivePage(ctx, batch.Entries, &cursor.Result)
	if err != nil {
		return cursor.Result, err
	}

	var page activity.ObjectReference
	if err := workflow.ExecuteActivity(ctx, ArchiveReportActivity, activity.ArchiveReportBatch{
		Source: source, Items: items,
	}).Get(ctx, &page); err != nil {
		return cursor.Result, err
	}

	cursor.Reports = append(cursor.Reports, page)
	if !batch.Done {
		cursor.Offset = batch.Next

		return cursor.Result, workflow.NewContinueAsNewError(ctx, workflow.GetInfo(ctx).WorkflowType.Name, source, cursor)
	}

	var report activity.ObjectReference
	if err := workflow.ExecuteActivity(ctx, ArchiveFinishActivity, source, cursor.Reports).Get(ctx, &report); err != nil {
		return cursor.Result, err
	}

	cursor.Result.Report = &report
	// Exactly 2% is allowed. Archive metadata/settings are excluded from this denominator.
	if cursor.Result.Total > 0 && cursor.Result.Failed*100 > cursor.Result.Total*2 {
		return cursor.Result, temporal.NewNonRetryableApplicationError("More than 2% of activity files could not be imported",
			"ArchiveFailed", nil, cursor.Result)
	}

	return cursor.Result, nil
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
