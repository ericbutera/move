package workflows_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/integrations/strava/processing"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	ingestion "github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/testsuite"
	sdkworkflow "go.temporal.io/sdk/workflow"
)

func deliveryEnvironment() *testsuite.TestWorkflowEnvironment {
	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()

	steps := &processing.Activities{}
	for name, implementation := range map[string]any{
		workflows.PrepareDelivery: steps.Prepare,
		workflows.RetainCapture:   steps.Retain,
		workflows.ApplyMarker:     steps.Marker,
		workflows.ListRecent:      steps.List,
		workflows.RequestCapture:  steps.Request,
	} {
		env.RegisterActivityWithOptions(implementation, sdkactivity.RegisterOptions{Name: name})
	}

	env.RegisterWorkflowWithOptions(workflows.CaptureImport,
		sdkworkflow.RegisterOptions{Name: workflows.CaptureWorkflow})

	env.RegisterWorkflowWithOptions(ingestion.FinalizeImport,
		sdkworkflow.RegisterOptions{Name: ingestion.FinalizeImportWorkflow})
	env.RegisterWorkflowWithOptions(ingestion.ActivityImport,
		sdkworkflow.RegisterOptions{Name: ingestion.ImportWorkflow})

	return env
}

func TestDeliveryAcquiresBeforeSharedImport(t *testing.T) {
	t.Parallel()

	env := deliveryEnvironment()
	input := workflows.ImportInput{UserID: uuid.New(), MessageID: uuid.New()}
	delivery := workflows.Delivery{Operation: gatewayv1.EventOperation_EVENT_OPERATION_UPSERT_ACTIVITY}
	source := activity.Import{UserID: input.UserID, RawActivity: "file:///fixture.json"}
	env.OnActivity(workflows.PrepareDelivery, mock.Anything, input).Return(delivery, nil).Once()
	env.OnActivity(workflows.RetainCapture, mock.Anything, delivery.Capture).Return(source, nil).Once()
	env.OnWorkflow(ingestion.ImportWorkflow, mock.Anything, source).Return("saved", nil).Once()
	env.OnWorkflow(ingestion.FinalizeImportWorkflow, mock.Anything, input.UserID).Return(nil).Once()
	env.ExecuteWorkflow(workflows.DeliveryImport, input)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}

func TestDeleteAndDisconnectUseMarkerWorkflow(t *testing.T) {
	t.Parallel()

	for _, operation := range []gatewayv1.EventOperation{
		gatewayv1.EventOperation_EVENT_OPERATION_DELETE_ACTIVITY, gatewayv1.EventOperation_EVENT_OPERATION_DEAUTHORIZE,
	} {
		t.Run(operation.String(), func(t *testing.T) {
			t.Parallel()

			env := deliveryEnvironment()
			input := workflows.ImportInput{UserID: uuid.New(), MessageID: uuid.New()}
			delivery := workflows.Delivery{Operation: operation}
			env.OnActivity(workflows.PrepareDelivery, mock.Anything, input).Return(delivery, nil).Once()
			env.OnActivity(workflows.ApplyMarker, mock.Anything, delivery).Return(nil).Once()

			if operation == gatewayv1.EventOperation_EVENT_OPERATION_DELETE_ACTIVITY {
				env.OnWorkflow(ingestion.FinalizeImportWorkflow, mock.Anything, delivery.UserID).Return(nil).Once()
			}

			env.ExecuteWorkflow(workflows.DeliveryImport, input)
			require.NoError(t, env.GetWorkflowError())
			env.AssertExpectations(t)
		})
	}
}

func TestBackfillEnumeratesAndUsesAcquisitionChild(t *testing.T) {
	t.Parallel()

	env := deliveryEnvironment()
	input := workflows.Connection{UserID: uuid.New(), LinkID: uuid.New(), Before: time.Now().UTC()}
	env.OnActivity(workflows.ListRecent,
		mock.Anything,
		input,
		1).Return(workflows.RecentPage{ActivityIDs: []int64{12}},
		nil).Once()
	env.OnWorkflow(workflows.CaptureWorkflow, mock.Anything, mock.MatchedBy(func(value workflows.Capture) bool {
		return value.ActivityID == 12 && value.LinkID == input.LinkID && value.RequestID != uuid.Nil
	})).Return(nil).Once()
	env.ExecuteWorkflow(workflows.BackfillPages, input, 1)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}
