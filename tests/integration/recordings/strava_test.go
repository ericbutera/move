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

func appRecording(t *testing.T) (*ent.Client, *recordings.Repository, activity.Recording) {
	t.Helper()
	client := teststorage.Client(t)
	data := fixtures.StravaAppUpload()
	source, err := objectstorage.Objects(t).WriteRawActivity(t.Context(), teststorage.User(t, client), "app.json", activity.ExtensionJSON, data)
	require.NoError(t, err)
	value, err := stravarecording.Decode(bytes.NewReader(data), source)
	require.NoError(t, err)
	return client, recordings.New(client), value
}

func TestAppJSONKeepsExactObservationsAndEventsThroughSavedStages(t *testing.T) {
	t.Parallel()
	_, repository, native := appRecording(t)
	loaded, reference := teststorage.CompleteRecording(t, repository, native)
	require.Equal(t, native.Samples, loaded.Samples)
	require.Equal(t, native.Events, loaded.Events)
	require.Equal(t, native.Source, loaded.Source)
	again, repeated := teststorage.CompleteRecording(t, repository, native)
	require.Equal(t, reference, repeated)
	require.Equal(t, loaded, again)
}

func TestAppJSONSavedAPIUsesNativeTotalsAndPauseBoundedRoute(t *testing.T) {
	t.Parallel()
	client, repository, native := appRecording(t)
	loaded, reference := teststorage.CompleteRecording(t, repository, native)
	summaries := activities.NewRepository(client)
	require.NoError(t, summaries.Save(t.Context(), loaded, reference))
	service := services.NewActivities(summaries)
	saved, err := service.Get(t.Context(), reference.UserID, reference.ID)
	require.NoError(t, err)
	require.Equal(t, new(30.0), saved.Metrics.Distance)
	require.Equal(t, new(12.0), saved.Metrics.Elapsed)
	require.Equal(t, new(5.0), saved.Metrics.Timer)
	require.Nil(t, saved.Metrics.Moving)
	route, err := service.Route(t.Context(), reference.UserID, reference.ID)
	require.NoError(t, err)
	require.Len(t, route.Parts, 2)
}
