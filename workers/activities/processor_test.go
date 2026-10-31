package activities_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	activityworker "github.com/ericbutera/move/workers/activities"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestImportRejectsAChangedOriginalReference(t *testing.T) {
	repository := helpers.NewImportRepositoryMock(t)
	activityFile := fixtures.New(fixtures.DefaultSeed).ActivityFile([]byte(fixtures.GPXActivity)).File
	repository.On("File", mock.Anything, activityFile.OwnerID, activityFile.ID).Return(activityFile, nil).Once()
	changed := activityFile
	changed.ObjectKey = "another-object"
	input := activities.ImportInput{Command: activities.NewCommand(activityFile.OwnerID, activityFile.ID), File: &changed}
	processor := activityworker.NewProcessor(repository, nil)
	_, err := processor.ExtractMetadata(t.Context(), input)
	assert.ErrorIs(t, err, activities.ErrInvalidActivityFile)
}
