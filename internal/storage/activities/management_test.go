//go:build integration

package activities_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/storage/uploadhistory"
	teststorage "github.com/ericbutera/move/internal/testutil/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestUserEditsSurviveReprocessingWithoutChangingTheOriginal(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	id := publishPresentation(t, client, owner, activity.SportMountainBike, "a")
	repository := activities.NewRepository(client)
	request := models.UpdateActivityRequest{ID: id, Body: models.ActivityPatch{
		Title: new("My ride"), LocationName: new("My place"), Description: new("My description"),
		PrivateNotes: new("My notes"), GearName: new("My bike"), Sport: new(models.SportFilter(activity.SportWalk)),
		ActivityType: new(activity.Race),
	}}
	_, err := repository.Update(t.Context(), other, request)
	require.ErrorIs(t, err, activity.ErrNotFound)
	updated, err := repository.Update(t.Context(), owner, request)
	require.NoError(t, err)
	require.Equal(t, "My ride", updated.Title)
	require.Equal(t, activity.SportWalk, updated.Sport)
	require.Equal(t, "My notes", updated.PrivateNotes)
	require.Equal(t, "My bike", updated.GearName)
	require.Equal(t, activity.Race, updated.ActivityType)
	require.ErrorIs(t, repository.Delete(t.Context(), other, id), activity.ErrNotFound)

	row, err := client.Activity.Get(t.Context(), id)
	require.NoError(t, err)

	source := activity.Import{UserID: owner, SHA256: strings.Repeat("a", 64), RawActivity: "file:///a"}
	stored := recordings.New(client)
	value, _, err := stored.Read(t.Context(), source, row.RecordingID.String())
	require.NoError(t, err)
	require.Equal(t, "Recorded ride", value.Summary.Title)
	require.Equal(t, activity.SportMountainBike, value.Summary.Sport)

	value.ParserVersion++
	next, err := teststorage.PublishRecording(t.Context(), stored, value)
	require.NoError(t, err)
	value, reference, err := stored.Summary(t.Context(), source, next)
	require.NoError(t, err)
	require.NoError(t, repository.Save(t.Context(), value, reference))
	updated, err = repository.Detail(t.Context(), owner, id)
	require.NoError(t, err)
	require.Equal(t, "My ride", updated.Title)
	require.Equal(t, activity.SportWalk, updated.Sport)
	require.Equal(t, "My description", updated.Description)
	require.Equal(t, "My place", *updated.LocationName)
	_, err = repository.Update(t.Context(), owner, models.UpdateActivityRequest{
		ID:   id,
		Body: models.ActivityPatch{LocationName: new("")},
	})
	require.NoError(t, err)
	updated, err = repository.Detail(t.Context(), owner, id)
	require.NoError(t, err)
	require.Nil(t, updated.LocationName)
}

func TestDeletionHidesAllReadsAndCannotBeReversedByLateIngestion(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	id := publishPresentation(t, client, owner, activity.SportMountainBike, "a")
	repository := activities.NewRepository(client)
	history := uploadhistory.New(client)
	receipt := activity.Upload{
		ID: uuid.New(), Filename: "ride.fit", SizeBytes: 42,
		CreatedAt: time.Now().UTC(), Status: "queued",
	}
	require.NoError(t, history.Create(t.Context(), owner, receipt))
	require.NoError(t, history.Update(t.Context(), activity.UploadOutcome{
		ID: receipt.ID, Owner: owner, Status: "completed", ActivityID: &id,
	}))
	late := receipt
	late.ID = uuid.New()
	require.NoError(t, history.Create(t.Context(), owner, late))
	require.NoError(t, repository.Delete(t.Context(), owner, id))
	_, err := repository.Detail(t.Context(), owner, id)
	require.ErrorIs(t, err, activity.ErrNotFound)
	_, err = services.NewActivities(repository).Route(t.Context(), owner, id)
	require.ErrorIs(t, err, activity.ErrNotFound)
	rows, err := repository.FindPage(t.Context(), owner, models.ListRequest{Limit: 10})
	require.NoError(t, err)
	require.Empty(t, rows)

	source := activity.Import{UserID: owner, SHA256: strings.Repeat("a", 64), RawActivity: "file:///a"}
	stored := recordings.New(client)
	row, err := client.Activity.Get(t.Context(), id)
	require.NoError(t, err)
	value, _, err := stored.Read(t.Context(), source, row.RecordingID.String())
	require.NoError(t, err)

	value.ParserVersion++
	next, err := teststorage.PublishRecording(t.Context(), stored, value)
	require.NoError(t, err)
	value, reference, err := stored.Summary(t.Context(), source, next)
	require.NoError(t, err)
	require.NoError(t, repository.Save(t.Context(), value, reference))
	_, err = repository.Detail(t.Context(), owner, id)
	require.ErrorIs(t, err, activity.ErrNotFound)
	parts, err := stored.WithinBounds(t.Context(), owner, recordings.Bounds{West: -83, East: -81, South: 34, North: 36})
	require.NoError(t, err)
	require.Empty(t, parts)
	require.NoError(t, history.Update(t.Context(), activity.UploadOutcome{
		ID: late.ID, Owner: owner, Status: "completed", ActivityID: &id,
	}))
	receipts, err := history.FindPage(t.Context(), owner, models.UploadListRequest{Limit: 25})
	require.NoError(t, err)
	require.Len(t, receipts, 2)

	for _, saved := range receipts {
		require.Nil(t, saved.ActivityID)
	}
}
