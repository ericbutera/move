package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	uploadhelpers "github.com/ericbutera/move/internal/test/helpers/upload"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestPendingUploadStatusReadsWithoutStartingOrRetaining(t *testing.T) {
	setup := uploadhelpers.NewIncompleteServiceTest(t)
	source := setup.Fixture.Source
	command := activities.NewCommand(source.OwnerID, source.ID, false)
	setup.Repository.On("Result", mock.Anything, command).Return(activities.Result{}, activities.ErrNotFound).Once()
	setup.Submitter.On("Status", mock.Anything, command).Return("processing", nil).Once()

	result, _ := setup.Service.Status(t.Context(), command)

	assert.Equal(t, activities.Result{Command: command, Status: "processing", Duplicates: []activities.Duplicate{}}, result)
}
