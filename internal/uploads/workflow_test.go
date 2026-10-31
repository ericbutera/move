package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCompletedUploadWorkflowAwaitsSaveActivityInput(t *testing.T) {
	factory := fixtures.New(fixtures.DefaultSeed)
	command := factory.ImportCommand()
	expected := fixtures.ImportedResult(command)
	environment := helpers.UploadWorkflow(t)
	environment.OnActivity(uploads.PrepareActivity, mock.Anything, command).
		Return(activities.Source{ID: command.SourceID, OwnerID: command.OwnerID}, nil).Once()
	environment.OnWorkflow(activities.WorkflowName, mock.Anything, command).Return(expected, nil).Once()

	environment.ExecuteWorkflow(uploads.WorkflowName, command)

	var result activities.Result

	_ = environment.GetWorkflowResult(&result)
	assert.Equal(t, expected, result)
}
