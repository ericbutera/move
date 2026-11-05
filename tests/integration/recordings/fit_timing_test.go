//go:build integration

package recordings_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/ericbutera/move/internal/testutil/fitfixtures"
	objectstorage "github.com/ericbutera/move/internal/testutil/storage"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
	"github.com/stretchr/testify/require"
)

func TestFITSummaryWriteTimeAndDeclaredEndSurviveSavedReads(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	value := summaryFirstFIT(t, client, true)
	saved, reference := teststorage.CompleteRecording(t, recordings.New(client), value)
	require.Equal(t, value.Timing, saved.Timing)
	require.Equal(t, value.Sessions, saved.Sessions)
	require.Equal(t, value.Laps, saved.Laps)
	selected := activities.NewRepository(client)
	require.NoError(t, selected.Save(t.Context(), saved, reference))
	detail, err := selected.Get(t.Context(), reference.UserID, reference.ID)
	require.NoError(t, err)
	require.Equal(t, new(value.Summary.StartedAt.Add(1234*time.Millisecond)), detail.EndedAt)
}

func TestFITWriteTimestampAloneDoesNotBecomeActivityTiming(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	value := summaryFirstFIT(t, client, false)
	saved, _ := teststorage.CompleteRecording(t, recordings.New(client), value)
	require.Equal(t, value.Timing, saved.Timing)
	require.NotNil(t, saved.Timing.NativeTimestamp)
	require.Nil(t, saved.Summary.StartedAt)
	require.Nil(t, saved.Summary.EndedAt)
}

func summaryFirstFIT(t *testing.T, client *ent.Client, timed bool) activity.Recording {
	t.Helper()
	start := time.Date(2026, time.November, 1, 13, 0, 0, 0, time.UTC)
	session := mesgdef.NewSession(nil)
	session.Timestamp, session.TotalElapsedTime, session.Sport = start.Add(-time.Hour), 1234, typedef.SportCycling
	lap := mesgdef.NewLap(nil)
	lap.Timestamp, lap.TotalElapsedTime = session.Timestamp, session.TotalElapsedTime
	if timed {
		session.StartTime, lap.StartTime = start, start
	}
	id := mesgdef.NewFileId(nil)
	id.Type = typedef.FileActivity
	data := fitfixtures.Encode(t, []proto.Message{id.ToMesg(nil), session.ToMesg(nil), lap.ToMesg(nil)})
	source, err := objectstorage.Objects(t).WriteRawActivity(t.Context(), teststorage.User(t, client),
		"summary-first.fit", ".fit", data)
	require.NoError(t, err)
	value, err := fit.DecodeSamples(t.Context(), bytes.NewReader(data), source)
	require.NoError(t, err)
	return value
}
