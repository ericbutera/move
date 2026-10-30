package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestActivityListPassesOwnerAndTypedFiltersToTheRepository(t *testing.T) {
	setup := helpers.NewUploadServiceTest(t)
	factory := fixtures.New(fixtures.DefaultSeed)
	rows := lo.Times(3, func(_ int) importer.Activity { return factory.PublishedActivity() })
	key := importer.Cursor{Start: rows[0].Start, ID: rows[0].ID}
	input := importer.ActivityQuery{
		CursorParams: pagination.CursorParams[importer.Cursor]{After: &key, PerPage: 2},
		Filters:      importer.ActivityFilters{ActivityType: activitytypes.MountainBike},
	}
	ownerID := setup.Fixture.Source.OwnerID
	setup.Repository.On("List", mock.Anything, ownerID, input).Return(rows, nil).Once()

	page, err := setup.Service.List(t.Context(), ownerID, input)
	require.NoError(t, err)
	assert.Equal(t, rows[:2], page.Items)
	cursor, err := pagination.DecodeCursor[importer.Cursor](page.NextCursor)
	require.NoError(t, err)
	assert.Equal(t, &importer.Cursor{Start: rows[1].Start, ID: rows[1].ID}, cursor)
}
