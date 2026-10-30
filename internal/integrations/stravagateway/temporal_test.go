package stravagateway_test

import (
	"testing"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	consumer "github.com/ericbutera/move/internal/integrations/stravagateway"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"
)

func TestTemporalSubmissionUsesExistingDeferredWorkflow(t *testing.T) {
	input := fixtures.New(fixtures.DefaultSeed).GatewayWebhook(integration.DisconnectOperation)
	connection := new(mocks.Client)
	submitter := consumer.NewTemporalSubmitter(connection, "synthetic-configured-queue")
	connection.On("ExecuteWorkflow", mock.Anything, mock.MatchedBy(func(options client.StartWorkflowOptions) bool {
		assert.Equal(t, "synthetic-configured-queue", options.TaskQueue)
		assert.Equal(t, integration.WebhookWorkflowID(input), options.ID)
		assert.Equal(t, enums.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE, options.WorkflowIDReusePolicy)
		assert.Equal(t, enums.WORKFLOW_ID_CONFLICT_POLICY_USE_EXISTING, options.WorkflowIDConflictPolicy)

		return true
	}), integration.WebhookWorkflowName, input).Return(new(mocks.WorkflowRun), nil).Once()
	require.NoError(t, submitter.Submit(t.Context(), integration.WebhookWorkflowID(input), input))
	connection.AssertExpectations(t)
}

func TestTemporalSubmissionAcceptsAlreadyCompletedDelivery(t *testing.T) {
	input := fixtures.New(fixtures.DefaultSeed).GatewayWebhook(integration.DisconnectOperation)
	connection := new(mocks.Client)
	submitter := consumer.NewTemporalSubmitter(connection, integration.DefaultTaskQueue)
	connection.On("ExecuteWorkflow", mock.Anything, mock.Anything, integration.WebhookWorkflowName, input).
		Return(nil, &serviceerror.WorkflowExecutionAlreadyStarted{}).Once()
	require.NoError(t, submitter.Submit(t.Context(), integration.WebhookWorkflowID(input), input))
	connection.AssertExpectations(t)
}
