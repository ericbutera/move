//go:build integration

package recordings_test

import (
	"bytes"
	"os"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/recording/tcx"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	objectstorage "github.com/ericbutera/move/internal/testutil/storage"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestTCXLapsSurviveStagesChecksumsAndSavedAPIReads(t *testing.T) {
	client, source, native := nativeTCX(t)
	repository := recordings.New(client)
	saved, reference := teststorage.CompleteRecording(t, repository, native)
	require.Equal(t, native.Laps, saved.Laps)
	recording.Summarize(&native)
	require.Equal(t, native.Summary, saved.Summary)
	teststorage.RequireRetainedRecording(t, repository, saved, reference)

	selected := activities.NewRepository(client)
	require.NoError(t, selected.Save(t.Context(), saved, reference))
	result, err := services.NewActivities(selected).Analysis(t.Context(), source.UserID,
		models.AnalysisRequest{ID: reference.ID, LapPage: 1, EffortPage: 1})
	require.NoError(t, err)
	require.Len(t, result.Laps, 2)
	require.Equal(t, expectedTCXLap(), result.Laps[0])
	repeated, err := teststorage.PublishRecording(t.Context(), repository, native)
	require.NoError(t, err)
	require.Equal(t, reference.RecordingID.String(), repeated)
}

func nativeTCX(t *testing.T) (*ent.Client, activity.Import, activity.Recording) {
	t.Helper()

	client := teststorage.Client(t)
	data, err := os.ReadFile("../../../internal/recording/testdata/laps.tcx")
	require.NoError(t, err)
	source, err := objectstorage.Objects(t).WriteRawActivity(t.Context(), teststorage.User(t, client),
		"laps.tcx", ".tcx", data)
	require.NoError(t, err)
	native, err := tcx.DecodeSamples(bytes.NewReader(data), source)
	require.NoError(t, err)

	return client, source, native
}

func expectedTCXLap() models.ActivityLap {
	return models.ActivityLap{
		LapIndex: 0, Title: "Lap 1", DurationSeconds: new(20.0), TimerSeconds: new(10.0),
		DistanceM: new(100.0), EnergyJ: new(41840.0), AverageSpeedMPS: new(10.0), MaxSpeedMPS: new(12.0),
		AverageHeartRateBPM: new(120.0), MaxHeartRateBPM: new(150.0),
		AverageCadenceRPM: new(80.0), MaxCadenceRPM: new(90.0), AveragePowerW: new(100.0), MaxPowerW: new(200.0),
	}
}
