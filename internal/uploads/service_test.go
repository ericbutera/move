package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSubmissionRetainsRecordingAndStartsImport(t *testing.T) {
	setup := helpers.NewUploadServiceTest(t)
	source := setup.Fixture.Source
	command := importer.NewCommand(source.OwnerID, source.ID, false)
	setup.Repository.On("Source", mock.Anything, source.OwnerID, source.ID).Return(importer.Source{}, importer.ErrNotFound).Once()
	setup.Repository.On("Retain", mock.Anything, source).Return(nil).Once()
	setup.Submitter.On("Start", mock.Anything, command).Return(nil).Once()

	result, err := setup.Service.Submit(t.Context(), command)
	require.NoError(t, err)
	assert.Equal(t, command, result)
}

// A retained original bypasses hashing/retention and reuses the stable import command.
func TestSubmissionReusesRetainedSource(t *testing.T) {
	setup := helpers.NewUploadServiceTest(t)
	source := setup.Fixture.Source
	command := importer.NewCommand(source.OwnerID, source.ID, true)
	setup.Repository.On("Source", mock.Anything, source.OwnerID, source.ID).Return(source, nil).Once()
	setup.Submitter.On("Start", mock.Anything, command).Return(nil).Once()

	result, err := setup.Service.Submit(t.Context(), command)
	require.NoError(t, err)
	assert.Equal(t, command, result)
}
