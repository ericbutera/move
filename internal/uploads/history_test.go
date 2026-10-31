package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	uploadhelpers "github.com/ericbutera/move/internal/test/helpers/upload"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestLegacyDetailReadsTheUsersWorkflowWithoutStartingWork(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	command := fixtures.New(fixtures.DefaultSeed).ImportCommand()
	setup.Repository.On("Import", mock.Anything, command.UserID, command.ID).Return(activities.ActivityImport{}, activities.ErrNotFound).Once()
	setup.Submitter.On("Status", mock.Anything, command.UserID, command.ID).Return("processing", nil).Once()
	result, _ := setup.Service.Details(t.Context(), command.UserID, command.ID)
	assert.Equal(t, activities.Result{Status: "processing"}, result.Result)
}

func TestIgnoredDetailReturnsTheSavedDuplicateNotice(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	example := fixtures.New(fixtures.DefaultSeed).ImportDecisions()[1]
	setup.Repository.On("Import", mock.Anything, example.Command.UserID, example.Command.ID).Return(activities.ActivityImport{Command: example.Command, Result: example.Expected}, nil).Once()
	result, _ := setup.Service.Details(t.Context(), example.Command.UserID, example.Command.ID)
	assert.Equal(t, example.Expected, result.Result)
}

func TestPendingDetailReadsTheSavedAttempt(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	command := fixtures.New(fixtures.DefaultSeed).ImportCommand()
	expected := activities.Result{Status: activities.Processing}
	setup.Repository.On("Import", mock.Anything, command.UserID, command.ID).Return(activities.ActivityImport{Command: command, Result: expected}, nil).Once()
	setup.Submitter.On("Status", mock.Anything, command.UserID, command.ID).Return(activities.Processing, nil).Once()
	result, _ := setup.Service.Details(t.Context(), command.UserID, command.ID)
	assert.Equal(t, expected, result.Result)
}

func TestInterruptedSubmissionOffersAnExplicitRetry(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	command := fixtures.New(fixtures.DefaultSeed).ImportCommand()
	expected := activities.Result{Status: activities.Processing}
	setup.Repository.On("Import", mock.Anything, command.UserID, command.ID).
		Return(activities.ActivityImport{Command: command, Result: expected}, nil).Once()
	setup.Submitter.On("Status", mock.Anything, command.UserID, command.ID).Return("not_submitted", nil).Once()
	result, _ := setup.Service.Details(t.Context(), command.UserID, command.ID)
	assert.Equal(t, "not_submitted", result.Status)
}
