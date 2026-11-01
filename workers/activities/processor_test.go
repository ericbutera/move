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

func TestImportRejectsAChangedActivityFile(t *testing.T) {
	repository := helpers.NewImportRepositoryMock(t)
	activityFile := fixtures.New(fixtures.DefaultSeed).ActivityFile([]byte(fixtures.GPXActivity)).ActivityFile
	repository.On("ActivityFile", mock.Anything, activityFile.UserID, activityFile.ID).Return(activityFile, nil).Once()
	changed := activityFile
	changed.ObjectKey = "another-object"
	input := activities.ImportInput{Command: activities.NewCommand(activityFile.UserID, activityFile.ID), ActivityFile: changed}
	processor := activityworker.NewProcessor(repository, nil)
	_, err := processor.ParseActivityFile(t.Context(), input)
	assert.ErrorIs(t, err, activities.ErrInvalidActivityFile)
}
