//go:build integration

package activities_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/recording/gpx"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/recordings"
	objectstorage "github.com/ericbutera/move/internal/testutil/storage"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// This focused persistence check uses a disposable database, never either application database.
func TestSavedRecordingReadAndImportRetry(t *testing.T) {
	t.Parallel()

	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	repository := activities.NewRepository(client)

	storage := objectstorage.Objects(t)

	normalized := recordings.New(client)
	data := []byte(`<gpx xmlns="http://www.topografix.com/GPX/1/1" version="1.1">
<trk>
<trkseg>
<trkpt lat="35" lon="-82">
<time>2026-11-01T08:00:00Z</time>
</trkpt>
</trkseg>
</trk>
</gpx>`)

	source, err := storage.WriteRawActivity(t.Context(), owner, "Morning.gpx", ".gpx", data)
	require.NoError(t, err)

	value, err := gpx.Decode(strings.NewReader(string(data)), source)
	require.NoError(t, err)

	uri, err := teststorage.PublishRecording(t.Context(), normalized, value)
	require.NoError(t, err)

	header, reference, err := normalized.Summary(t.Context(), source, uri)
	require.NoError(t, err)
	require.NoError(t, repository.Save(t.Context(), header, reference))

	if err := repository.Save(t.Context(), header, reference); err != nil {
		t.Fatalf("retry after commit: %v", err)
	}

	if count,
		err := client.Activity.Query().
		Where(activityrow.UserPidEQ(owner)).
		Count(t.Context()); err != nil ||
		count != 1 {
		t.Fatalf("retry duplicated row: %d %v", count, err)
	}

	saved, err := repository.Get(t.Context(), owner, reference.ID)
	if err != nil || saved.Title != "Morning" || saved.StartedAt == nil {
		t.Fatalf("saved summary lost: %+v %v", saved, err)
	}

	if _, err := repository.Get(t.Context(), other, reference.ID); !errors.Is(err, activity.ErrNotFound) {
		t.Fatal("cross-owner detail accepted")
	}

	assertRetryPreservesEdits(t, client, repository, normalized, source, uri)
	assertPagination(t, client, repository, owner, other)
}

func assertRetryPreservesEdits(t *testing.T,
	client *ent.Client,
	repository *activities.Repository,
	storage *recordings.Repository,
	source activity.Import,
	uri string,
) {
	t.Helper()

	recording, old, err := storage.Read(t.Context(), source, uri)
	require.NoError(t, err)

	_,
		err = client.Activity.UpdateOneID(old.ID).
		SetEditedTitle("My title").
		SetEditedLocationName("My place").
		Save(t.Context())
	require.NoError(t, err)

	recording.Summary.Title = "New parsed title"

	repeatedID, err := teststorage.PublishRecording(t.Context(), storage, recording)
	require.NoError(t, err)

	_, repeated, err := storage.Read(t.Context(), source, repeatedID)
	require.NoError(t, err)

	if err := repository.Save(t.Context(), recording, repeated); err != nil {
		t.Fatal(err)
	}

	recording.Summary.Title = "Duplicate parsed title"
	if err := repository.Save(t.Context(), recording, old); err != nil {
		t.Fatal(err)
	}

	stale := old
	stale.SHA256 = strings.Repeat("f", 64)
	if err := repository.Resolve(t.Context(), stale, "Stale place", "test-geocoder"); err != nil {
		t.Fatal(err)
	}

	row, err := client.Activity.Get(t.Context(), old.ID)
	require.NoError(t, err)

	saved, err := repository.Get(t.Context(), source.UserID, old.ID)
	if err != nil || saved.Title != "My title" || saved.LocationName == nil || *saved.LocationName != "My place" ||
		row.RecordingID.String() != repeatedID || row.ResolvedLocationName != nil {
		t.Fatalf("duplicate import overwrote saved data or user edits: %+v %v", row, err)
	}
}

func assertPagination(t *testing.T, client *ent.Client, repository *activities.Repository, owner, other uuid.UUID) {
	t.Helper()

	for index, start := range []*time.Time{nil, nil} {
		source := activity.Import{
			UserID: owner,
			SHA256: strings.Repeat(string(rune('b'+index)),
				64),
			RawActivity: "file:///source",
		}
		value := recording.New(source)
		value.Summary = activity.Summary{Title: "Untimed", StartedAt: start, Sport: activity.SportUnknown}

		id, err := teststorage.PublishRecording(t.Context(), recordings.New(client), value)
		require.NoError(t, err)

		_, reference, err := recordings.New(client).Summary(t.Context(), source, id)
		require.NoError(t, err)

		if err := repository.Save(t.Context(), value, reference); err != nil {
			t.Fatal(err)
		}
	}

	empty, err := repository.FindPage(t.Context(), other, models.ListRequest{Limit: 1})
	require.NoError(t, err)
	require.Empty(t, empty)

	seen := map[uuid.UUID]bool{}

	query := models.ListRequest{Limit: 1}

	for range 3 {
		rows, err := repository.FindPage(t.Context(), owner, query)
		require.NoError(t, err)
		require.NotEmpty(t, rows)
		require.False(t, seen[rows[0].ID], "selection duplicated activity")

		seen[rows[0].ID] = true

		if len(rows) == 1 {
			break
		}

		query = nextListRequest(t, query, rows)
	}

	require.Len(t, seen, 3, "untimed pagination lost rows")
}
