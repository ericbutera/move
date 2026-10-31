package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestPendingUploadStatusReadsWithoutStartingOrRetaining(t *testing.T) {
	setup := helpers.NewIncompleteUploadServiceTest(t)
	source := setup.Fixture.Source
	command := importer.NewCommand(source.OwnerID, source.ID, false)
	setup.Repository.On("Result", mock.Anything, command).Return(importer.Result{}, importer.ErrNotFound).Once()
	setup.Submitter.On("Status", mock.Anything, command).Return("processing", nil).Once()

	result, _ := setup.Service.Status(t.Context(), command)

	assert.Equal(t, importer.Result{Command: command, Status: "processing", Duplicates: []importer.Duplicate{}}, result)
}
