package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
)

func TestUploadWorkflowRetriesReadinessAndAwaitsPublication(t *testing.T) {
	factory := fixtures.New(fixtures.DefaultSeed)
	command := factory.ImportCommand()
	expected := fixtures.ImportedResult(command)
	environment := helpers.UploadWorkflow(t)
	environment.OnActivity(uploads.PrepareActivity, mock.Anything, command).
		Return(importer.Source{}, uploads.ErrIncomplete).Once()
	environment.OnActivity(uploads.PrepareActivity, mock.Anything, command).
		Return(importer.Source{ID: command.SourceID, OwnerID: command.OwnerID}, nil).Once()
	environment.OnWorkflow(importer.WorkflowName, mock.Anything, command).Return(expected, nil).Once()

	environment.ExecuteWorkflow(uploads.WorkflowName, command)

	require.NoError(t, environment.GetWorkflowError())

	var result importer.Result
	require.NoError(t, environment.GetWorkflowResult(&result))
	assert.Equal(t, expected, result)
}

func TestUploadWorkflowDoesNotSucceedWhenPublicationFails(t *testing.T) {
	command := fixtures.New(fixtures.DefaultSeed).ImportCommand()
	environment := helpers.UploadWorkflow(t)
	environment.OnActivity(uploads.PrepareActivity, mock.Anything, command).Return(importer.Source{}, nil).Once()
	environment.OnWorkflow(importer.WorkflowName, mock.Anything, command).
		Return(importer.Result{}, temporal.NewNonRetryableApplicationError("invalid recording", "invalid_recording", nil)).Once()

	environment.ExecuteWorkflow(uploads.WorkflowName, command)

	require.Error(t, environment.GetWorkflowError())
}
