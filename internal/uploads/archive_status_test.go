package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/temporal"
)

func TestArchiveStatusUsesOwnerAndCompletedResult(t *testing.T) {
	t.Parallel()

	fixture := retainedArchive(t)
	fixture.describe(enums.WORKFLOW_EXECUTION_STATUS_COMPLETED)
	fixture.result(t, activity.ArchiveResult{
		Total: 50, Processed: 49, Failed: 1,
		Errors: []activity.ArchiveError{{Filename: "bad.fit", Message: "Invalid recording"}},
		Report: &activity.ObjectReference{URI: "private-report"},
	}, nil)
	result := fixture.status(t)
	require.Equal(t, "partial", result.Status)
	require.Equal(t, 49, result.Summary.Processed)
	require.Len(t, result.Summary.Errors, 1)
	_, err := fixture.uploader.ArchiveStatus(t.Context(), uuid.New(), fixture.id)
	require.ErrorIs(t, err, activity.ErrNotFound)
}

func TestArchiveStatusRetainsCountsAndFailureExplanation(t *testing.T) {
	t.Parallel()

	fixture := retainedArchive(t)
	fixture.describe(enums.WORKFLOW_EXECUTION_STATUS_FAILED)

	completed := activity.ArchiveResult{Total: 50, Processed: 50}
	failure := temporal.NewNonRetryableApplicationError("Fitness and achievements could not be updated",
		"ArchiveFailed", nil, completed)
	fixture.result(t, activity.ArchiveResult{}, failure)
	result := fixture.status(t)
	require.Equal(t, "failed", result.Status)
	require.Equal(t, 50, result.Summary.Processed)
	require.Equal(t, "Fitness and achievements could not be updated", result.Message)
}

func TestStoppedArchiveDoesNotInventCompletedCounts(t *testing.T) {
	t.Parallel()

	for _, status := range []enums.WorkflowExecutionStatus{
		enums.WORKFLOW_EXECUTION_STATUS_CANCELED, enums.WORKFLOW_EXECUTION_STATUS_TERMINATED,
	} {
		t.Run(status.String(), func(t *testing.T) {
			t.Parallel()

			fixture := retainedArchive(t)
			fixture.describe(status)
			result := fixture.status(t)
			require.Equal(t, "cancelled", result.Status)
			require.Nil(t, result.Summary)
		})
	}
}

func TestArchiveStatusRetainsRetryAfterHistoryExpiry(t *testing.T) {
	t.Parallel()

	fixture := retainedArchive(t)
	fixture.engine.On("DescribeWorkflowExecution", mock.Anything, mock.Anything, "").
		Return(nil, serviceerror.NewNotFound("history expired")).Once()
	require.Equal(t, "retained", fixture.status(t).Status)
}
