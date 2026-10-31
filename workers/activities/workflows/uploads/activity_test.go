package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	uploadhelpers "github.com/ericbutera/move/internal/test/helpers/upload"
	"github.com/ericbutera/move/internal/uploads"
	uploadworkflow "github.com/ericbutera/move/workers/activities/workflows/uploads"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCompletedUploadWorkflowAwaitsSaveActivityInput(t *testing.T) {
	factory := fixtures.New(fixtures.DefaultSeed)
	command := factory.ImportCommand()
	expected := fixtures.ImportedResult(command)
	environment := uploadhelpers.Workflow(t)
	environment.OnActivity(uploads.RetainUploadActivity, mock.Anything, command).
		Return(activities.ActivityFile{ID: command.FileID, UserID: command.UserID}, nil).Once()
	environment.OnWorkflow(activities.WorkflowName, mock.Anything, command).Return(expected, nil).Once()

	environment.ExecuteWorkflow(uploadworkflow.UploadActivityWorkflowName, command)

	var result activities.Result

	_ = environment.GetWorkflowResult(&result)
	assert.Equal(t, expected, result)
}
