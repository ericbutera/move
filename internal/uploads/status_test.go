package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	uploadhelpers "github.com/ericbutera/move/internal/test/helpers/upload"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestLegacyStatusReadsTheUsersWorkflowWithoutStartingWork(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	command := fixtures.New(fixtures.DefaultSeed).ImportCommand()
	setup.Repository.On("Result", mock.Anything, command.UserID, command.ID).Return(activities.Result{}, activities.ErrNotFound).Once()
	setup.Submitter.On("Status", mock.Anything, command.UserID, command.ID).Return("processing", nil).Once()
	result, _ := setup.Service.Status(t.Context(), command.UserID, command.ID)
	assert.Equal(t, activities.Result{Status: "processing", Duplicates: []activities.Duplicate{}}, result)
}

func TestIgnoredStatusReturnsTheSavedDuplicateNotice(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	example := fixtures.New(fixtures.DefaultSeed).ImportDecisions()[1]
	setup.Repository.On("Result", mock.Anything, example.Command.UserID, example.Command.ID).Return(example.Expected, nil).Once()
	result, _ := setup.Service.Status(t.Context(), example.Command.UserID, example.Command.ID)
	assert.Equal(t, example.Expected, result)
}

func TestPendingStatusReadsTheSavedAttempt(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	command := fixtures.New(fixtures.DefaultSeed).ImportCommand()
	expected := activities.Result{Status: activities.Processing, Duplicates: []activities.Duplicate{}}
	setup.Repository.On("Result", mock.Anything, command.UserID, command.ID).Return(expected, nil).Once()
	setup.Submitter.On("Status", mock.Anything, command.UserID, command.ID).Return(activities.Processing, nil).Once()
	result, _ := setup.Service.Status(t.Context(), command.UserID, command.ID)
	assert.Equal(t, expected, result)
}

func TestInterruptedSubmissionOffersAnExplicitRetry(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	command := fixtures.New(fixtures.DefaultSeed).ImportCommand()
	setup.Repository.On("Result", mock.Anything, command.UserID, command.ID).
		Return(activities.Result{Status: activities.Processing}, nil).Once()
	setup.Submitter.On("Status", mock.Anything, command.UserID, command.ID).Return("not_submitted", nil).Once()
	result, _ := setup.Service.Status(t.Context(), command.UserID, command.ID)
	assert.Equal(t, "not_submitted", result.Status)
}
