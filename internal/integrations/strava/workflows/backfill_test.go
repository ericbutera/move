package workflows_test

import (
	"errors"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	ingestion "github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/temporal"
	sdkworkflow "go.temporal.io/sdk/workflow"
)

var errBackfillPageLimit = errors.New("backfill did not finish in forty pages")

// The SDK test environment does not follow Continue-As-New automatically. Run the
// actual page DAG with its serialized continuation arguments, without a server.
func backfillPagesFixture(ctx sdkworkflow.Context, input workflows.Connection, page int) error {
	for range 40 {
		err := workflows.BackfillPages(ctx, input, page)

		var continuation *sdkworkflow.ContinueAsNewError
		if !errors.As(err, &continuation) {
			return err
		}

		if err := converter.GetDefaultDataConverter().FromPayloads(continuation.Input, &input, &page); err != nil {
			return err
		}
	}

	return errBackfillPageLimit
}

func TestThousandActivityBackfillFinalizesOnceAcrossPagesAndPartialFailure(t *testing.T) {
	t.Parallel()

	for _, failed := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "partial-failure"}[failed], func(t *testing.T) {
			t.Parallel()

			env := deliveryEnvironment()
			env.RegisterWorkflowWithOptions(backfillPagesFixture, sdkworkflow.RegisterOptions{Name: workflows.BackfillPagesName})

			input := workflows.Connection{UserID: uuid.New(), LinkID: uuid.New(), Before: time.Now().UTC()}

			for page := 1; page <= 40; page++ {
				result := workflows.RecentPage{More: page < 40}
				for index := range 25 {
					result.ActivityIDs = append(result.ActivityIDs, int64((page-1)*25+index+1))
				}

				env.OnActivity(workflows.ListRecent, mock.Anything, mock.Anything, page).Return(result, nil).Once()
			}

			imported := 0

			env.OnWorkflow(workflows.CaptureWorkflow, mock.Anything, mock.Anything).
				Return(func(_ sdkworkflow.Context, capture workflows.Capture) error {
					imported++

					if failed && capture.ActivityID == 1 {
						return temporal.NewNonRetryableApplicationError("bad recording", "InvalidRecording", nil)
					}

					return nil
				}).Times(1000)
			env.OnWorkflow(ingestion.FinalizeImportWorkflow, mock.Anything, input.UserID).
				Return(func(sdkworkflow.Context, uuid.UUID) error {
					require.Equal(t, 1000, imported)

					return nil
				}).Once()
			env.ExecuteWorkflow(workflows.Backfill, input, 1)
			require.Equal(t, failed, env.GetWorkflowError() != nil)

			if failed {
				var failure *temporal.ApplicationError
				require.ErrorAs(t, env.GetWorkflowError(), &failure)
				require.Equal(t, "strava_backfill_items", failure.Type())

				var count int
				require.NoError(t, failure.Details(&count))
				require.Equal(t, 1, count)
			}

			env.AssertExpectations(t)
		})
	}
}

func TestBackfillCaptureUsesSharedImportWithoutPublication(t *testing.T) {
	t.Parallel()

	env := deliveryEnvironment()
	connection := workflows.Connection{UserID: uuid.New()}
	input := workflows.Capture{Connection: connection, ActivityID: 12}
	source := activity.Import{UserID: input.UserID, RawActivity: "file:///capture.json"}
	env.OnActivity(workflows.RequestCapture, mock.Anything, input).Return("capture", nil).Once()
	retained := input
	retained.CaptureID = "capture"
	env.OnActivity(workflows.RetainCapture, mock.Anything, retained).Return(source, nil).Once()
	env.OnWorkflow(ingestion.ImportWorkflow, mock.Anything, source).Return("saved", nil).Once()
	env.ExecuteWorkflow(workflows.CaptureImport, input)
	require.NoError(t, env.GetWorkflowError())
	env.AssertNotCalled(t, ingestion.FinalizeImportWorkflow, mock.Anything, mock.Anything)
	env.AssertExpectations(t)
}

func TestBackfillCancellationDoesNotStartPublication(t *testing.T) {
	t.Parallel()

	env := deliveryEnvironment()
	env.RegisterWorkflowWithOptions(workflows.BackfillPages,
		sdkworkflow.RegisterOptions{Name: workflows.BackfillPagesName})

	input := workflows.Connection{UserID: uuid.New()}
	env.OnWorkflow(workflows.BackfillPagesName, mock.Anything, input, 1).Return(temporal.NewCanceledError()).Once()
	env.ExecuteWorkflow(workflows.Backfill, input, 1)
	require.True(t, temporal.IsCanceledError(env.GetWorkflowError()))
	env.AssertNotCalled(t, ingestion.FinalizeImportWorkflow, mock.Anything, mock.Anything)
	env.AssertExpectations(t)
}
