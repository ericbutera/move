package application

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	mockhelpers "github.com/ericbutera/move/internal/test/helpers/mock"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"
)

func TestRetryReportsExecutionStillClosing(t *testing.T) {
	connection := mocks.NewClient(t)
	command := fixtures.New(fixtures.DefaultSeed).ImportCommand()

	connection.On("ExecuteWorkflow", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil, &serviceerror.WorkflowExecutionAlreadyStarted{Message: "previous execution is closing"}).Once()
	err := NewTemporalSubmitter(connection).Start(t.Context(), activities.ImportInput{Command: command})
	assert.ErrorIs(t, err, uploads.ErrRunning)
}

func TestRetryOnlyReusesUnsuccessfulExecutions(t *testing.T) {
	connection := mocks.NewClient(t)
	command := fixtures.New(fixtures.DefaultSeed).ImportCommand()

	var policy enums.WorkflowIdReusePolicy

	connection.On("ExecuteWorkflow", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			policy = mockhelpers.Argument[client.StartWorkflowOptions](args, 1).WorkflowIDReusePolicy
		}).
		Return(nil, nil).Once()

	_ = NewTemporalSubmitter(connection).Start(t.Context(), activities.ImportInput{Command: command})
	assert.Equal(t, enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY, policy)
}

func TestUploadStartsTheSharedImporterWithAnActivityFile(t *testing.T) {
	connection := mocks.NewClient(t)
	file := fixtures.New(fixtures.DefaultSeed).ActivityFile([]byte(fixtures.GPXActivity)).ActivityFile
	input := activities.ImportInput{Command: activities.NewCommand(file.UserID, file.ID), ActivityFile: file}

	var selected string

	connection.On("ExecuteWorkflow", mock.Anything, mock.Anything, mock.Anything, input).
		Run(func(args mock.Arguments) { selected = mockhelpers.Argument[string](args, 2) }).Return(nil, nil).Once()
	_ = NewTemporalSubmitter(connection).Start(t.Context(), input)
	assert.Equal(t, activities.WorkflowName, selected)
}
