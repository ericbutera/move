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
	"go.temporal.io/sdk/workflow"
)

func TestCompletedUploadWorkflowAwaitsSaveActivityInput(t *testing.T) {
	factory := fixtures.New(fixtures.DefaultSeed)
	command := factory.ImportCommand()
	expected := fixtures.ImportedResult(command)
	environment := uploadhelpers.Workflow(t)
	environment.OnGetVersion(uploadworkflow.FileReferenceVersion, workflow.DefaultVersion, 1).Return(workflow.DefaultVersion)
	environment.OnActivity(uploads.RetainUploadActivity, mock.Anything, command).
		Return(activities.ActivityFile{ID: command.FileID, OwnerID: command.OwnerID}, nil).Once()
	environment.OnWorkflow(activities.WorkflowName, mock.Anything, activities.ImportInput{Command: command}).Return(expected, nil).Once()

	environment.ExecuteWorkflow(uploadworkflow.UploadActivityWorkflowName, command)

	var result activities.Result

	_ = environment.GetWorkflowResult(&result)
	assert.Equal(t, expected, result)
}

func TestUploadWorkflowPassesTheImmutableFileReference(t *testing.T) {
	fixture := fixtures.New(fixtures.DefaultSeed).ActivityFile([]byte(fixtures.GPXActivity))
	activityFile := activities.NewActivityFile(fixture.File.OwnerID, fixture.File.Filename, fixture.Data, fixtures.ActivityTime())
	command := activities.NewCommand(activityFile.OwnerID, activityFile.ID)
	expected := fixtures.ImportedResult(command)
	environment := uploadhelpers.Workflow(t)
	environment.OnActivity(uploads.RetainUploadActivity, mock.Anything, command).Return(activityFile, nil).Once()
	input := activities.ImportInput{Command: command, File: &activityFile}
	environment.OnWorkflow(activities.WorkflowName, mock.Anything, input).Return(expected, nil).Once()
	environment.ExecuteWorkflow(uploadworkflow.UploadActivityWorkflowName, command)

	var result activities.Result

	_ = environment.GetWorkflowResult(&result)
	assert.Equal(t, expected, result)
}
