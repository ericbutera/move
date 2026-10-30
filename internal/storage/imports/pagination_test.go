package imports_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Equal start times retain stable ID ordering, with one bounded lookahead row.
func TestActivityCursorReturnsTiedActivitiesWithoutSkipping(t *testing.T) {
	setup := helpers.NewImportRepositoryTest(t)
	ownerID := setup.Owner.Pid
	helpers.SaveActivities(t, setup.Client, setup.Factory.Activities(3, fixtures.WithActivityOwner(ownerID)))

	input := importer.ActivityQuery{PerPage: 2}
	first, err := setup.Repository.List(t.Context(), ownerID, input)
	require.NoError(t, err)
	require.Len(t, first, 3)
	assert.Greater(t, first[0].ID.String(), first[1].ID.String())
	assert.Greater(t, first[1].ID.String(), first[2].ID.String())

	input.After = &importer.Cursor{Start: first[1].Start, ID: first[1].ID}
	second, err := setup.Repository.List(t.Context(), ownerID, input)
	require.NoError(t, err)
	assert.Equal(t, first[2:], second)
}

func TestActivityFiltersAndOwnerApplyBeforeThePageLimit(t *testing.T) {
	setup := helpers.NewImportRepositoryTest(t)
	ownerID := setup.Owner.Pid
	other := helpers.ImportOwner(t, setup.Client, fixtures.DefaultSeed+101)
	helpers.SaveActivities(t, setup.Client, setup.Factory.Activities(3,
		fixtures.WithActivityOwner(ownerID), fixtures.WithActivityType(activitytypes.MountainBike)))
	helpers.SaveActivities(t, setup.Client, setup.Factory.Activities(5,
		fixtures.WithActivityOwner(ownerID), fixtures.WithActivityStart(fixtures.RecordingTime().Add(time.Hour))))
	helpers.SaveActivities(t, setup.Client, setup.Factory.Activities(5,
		fixtures.WithActivityOwner(other.Pid), fixtures.WithActivityType(activitytypes.MountainBike),
		fixtures.WithActivityStart(fixtures.RecordingTime().Add(time.Hour))))
	input := importer.ActivityQuery{
		PerPage: 2,
		Filters: importer.ActivityFilters{ActivityType: activitytypes.MountainBike},
	}

	rows, err := setup.Repository.List(t.Context(), ownerID, input)
	require.NoError(t, err)
	require.Len(t, rows, 3)

	for _, row := range rows {
		assert.Equal(t, activitytypes.MountainBike, row.Type)
		assert.Equal(t, fixtures.RecordingTime(), row.Start)
	}
}
