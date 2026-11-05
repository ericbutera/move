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

func encodeTimedFIT(t *testing.T, session *mesgdef.Session, times ...time.Time) []byte {
	t.Helper()

	id := mesgdef.NewFileId(nil)

	id.Type = typedef.FileActivity

	messages := make([]proto.Message, 0, len(times)+2)

	messages = append(messages, id.ToMesg(nil))

	for _, instant := range times {
		sample := mesgdef.NewRecord(nil)

		sample.Timestamp = instant

		if instant.IsZero() {
			sample.HeartRate = 140
		}

		messages = append(messages, sample.ToMesg(nil))
	}

	messages = append(messages, session.ToMesg(nil))

	return encodeFIT(t, messages)
}

func TestFITEqualBoundsUseRecordedElapsedAndRetainNativeEnd(t *testing.T) {
	t.Parallel()

	session := timingSession()

	session.Timestamp = session.StartTime

	result := decodeTimedFIT(t, session, session.StartTime, session.StartTime.Add(59*time.Second))
	require.Equal(t, new(session.StartTime.Add(time.Minute)), result.Summary.EndedAt)
	require.Equal(t, new(session.Timestamp), result.Timing.NativeEndedAt)
	require.Equal(t, "fit-session-elapsed", result.Timing.EndSource)
	require.True(t, result.Timing.ElapsedConflict)
	require.True(t, result.Timing.BoundsConflict)
	require.Equal(t, new(60.0), result.Summary.Metrics.Elapsed)
	require.Equal(t, new(50.0), result.Summary.Metrics.Timer)
	require.Equal(t, new(40.0), result.Summary.Metrics.Moving)
	require.Equal(t, "recorded-session", result.Summary.Metrics.Provenance["elapsed"])
	require.Equal(t, new(session.StartTime.Add(59*time.Second)), result.Samples[1].Time)
}

func TestFITEqualBoundsUseObservedEndWhenElapsedIsMissingOrContradictory(t *testing.T) {
	t.Parallel()

	for _, elapsed := range []uint32{basetype.Uint32Invalid, 10000} {
		t.Run(time.Duration(elapsed).String(), func(t *testing.T) {
			t.Parallel()

			session := timingSession()

			session.Timestamp, session.TotalElapsedTime = session.StartTime, elapsed

			result := decodeTimedFIT(t, session, session.StartTime, session.StartTime.Add(time.Minute))
			require.Equal(t, new(session.StartTime.Add(time.Minute)), result.Summary.EndedAt)
			require.Equal(t, new(session.Timestamp), result.Timing.NativeEndedAt)
			require.Equal(t, "sample-last-invalid-fit-end", result.Timing.EndSource)

			if elapsed == basetype.Uint32Invalid {
				require.Equal(t, new(60.0), result.Summary.Metrics.Elapsed)
				require.Equal(t, "sample-span", result.Summary.Metrics.Provenance["elapsed"])
			} else {
				require.Equal(t, new(10.0), result.Summary.Metrics.Elapsed)
				require.True(t, result.Timing.ElapsedConflict)
			}
		})
	}
}

func TestFITEqualBoundsUseElapsedWithoutSamplesAndKeepZeroWithoutEvidence(t *testing.T) {
	t.Parallel()

	session := timingSession()

	session.Timestamp = session.StartTime

	result := decodeTimedFIT(t, session)
	require.Equal(t, new(session.StartTime.Add(time.Minute)), result.Summary.EndedAt)
	require.Equal(t, "fit-session-elapsed", result.Timing.EndSource)

	session.TotalElapsedTime, session.TotalTimerTime, session.TotalMovingTime = 0, 0, 0

	result = decodeTimedFIT(t, session, session.StartTime)
	require.Equal(t, new(session.StartTime), result.Summary.EndedAt)
	require.Equal(t, "fit-session", result.Timing.EndSource)
	require.False(t, result.Timing.ElapsedConflict)
	require.Equal(t, new(0.0), result.Summary.Metrics.Elapsed)
}

func TestFITMissingBoundsUseSampleBoundsWithoutReorderingObservations(t *testing.T) {
	t.Parallel()

	session := timingSession()

	start := session.StartTime

	session.StartTime, session.Timestamp = time.Time{}, time.Time{}

	session.TotalElapsedTime = basetype.Uint32Invalid

	result := decodeTimedFIT(t, session, start.Add(10*time.Second), start, start.Add(time.Minute))
	require.Equal(t, new(start), result.Summary.StartedAt)
	require.Equal(t, new(start.Add(time.Minute)), result.Summary.EndedAt)
	require.Nil(t, result.Timing.NativeStartedAt)
	require.Nil(t, result.Timing.NativeEndedAt)
	require.Equal(t, "sample-first", result.Timing.StartSource)
	require.Equal(t, "sample-last", result.Timing.EndSource)
	require.Equal(t, new(start.Add(10*time.Second)), result.Samples[0].Time)
}

func TestFITValidBoundsPreserveLateFinalizationAndReportConflicts(t *testing.T) {
	t.Parallel()

	session := timingSession()

	session.Timestamp = session.StartTime.Add(90 * time.Second)

	result := decodeTimedFIT(t, session, session.StartTime.Add(10*time.Second))
	require.Equal(t, new(session.Timestamp), result.Summary.EndedAt)
	require.Equal(t, "fit-session", result.Timing.EndSource)
	require.True(t, result.Timing.ElapsedConflict)

	first := session.StartTime.Add(-time.Second)

	result = decodeTimedFIT(t, session, first, session.StartTime.Add(time.Minute))
	require.Equal(t, new(session.StartTime), result.Summary.StartedAt)
	require.True(t, result.Timing.BoundsConflict, "a supplied start after a sample needs recorded conflict evidence")
}

func TestFITWithoutTimingStaysUntimed(t *testing.T) {
	t.Parallel()

	session := timingSession()

	session.StartTime, session.Timestamp = time.Time{}, time.Time{}

	session.TotalElapsedTime = basetype.Uint32Invalid

	session.TotalTimerTime = basetype.Uint32Invalid

	session.TotalMovingTime = basetype.Uint32Invalid

	result := decodeTimedFIT(t, session)
	require.Nil(t, result.Summary.StartedAt)
	require.Nil(t, result.Summary.EndedAt)
	require.Nil(t, result.Summary.Metrics.Elapsed)
	require.Nil(t, result.Summary.Metrics.Timer)
	require.Nil(t, result.Summary.Metrics.Moving)
}

func TestFITEqualBoundsPreserveElapsedMillisecondPrecision(t *testing.T) {
	t.Parallel()

	session := timingSession()

	session.Timestamp = session.StartTime

	session.TotalElapsedTime = 4061061

	result := decodeTimedFIT(t, session, session.StartTime, session.StartTime.Add(4061*time.Second))
	require.Equal(t, new(session.StartTime.Add(4061061*time.Millisecond)), result.Summary.EndedAt)
	require.Equal(t, new(4061.061), result.Summary.Metrics.Elapsed)
}

func TestFITEndBeforeStartRemainsInvalid(t *testing.T) {
	t.Parallel()

	session := timingSession()

	session.Timestamp = session.StartTime.Add(-time.Second)

	_, err := fit.Decode(t.Context(), bytes.NewReader(encodeTimedFIT(t, session, session.StartTime)), source())
	require.ErrorIs(t, err, activity.ErrInvalidRecording)
}
