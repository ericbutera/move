package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/ericbutera/move/workers/activities/workflows"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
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
