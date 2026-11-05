//go:build integration

package activities_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/mapimages"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func putMapImage(t *testing.T, fixture analysisFixture, theme string) {
	t.Helper()
	_, err := fixture.client.ExecContext(t.Context(), "INSERT INTO activity_map_images(activity_id,recording_id,theme,png) VALUES($1,$2,$3,$4)", fixture.reference.ID, fixture.reference.RecordingID, theme, []byte("saved-preview"))
	require.NoError(t, err)
}

func assertMapImageReady(t *testing.T, fixture analysisFixture, expected bool) {
	t.Helper()
	ready, err := mapimages.New(fixture.client, nil).Ready(t.Context(), fixture.reference)
	require.NoError(t, err)
	require.Equal(t, expected, ready)
}

func TestMapImageReadyRequiresBothThemes(t *testing.T) {
	t.Parallel()
	fixture := newClimbFixture(t, 1)
	assertMapImageReady(t, fixture, false)
	putMapImage(t, fixture, "light")
	assertMapImageReady(t, fixture, false)
	putMapImage(t, fixture, "dark")
	assertMapImageReady(t, fixture, true)
}

func TestMapImageReadyRejectsUnselectedReferences(t *testing.T) {
	t.Parallel()
	fixture := newClimbFixture(t, 1)
	putMapImage(t, fixture, "light")
	putMapImage(t, fixture, "dark")
	for _, changed := range []activity.Reference{
		{ID: fixture.reference.ID, UserID: uuid.New(), RecordingID: fixture.reference.RecordingID, SHA256: fixture.reference.SHA256},
		{ID: fixture.reference.ID, UserID: fixture.reference.UserID, RecordingID: uuid.New(), SHA256: fixture.reference.SHA256},
		{ID: fixture.reference.ID, UserID: fixture.reference.UserID, RecordingID: fixture.reference.RecordingID, SHA256: strings.Repeat("b", 64)},
	} {
		ready, err := mapimages.New(fixture.client, nil).Ready(t.Context(), changed)
		require.NoError(t, err)
		require.False(t, ready)
	}
}

func TestMapImageReadyChecksTheActualRecordingChecksum(t *testing.T) {
	t.Parallel()
	fixture := newClimbFixture(t, 1)
	putMapImage(t, fixture, "light")
	putMapImage(t, fixture, "dark")
	_, err := fixture.client.ExecContext(t.Context(), "UPDATE recordings SET sha256=$2 WHERE id=$1", fixture.reference.RecordingID, strings.Repeat("b", 64))
	require.NoError(t, err)
	assertMapImageReady(t, fixture, false)
}
