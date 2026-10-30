package imports_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The custom query filters history before the candidate bound, including intervals spanning two UTC dates.
func TestDuplicateQueryFiltersHistoryBeforeLimit(t *testing.T) {
	setup := helpers.NewImportRepositoryTest(t)
	start := fixtures.MidnightRecordingTime()
	helpers.SaveImportRecords(t, setup.Client, setup.Factory.ImportHistory(setup.Owner.Pid, start))
	target := setup.SavedImport(t, fixtures.WithActivityStart(start), fixtures.WithActivityID(fixtures.LastActivityID()))
	rows, err := setup.Client.ActivityImport.FindOverlapCandidates(
		t.Context(), setup.Owner.Pid, start.Add(20*time.Minute), start.Add(40*time.Minute),
	)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, target.Activity.ID, *rows[0].ActivityID)
}

// Content matching is intentionally independent of the current activity's date.
func TestHashLookupFindsEarlierRecording(t *testing.T) {
	setup := helpers.NewImportRepositoryTest(t)
	existing := setup.SavedImport(t, fixtures.WithActivityStart(fixtures.RecordingTime().Add(-24*time.Hour)))
	rows, err := setup.Client.RecordingSource.FindImportedDuplicatesByHash(
		t.Context(), setup.Owner.Pid, existing.Source.SHA256,
	)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, existing.Activity.ID, *rows[0].ActivityID)
}
