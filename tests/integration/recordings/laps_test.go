//go:build integration

package recordings_test

import (
	"bytes"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/testutil/fixtures"
	objectstorage "github.com/ericbutera/move/internal/testutil/storage"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
)

func TestLumberjackNativeLapSurvivesSavedStagesAndAPI(t *testing.T) {
	client := teststorage.Client(t)
	native := lumberjack(t, client)
	result := publishLaps(t, client, native)
	require.Equal(t, "ready", result.Status.Laps)
	require.Equal(t, 1, result.LapCount)
	require.Equal(t, []models.ActivityLap{lumberjackLap()}, result.Laps)
	require.Equal(t, new(16752736.0), native.Summary.Metrics.Energy)
	require.Equal(t, "recorded-lap", native.Laps[0].Metrics.Provenance["energy"])
	require.Equal(t, "recorded-lap", native.Laps[0].Metrics.Provenance["max_speed"])
}

func lumberjack(t *testing.T, client *ent.Client) activity.Recording {
	t.Helper()

	fixture, found := lo.Find(fixtures.Files(t, "rides"), func(item fixtures.Fixture) bool {
		return item.File == "rides/Lumberjack_100.fit"
	})
	require.True(t, found)
	data := fixtures.Read(t, fixture)
	source, err := objectstorage.Objects(t).WriteRawActivity(t.Context(), teststorage.User(t, client),
		"Lumberjack_100.fit", ".fit", data)
	require.NoError(t, err)
	native, err := fit.DecodeSamples(t.Context(), bytes.NewReader(data), source)
	require.NoError(t, err)

	return native
}

func lumberjackLap() models.ActivityLap {
	return models.ActivityLap{
		LapIndex: 0, Title: "Lap 1", DurationSeconds: new(35797.881), TimerSeconds: new(35794.062),
		DistanceM: new(161040.55), EnergyJ: new(16752736.0), AverageSpeedMPS: new(4.499), MaxSpeedMPS: new(14.015),
		AverageHeartRateBPM: new(151.0), MaxHeartRateBPM: new(179.0), AscentM: new(1236.0), DescentM: new(1175.0),
	}
}

func publishLaps(t *testing.T, client *ent.Client, native activity.Recording) models.ActivityAnalysis {
	t.Helper()

	repository := recordings.New(client)
	saved, reference := teststorage.CompleteRecording(t, repository, native)
	require.Equal(t, native.Laps, saved.Laps)
	recording.Summarize(&native)
	require.Equal(t, native.Summary, saved.Summary)
	teststorage.RequireRetainedRecording(t, repository, saved, reference)

	selected := activities.NewRepository(client)
	require.NoError(t, selected.Save(t.Context(), saved, reference))
	result, err := services.NewActivities(selected).Analysis(t.Context(), native.Source.UserID,
		models.AnalysisRequest{SessionPage: 1, ID: reference.ID, LapPage: 1, EffortPage: 1})
	require.NoError(t, err)
	repeated, err := teststorage.PublishRecording(t.Context(), repository, native)
	require.NoError(t, err)
	require.Equal(t, reference.RecordingID.String(), repeated)

	return result
}
