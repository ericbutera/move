//go:build integration

package activities_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording/gpx"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/recordings"
	teststorage "github.com/ericbutera/move/internal/testutil/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// This focused persistence check uses a disposable database, never either application database.
func TestSavedRecordingReadAndReprocess(t *testing.T) {
	t.Parallel()

	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	repository := activities.NewRepository(client)

	storage := teststorage.Objects(t)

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

	assertReprocess(t, client, repository, normalized, source, uri)
	assertPagination(t, client, repository, owner, other)
}

func assertReprocess(t *testing.T,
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

	recording.ParserVersion = old.ParserVersion + 1
	recording.Summary.Title = "New parsed title"

	newerID, err := teststorage.PublishRecording(t.Context(), storage, recording)
	require.NoError(t, err)

	newer := old
	newer.RecordingID, newer.ParserVersion = uuid.MustParse(newerID), recording.ParserVersion

	_, newer, err = storage.Read(t.Context(), source, newerID)
	require.NoError(t, err)

	if err := repository.Save(t.Context(), recording, newer); err != nil {
		t.Fatal(err)
	}

	recording.ParserVersion, recording.Summary.Title = old.ParserVersion, "Late old result"
	if err := repository.Save(t.Context(), recording, old); err != nil {
		t.Fatal(err)
	}

	if err := repository.Resolve(t.Context(), old, "Stale place", "test-geocoder"); err != nil {
		t.Fatal(err)
	}

	row, err := client.Activity.Get(t.Context(), old.ID)
	require.NoError(t, err)

	saved, err := repository.Get(t.Context(), source.UserID, old.ID)
	if err != nil || saved.Title != "My title" || saved.LocationName == nil || *saved.LocationName != "My place" ||
		row.ParserVersion != newer.ParserVersion || row.RecordingID.String() != newerID || row.ResolvedLocationName != nil {
		t.Fatalf("late output or parser overwrote edits/current version: %+v %v", row, err)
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
		recording := activity.Recording{
			Source: source.Descriptor(),
			Summary: activity.Summary{
				Title: "Untimed", StartedAt: start,
				Sport: activity.SportUnknown,
			},
			Kind: activity.KindActivity, SchemaVersion: activity.SchemaVersion, ParserVersion: activity.ParserVersion,
		}

		id, err := teststorage.PublishRecording(t.Context(), recordings.New(client), recording)
		require.NoError(t, err)

		_, reference, err := recordings.New(client).Summary(t.Context(), source, id)
		require.NoError(t, err)

		if err := repository.Save(t.Context(), recording, reference); err != nil {
			t.Fatal(err)
		}
	}

	empty, err := activity.NewService(repository).List(t.Context(), other, activity.PageRequest{Limit: 1})
	if err != nil || len(empty.Activities) != 0 {
		t.Fatal("cross-owner list accepted")
	}

	seen, cursor := map[uuid.UUID]bool{}, ""
	for range 3 {
		page, err := activity.NewService(repository).List(t.Context(), owner, activity.PageRequest{Limit: 1, Cursor: cursor})
		if err != nil || len(page.Activities) != 1 {
			t.Fatalf("page lost: %+v %v", page, err)
		}

		id := page.Activities[0].ID
		if seen[id] {
			t.Fatal("cursor duplicated activity")
		}

		seen[id] = true

		if page.NextCursor == nil {
			break
		}

		cursor = *page.NextCursor
	}

	if len(seen) != 3 {
		t.Fatalf("untimed pagination lost rows: %d", len(seen))
	}

	if _,
		err := activity.NewService(repository).List(t.Context(),
		owner,
		activity.PageRequest{Cursor: "bad"}); !errors.Is(err,
		activity.ErrInvalidCursor) {
		t.Fatal("invalid cursor accepted")
	}
}
