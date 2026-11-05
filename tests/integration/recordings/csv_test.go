//go:build integration

package recordings_test

import (
	"bytes"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/services"
	stravarecording "github.com/ericbutera/move/internal/integrations/strava/recording"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	objectstorage "github.com/ericbutera/move/internal/testutil/storage"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func csvRecording(t *testing.T) (*ent.Client, *recordings.Repository, activity.Recording) {
	t.Helper()
	client := teststorage.Client(t)
	data := fixtures.StravaSummaryCSV()
	source, err := objectstorage.Objects(t).WriteRawActivity(t.Context(), teststorage.User(t, client),
		"summary.csv", activity.ExtensionCSV, data)
	require.NoError(t, err)
	value, err := stravarecording.DecodeCSV(bytes.NewReader(data), source)
	require.NoError(t, err)
	return client, recordings.New(client), value
}

func TestCSVSummaryRoundTripsWithoutObservationsAndReplaysStably(t *testing.T) {
	t.Parallel()
	_, repository, native := csvRecording(t)
	loaded, reference := teststorage.CompleteRecording(t, repository, native)
	require.Equal(t, native.Summary, loaded.Summary)
	require.Empty(t, loaded.Samples)
	require.Empty(t, loaded.Laps)
	require.Empty(t, loaded.Events)
	again, repeated := teststorage.CompleteRecording(t, repository, native)
	require.Equal(t, reference, repeated)
	require.Equal(t, loaded, again)
}

func TestCSVSummarySavedAPIHasNativeTotalsAndNoRoute(t *testing.T) {
	t.Parallel()
	client, repository, native := csvRecording(t)
	loaded, reference := teststorage.CompleteRecording(t, repository, native)
	summaries := activities.NewRepository(client)
	require.NoError(t, summaries.Save(t.Context(), loaded, reference))
	service := services.NewActivities(summaries)
	saved, err := service.Get(t.Context(), reference.UserID, reference.ID)
	require.NoError(t, err)
	require.Equal(t, native.Summary.Metrics, saved.Metrics)
	require.False(t, saved.HasRoute)
	route, err := service.Route(t.Context(), reference.UserID, reference.ID)
	require.NoError(t, err)
	require.Empty(t, route.Parts)
}
