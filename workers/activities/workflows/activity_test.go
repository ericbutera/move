package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/ericbutera/move/workers/activities/workflows"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func TestImportWorkflowAwaitsSavedMetadata(t *testing.T) {
	factory := fixtures.New(fixtures.DefaultSeed)
	command := factory.ImportCommand()
	metadata := factory.ImportMetadata()
	expected := fixtures.ImportedResult(command)
	environment := helpers.ProcessActivityWorkflow(t)
	environment.OnActivity(activities.ExtractMetadataActivity, mock.Anything, activities.ImportInput{Command: command}).Return(metadata, nil).Once()
	environment.OnActivity(activities.SaveActivityName, mock.Anything,
		activities.SaveActivityInput{Command: command, Metadata: metadata}).Return(expected, nil).Once()

	environment.ExecuteWorkflow(workflows.ProcessActivity, activities.ImportInput{Command: command})

	var result activities.Result

	_ = environment.GetWorkflowResult(&result)
	assert.Equal(t, expected, result)
}

func TestInvalidActivityRecordsItsFailedAttempt(t *testing.T) {
	command := fixtures.New(fixtures.DefaultSeed).ImportCommand()
	environment := helpers.ProcessActivityWorkflow(t)
	environment.OnActivity(activities.ExtractMetadataActivity, mock.Anything, activities.ImportInput{Command: command}).
		Return(activities.Metadata{}, temporal.NewNonRetryableApplicationError("invalid activity", activities.InvalidActivityErrorType, nil)).Once()
	failure := activities.ImportFailure{Command: command, Message: "Processing failed; retry the retained activity."}
	environment.OnActivity(activities.FailImportActivity, mock.Anything, failure).Return(nil).Once()
	environment.ExecuteWorkflow(workflows.ProcessActivity, activities.ImportInput{Command: command})
	assert.ErrorContains(t, environment.GetWorkflowError(), "invalid activity")
}

func TestEarlierImportKeepsItsActivitySequence(t *testing.T) {
	factory := fixtures.New(fixtures.DefaultSeed)
	command, metadata := factory.ImportCommand(), factory.ImportMetadata()
	expected := fixtures.ImportedResult(command)
	environment := helpers.ProcessActivityWorkflow(t)
	environment.OnGetVersion("saved-import-failures", workflow.DefaultVersion, 1).Return(workflow.DefaultVersion)
	environment.OnActivity(activities.ExtractMetadataActivity, mock.Anything, activities.ImportInput{Command: command}).Return(metadata, nil).Once()
	environment.OnActivity(activities.SaveActivityName, mock.Anything, activities.SaveActivityInput{Command: command, Metadata: metadata}).Return(expected, nil).Once()
	environment.ExecuteWorkflow(workflows.ProcessActivity, activities.ImportInput{Command: command})

	var result activities.Result

	_ = environment.GetWorkflowResult(&result)
	assert.Equal(t, expected, result)
}
