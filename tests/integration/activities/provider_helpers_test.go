//go:build integration

package activities_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type providerActivity struct {
	client     *ent.Client
	repository *activities.Repository
	original   activity.Recording
	first      activity.Reference
}

func newProviderActivity(t *testing.T) providerActivity {
	t.Helper()

	client := teststorage.Client(t)
	original, first := teststorage.CompleteRecording(t, recordings.New(client),
		providerRecording(teststorage.User(t, client), "a"))
	repository := activities.NewRepository(client)
	require.NoError(t, repository.Save(t.Context(), original, first))

	return providerActivity{client: client, repository: repository, original: original, first: first}
}

func providerRecording(owner uuid.UUID, hash string) activity.Recording {
	return activity.Recording{
		Kind: activity.KindActivity,
		Source: activity.Source{
			UserID: owner, Source: "strava", SourceID: "12", SHA256: strings.Repeat(hash, 64),
			RawActivity: "file:///" + hash + ".json", OriginalFilename: "strava-12.json",
		},
		Summary: activity.Summary{
			Title: "Provider ride", Sport: activity.SportRide,
			StartedAt: new(time.Date(2026, time.November, 1, 12, 0, 0, 0, time.UTC)),
			Metrics:   activity.Metrics{Moving: new(3600.0)},
		},
	}
}

func (fixture providerActivity) capture(t *testing.T, hash string) (activity.Recording, activity.Reference) {
	t.Helper()

	value, reference := teststorage.CompleteRecording(t, recordings.New(fixture.client),
		providerRecording(fixture.first.UserID, hash))
	require.Equal(t, fixture.first.ID, reference.ID)
	require.NotEqual(t, fixture.first.RecordingID, reference.RecordingID)

	return value, reference
}

func (fixture providerActivity) reprocess(t *testing.T, moving float64) activity.Reference {
	t.Helper()

	replacement := fixture.original
	replacement.SnapshotID = uuid.New()
	replacement.Summary.Metrics.Moving = &moving
	updated, next := teststorage.CompleteRecording(t, recordings.New(fixture.client), replacement)
	require.NoError(t, fixture.repository.Replace(t.Context(), updated, next, fixture.first))

	return next
}

func (fixture providerActivity) requireSelection(t *testing.T, reference activity.Reference) *ent.Activity {
	t.Helper()

	selected, err := fixture.client.Activity.Get(t.Context(), fixture.first.ID)
	require.NoError(t, err)
	require.Equal(t, reference.RecordingID, selected.RecordingID)
	require.Equal(t, reference.SHA256, selected.RecordingSha256)

	return selected
}

func (fixture providerActivity) details(t *testing.T) models.ActivityDetails {
	t.Helper()

	details, err := fixture.repository.Detail(t.Context(), fixture.first.UserID, fixture.first.ID)
	require.NoError(t, err)

	return details
}
