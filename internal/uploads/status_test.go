package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	uploadhelpers "github.com/ericbutera/move/internal/test/helpers/upload"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestPendingStatusReadsTheOwnersAttemptWithoutStartingWork(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	command := fixtures.New(fixtures.DefaultSeed).ImportCommand()
	setup.Repository.On("Result", mock.Anything, command.OwnerID, command.ID).Return(activities.Result{}, activities.ErrNotFound).Once()
	setup.Submitter.On("Status", mock.Anything, command.OwnerID, command.ID).Return("processing", nil).Once()
	result, _ := setup.Service.Status(t.Context(), command.OwnerID, command.ID)
	assert.Equal(t, activities.Result{Status: "processing", Duplicates: []activities.Duplicate{}}, result)
}

func TestIgnoredStatusReturnsTheSavedDuplicateNotice(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	example := fixtures.New(fixtures.DefaultSeed).ImportDecisions()[1]
	setup.Repository.On("Result", mock.Anything, example.Command.OwnerID, example.Command.ID).Return(example.Expected, nil).Once()
	result, _ := setup.Service.Status(t.Context(), example.Command.OwnerID, example.Command.ID)
	assert.Equal(t, example.Expected, result)
}
