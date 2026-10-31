package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestActivityListPassesOwnerAndTypedFiltersToTheRepository(t *testing.T) {
	setup := helpers.NewUploadServiceTest(t)
	factory := fixtures.New(fixtures.DefaultSeed)
	rows := lo.Times(3, func(_ int) activities.Activity { return factory.SavedActivity() })
	key := activities.Cursor{Start: rows[0].Start, ID: rows[0].ID}
	input := activities.ActivityQuery{
		CursorParams: pagination.CursorParams[activities.Cursor]{After: &key, PerPage: 2},
		Filters:      activities.ActivityFilters{ActivityType: activitytypes.MountainBike},
	}
	ownerID := setup.Fixture.Source.OwnerID
	setup.Repository.On("List", mock.Anything, ownerID, input).Return(rows, nil).Once()

	page, _ := setup.Service.List(t.Context(), ownerID, input)

	cursor, _ := pagination.EncodeCursor(activities.Cursor{Start: rows[1].Start, ID: rows[1].ID})
	assert.Equal(t, pagination.CursorPage[activities.Activity]{Items: rows[:2], NextCursor: cursor}, page)
}
