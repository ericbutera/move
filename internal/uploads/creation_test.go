package uploads_test

import (
	"errors"
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var errProcessingUnavailable = errors.New("processing unavailable")

func TestUploadCreationReservesProcessingBeforeAcceptingBytes(t *testing.T) {
	setup := helpers.NewUploadServiceTest(t)
	ownerID := setup.Fixture.Source.OwnerID

	var reserved importer.Command

	setup.Submitter.On("Start", mock.Anything, mock.MatchedBy(func(command importer.Command) bool {
		reserved = command

		return true
	})).Return(nil).Once()

	created, err := setup.Service.CreateUpload(t.Context(), ownerID, setup.Fixture.Source.Filename)

	require.NoError(t, err)
	assert.Equal(t, reserved.SourceID.String(), created.ID)
	assert.Equal(t, importer.NewCommand(ownerID, reserved.SourceID, false), reserved)
	assert.Equal(t, ownerID.String(), created.MetaData["owner"])
}

// Refusing creation leaves no accepted bytes whose handoff depends on the browser.
func TestUploadCreationFailsWhenProcessingCannotBeReserved(t *testing.T) {
	setup := helpers.NewUploadServiceTest(t)
	setup.Submitter.On("Start", mock.Anything, mock.Anything).Return(errProcessingUnavailable).Once()

	created, err := setup.Service.CreateUpload(t.Context(), setup.Fixture.Source.OwnerID, setup.Fixture.Source.Filename)

	require.ErrorIs(t, err, errProcessingUnavailable)
	assert.Empty(t, created.ID)
}

func TestIncompleteUploadWaitsWithoutRetainingOrPublishing(t *testing.T) {
	setup := helpers.NewIncompleteUploadServiceTest(t)
	source := setup.Fixture.Source

	_, err := setup.Recordings.Prepare(t.Context(), importer.NewCommand(source.OwnerID, source.ID, false))

	require.ErrorIs(t, err, uploads.ErrIncomplete)
}
