package imports_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Different source hashes for the same interval race under one owner; only one activity may be published.
func TestConcurrentImportsPublishOneActivityAndRejectTheOther(t *testing.T) {
	setup := helpers.NewImportRepositoryTest(t)
	first, second := setup.Publication(t), setup.Publication(t)
	results := setup.PublishConcurrently(t, first, second)
	assert.ElementsMatch(t, []string{importer.Imported, importer.RejectedDuplicate}, []string{results[0].Status, results[1].Status})
}

// Identical start times must be returned exactly once using the timestamp/ID cursor.
func TestActivityCursorReturnsTiedActivitiesWithoutSkipping(t *testing.T) {
	setup := helpers.NewImportRepositoryTest(t)
	helpers.SaveActivities(t, setup.Client, setup.Factory.Activities(51, fixtures.WithActivityOwner(setup.Owner.Pid)))
	first, err := setup.Repository.List(t.Context(), setup.Owner.Pid, importer.Cursor{Start: fixtures.RecordingTime().Add(time.Hour)})
	require.NoError(t, err)
	require.Len(t, first, 50)
	last := first[len(first)-1]
	second, err := setup.Repository.List(t.Context(), setup.Owner.Pid, importer.Cursor{Start: last.Start, ID: last.ID})
	require.NoError(t, err)
	require.Len(t, second, 1)

	for _, row := range first {
		assert.NotEqual(t, row.ID, second[0].ID)
	}
}
