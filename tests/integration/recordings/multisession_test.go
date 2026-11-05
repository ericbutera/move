//go:build integration

package recordings_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/testutil/fitfixtures"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/stretchr/testify/require"
)

func TestMultisessionFITPublishesStableParentAndSavedLegs(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	saved, reference := teststorage.NativeSessions(t, client, fitfixtures.Sessions())
	require.Equal(t, activity.SportMultisport, saved.Summary.Sport)
	require.Equal(t, new(500.0), saved.Summary.Metrics.Distance)
	teststorage.RequireRetainedRecording(t, recordings.New(client), saved, reference)
	request, err := (models.AnalysisRequest{ID: reference.ID}).Prepare()
	require.NoError(t, err)
	analysis, err := activities.NewRepository(client).Analysis(t.Context(), reference.UserID, request, reference.RecordingID)
	require.NoError(t, err)
	require.Equal(t, 2, analysis.SessionCount)
	require.Equal(t, []activity.Sport{activity.SportRide, activity.SportRun}, []activity.Sport{analysis.Sessions[0].Sport, analysis.Sessions[1].Sport})
	require.True(t, analysis.Sessions[1].BoundsConflict)
}

func TestSavedSessionPagesAreBoundedAndOwnerScoped(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	file := fitfixtures.Sessions()
	original := *file.Sessions[0]
	file.Records, file.Events, file.Laps = nil, nil, nil
	file.Sessions = nil
	for i := range 27 {
		session := mesgdef.NewSession(nil)
		*session = original
		session.StartTime = original.StartTime.Add(time.Duration(i) * time.Minute)
		session.FirstLapIndex, session.NumLaps = 0, 0
		file.Sessions = append(file.Sessions, session)
	}
	file.Activity.NumSessions = 27
	file.Activity.TotalTimerTime = 27 * 50000
	_, reference := teststorage.NativeSessions(t, client, file)
	request, err := (models.AnalysisRequest{ID: reference.ID, SessionPage: 2}).Prepare()
	require.NoError(t, err)
	repository := activities.NewRepository(client)
	page, err := repository.Analysis(t.Context(), reference.UserID, request, reference.RecordingID)
	require.NoError(t, err)
	require.Equal(t, 27, page.SessionCount)
	require.Len(t, page.Sessions, 2)
	require.Equal(t, 25, page.Sessions[0].SessionIndex)
	_, err = repository.Analysis(t.Context(), teststorage.User(t, client), request, reference.RecordingID)
	require.ErrorIs(t, err, activity.ErrNotFound)
}
