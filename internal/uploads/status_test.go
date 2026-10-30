package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestPendingUploadStatusReadsWithoutStartingOrRetaining(t *testing.T) {
	setup := helpers.NewIncompleteUploadServiceTest(t)
	source := setup.Fixture.Source
	command := importer.NewCommand(source.OwnerID, source.ID, false)
	setup.Repository.On("Result", mock.Anything, command).Return(importer.Result{}, importer.ErrNotFound).Once()
	setup.Submitter.On("Status", mock.Anything, command).Return("processing", nil).Once()

	result, err := setup.Service.Status(t.Context(), command)

	require.NoError(t, err)
	assert.Equal(t, "processing", result.Status)
	assert.Equal(t, command, result.Command)
}

func TestPendingUploadStatusRejectsAnotherOwner(t *testing.T) {
	setup := helpers.NewIncompleteUploadServiceTest(t)
	other := fixtures.New(fixtures.DefaultSeed + 1).ImportCommand()
	command := importer.NewCommand(other.OwnerID, setup.Fixture.Source.ID, false)

	_, err := setup.Service.Status(t.Context(), command)

	require.ErrorIs(t, err, importer.ErrNotFound)
}
