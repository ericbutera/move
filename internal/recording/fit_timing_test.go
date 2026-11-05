package recording_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/muktihari/fit/profile/basetype"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
	"github.com/stretchr/testify/require"
)

func timingSession() *mesgdef.Session {
	session := mesgdef.NewSession(nil)
	session.StartTime = time.Date(2026, time.November, 1, 13, 0, 0, 0, time.UTC)
	session.Timestamp = session.StartTime.Add(time.Minute)
	session.Sport = typedef.SportCycling
	session.TotalElapsedTime, session.TotalTimerTime, session.TotalMovingTime = 60000, 50000, 40000

	return session
}

func decodeTimedFIT(t *testing.T, session *mesgdef.Session, times ...time.Time) activity.Recording {
	t.Helper()
	result, err := fit.Decode(t.Context(), bytes.NewReader(encodeTimedFIT(t, session, times...)), source())
	require.NoError(t, err)

	return result
}

func timedFITMessages(session *mesgdef.Session, times ...time.Time) []proto.Message {
	id := mesgdef.NewFileId(nil)
	id.Type = typedef.FileActivity
	messages := make([]proto.Message, 0, len(times)+2)
	messages = append(messages, id.ToMesg(nil))

	for _, instant := range times {
		sample := mesgdef.NewRecord(nil)
		sample.Timestamp, sample.HeartRate = instant, 140
		messages = append(messages, sample.ToMesg(nil))
	}

	return append(messages, session.ToMesg(nil))
}

func encodeTimedFIT(t *testing.T, session *mesgdef.Session, times ...time.Time) []byte {
	t.Helper()

	return encodeFIT(t, timedFITMessages(session, times...))
}

func TestFITDeclaredEndIsIndependentOfWriteTimeAndMessageOrder(t *testing.T) {
	t.Parallel()

	for name, writeOffset := range map[string]time.Duration{
		"before start": -time.Hour, "at start": 0, "at end": time.Minute, "late write": time.Hour,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			session := timingSession()
			session.TotalElapsedTime = 60125

			session.Timestamp = session.StartTime.Add(writeOffset)
			for _, first := range []bool{false, true} {
				assertFITSummaryOrder(t, session, first)
			}
		})
	}
}

func assertFITSummaryOrder(t *testing.T, session *mesgdef.Session, first bool) {
	t.Helper()

	messages := timedFITMessages(session, session.StartTime, session.StartTime.Add(time.Minute))
	if first {
		messages = append([]proto.Message{messages[0], messages[len(messages)-1]}, messages[1:len(messages)-1]...)
	}

	value, err := fit.Decode(t.Context(), bytes.NewReader(encodeFIT(t, messages)), source())
	require.NoError(t, err)
	require.Equal(t, new(session.StartTime.Add(60125*time.Millisecond)), value.Summary.EndedAt)
	require.Equal(t, new(session.Timestamp), value.Timing.NativeTimestamp)
	require.Equal(t, "fit-session-elapsed", value.Timing.EndSource)
	require.False(t, value.Timing.BoundsConflict)
	require.False(t, value.Timing.ElapsedConflict)
}

func TestFITDeclaredIntervalPreservesOutsideObservations(t *testing.T) {
	t.Parallel()

	session := timingSession()
	first, last := session.StartTime.Add(-time.Second), session.StartTime.Add(90*time.Second)
	value := decodeTimedFIT(t, session, first, last)
	require.Equal(t, new(session.StartTime), value.Summary.StartedAt)
	require.Equal(t, new(session.StartTime.Add(time.Minute)), value.Summary.EndedAt)
	require.True(t, value.Timing.BoundsConflict)
	require.Equal(t, []*time.Time{new(first), new(last)}, []*time.Time{value.Samples[0].Time, value.Samples[1].Time})
	require.Equal(t, []*float64{new(60.0), new(50.0), new(40.0)},
		[]*float64{value.Summary.Metrics.Elapsed, value.Summary.Metrics.Timer, value.Summary.Metrics.Moving})
}

func TestFITMissingElapsedUsesSamplesInsteadOfWriteTime(t *testing.T) {
	t.Parallel()

	session := timingSession()
	session.TotalElapsedTime = basetype.Uint32Invalid
	session.Timestamp = session.StartTime.Add(time.Hour)
	value := decodeTimedFIT(t, session, session.StartTime, session.StartTime.Add(time.Minute))
	require.Equal(t, new(session.StartTime.Add(time.Minute)), value.Summary.EndedAt)
	require.Equal(t, new(session.Timestamp), value.Timing.NativeTimestamp)
	require.Equal(t, "sample-last", value.Timing.EndSource)
	require.Equal(t, "sample-span", value.Summary.Metrics.Provenance["elapsed"])
}

func TestFITMissingStartUsesExtremaWithoutReordering(t *testing.T) {
	t.Parallel()

	session := timingSession()
	start := session.StartTime
	session.StartTime = time.Time{}
	value := decodeTimedFIT(t, session, start.Add(10*time.Second), start, start.Add(90*time.Second))
	require.Equal(t, new(start), value.Summary.StartedAt)
	require.Equal(t, new(start.Add(90*time.Second)), value.Summary.EndedAt)
	require.Equal(t, new(start.Add(10*time.Second)), value.Samples[0].Time)
	require.Equal(t, "sample-first", value.Timing.StartSource)
	require.Equal(t, "sample-last", value.Timing.EndSource)
	require.True(t, value.Timing.ElapsedConflict)
}

func TestFITZeroElapsedAndSummaryOnlyTiming(t *testing.T) {
	t.Parallel()

	session := timingSession()
	value := decodeTimedFIT(t, session)
	require.Equal(t, new(session.StartTime.Add(time.Minute)), value.Summary.EndedAt)
	session.TotalElapsedTime = 0
	value = decodeTimedFIT(t, session)
	require.Equal(t, new(session.StartTime), value.Summary.EndedAt)
	require.Equal(t, new(0.0), value.Summary.Metrics.Elapsed)
	require.Equal(t, "fit-session-elapsed", value.Timing.EndSource)
}

func TestFITWriteTimestampCannotSupplyMissingTiming(t *testing.T) {
	t.Parallel()

	session := timingSession()
	session.StartTime = time.Time{}
	session.TotalElapsedTime = basetype.Uint32Invalid
	session.TotalTimerTime = basetype.Uint32Invalid
	session.TotalMovingTime = basetype.Uint32Invalid
	value := decodeTimedFIT(t, session)
	require.Nil(t, value.Summary.StartedAt)
	require.Nil(t, value.Summary.EndedAt)
	require.Nil(t, value.Summary.Metrics.Elapsed)
	require.Equal(t, new(session.Timestamp), value.Timing.NativeTimestamp)
}

func TestFITMissingWriteTimestampStillUsesDeclaredInterval(t *testing.T) {
	t.Parallel()

	session := timingSession()
	session.Timestamp = time.Time{}
	value := decodeTimedFIT(t, session, session.StartTime)
	require.Nil(t, value.Timing.NativeTimestamp)
	require.Equal(t, new(session.StartTime.Add(time.Minute)), value.Summary.EndedAt)
}
