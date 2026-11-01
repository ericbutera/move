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
)

func TestImportWorkflowAwaitsTheSavedActivity(t *testing.T) {
	factory := fixtures.New(fixtures.DefaultSeed)
	command := factory.ImportCommand()
	parsedActivity := factory.ParsedActivity()
	expected := fixtures.ImportedResult(command)
	environment := helpers.ProcessActivityWorkflow(t)
	environment.OnActivity(activities.ParseActivityFileActivity, mock.Anything, activities.ImportInput{Command: command}).Return(parsedActivity, nil).Once()
	environment.OnActivity(activities.SaveActivityName, mock.Anything,
		activities.SaveActivityInput{Command: command, ParsedActivity: parsedActivity}).Return(expected, nil).Once()

	environment.ExecuteWorkflow(workflows.ProcessActivity, activities.ImportInput{Command: command})

	var result activities.Result

	_ = environment.GetWorkflowResult(&result)
	assert.Equal(t, expected, result)
}

func TestInvalidActivityRecordsItsFailedAttempt(t *testing.T) {
	command := fixtures.New(fixtures.DefaultSeed).ImportCommand()
	environment := helpers.ProcessActivityWorkflow(t)
	environment.OnActivity(activities.ParseActivityFileActivity, mock.Anything, activities.ImportInput{Command: command}).
		Return(activities.ParsedActivity{}, temporal.NewNonRetryableApplicationError("invalid activity", activities.InvalidActivityErrorType, nil)).Once()
	failure := activities.ImportFailure{Command: command, Message: "Processing failed; upload a fresh file to try again."}
	environment.OnActivity(activities.FailImportActivity, mock.Anything, failure).Return(nil).Once()
	environment.ExecuteWorkflow(workflows.ProcessActivity, activities.ImportInput{Command: command})
	assert.ErrorContains(t, environment.GetWorkflowError(), "invalid activity")
}
