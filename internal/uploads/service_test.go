package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	uploadhelpers "github.com/ericbutera/move/internal/test/helpers/upload"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestSubmissionRetainsRecordingAndStartsImport(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	source := setup.Fixture.Source
	command := activities.NewCommand(source.OwnerID, source.ID, false)
	setup.Repository.On("Source", mock.Anything, source.OwnerID, source.ID).Return(activities.Source{}, activities.ErrNotFound).Once()
	setup.Repository.On("Retain", mock.Anything, source).Return(nil).Once()
	setup.Submitter.On("Start", mock.Anything, command).Return(nil).Once()

	result, _ := setup.Service.Submit(t.Context(), command)

	assert.Equal(t, command, result)
}

// A retained original bypasses hashing/retention and reuses the stable import command.
func TestSubmissionReusesRetainedSource(t *testing.T) {
	setup := uploadhelpers.NewServiceTest(t)
	source := setup.Fixture.Source
	command := activities.NewCommand(source.OwnerID, source.ID, true)
	setup.Repository.On("Source", mock.Anything, source.OwnerID, source.ID).Return(source, nil).Once()
	setup.Submitter.On("Start", mock.Anything, command).Return(nil).Once()

	result, _ := setup.Service.Submit(t.Context(), command)

	assert.Equal(t, command, result)
}
