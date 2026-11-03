package recording_test

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/muktihari/fit/encoder"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/muktihari/fit/proto"
	"github.com/stretchr/testify/require"
)

func syntheticFIT(t *testing.T, sessions int) []byte {
	t.Helper()

	start := time.Date(2026, time.November, 1, 13, 0, 0, 0, time.UTC)
	id := mesgdef.NewFileId(nil)
	id.Type = typedef.FileActivity
	session := mesgdef.NewSession(nil)
	session.StartTime, session.Timestamp = start, start.Add(time.Minute)
	session.Sport, session.SubSport = typedef.SportCycling, typedef.SubSportVirtualActivity
	session.TotalDistance, session.TotalElapsedTime, session.TotalTimerTime = 12345, 60000, 50000
	session.AvgHeartRate, session.MaxHeartRate = 145, 165
	session.AvgCadence, session.MaxCadence = 80, 100
	session.AvgPower, session.MaxPower = 210, 400
	session.EnhancedAvgSpeed, session.EnhancedMaxSpeed = 5000, 10000
	record := mesgdef.NewRecord(nil)
	record.Timestamp, record.HeartRate, record.Power = start, 140, 230
	record.Distance = 0
	lap := mesgdef.NewLap(nil)
	lap.StartTime, lap.Timestamp = session.StartTime, session.Timestamp
	event := mesgdef.NewEvent(nil)
	event.Timestamp, event.Event, event.EventType = start, typedef.EventTimer, typedef.EventTypeStart

	messages := make([]proto.Message, 0, 4+sessions)

	messages = append(messages, id.ToMesg(nil), record.ToMesg(nil), lap.ToMesg(nil), event.ToMesg(nil))
	for range sessions {
		messages = append(messages, session.ToMesg(nil))
	}

	return encodeFIT(t, messages)
}

func encodeFIT(t *testing.T, messages []proto.Message) []byte {
	t.Helper()

	var data bytes.Buffer
	if err := encoder.New(&data).Encode(&proto.FIT{Messages: messages}); err != nil {
		t.Fatal(err)
	}

	return data.Bytes()
}

func TestFITSummaryAndMissingSensors(t *testing.T) {
	t.Parallel()

	result, err := fit.Decode(t.Context(), bytes.NewReader(syntheticFIT(t, 1)), source())
	require.NoError(t, err)

	assertTime(t, result.Summary.StartedAt, "2026-11-01T13:00:00Z")

	if result.Summary.Title != "Morning ride" ||
		result.Summary.Context.Virtual == nil ||
		!*result.Summary.Context.Virtual {
		t.Fatalf("lost title/context: %+v", result.Summary)
	}

	require.Len(t, result.Laps, 1)
	require.Len(t, result.Events, 1)
	require.Len(t, result.Samples, 1)
	sample := result.Samples[0]
	require.Nil(t, sample.Latitude)
	require.Nil(t, sample.Cadence)
	require.NotNil(t, sample.HeartRate)
	require.InDelta(t, 140.0, *sample.HeartRate, 0.00001)
	assertFITMetrics(t, result.Summary.Metrics)
	require.InDelta(t, 145.0, *result.Summary.Metrics.AverageHeartRate, 1e-9)
	require.InDelta(t, 5.0, *result.Summary.Metrics.AverageSpeed, 1e-9)
	require.InDelta(t, 400.0, *result.Summary.Metrics.MaxPower, 1e-9)
	require.Equal(t, "recorded-session", result.Summary.Metrics.Provenance["average_heart_rate"])
}

func assertFITMetrics(t *testing.T, metrics activity.Metrics) {
	t.Helper()

	if metrics.Distance == nil || *metrics.Distance != 123.45 || metrics.Elapsed == nil || *metrics.Elapsed != 60 ||
		metrics.Timer == nil || *metrics.Timer != 50 || metrics.Moving != nil {
		t.Fatalf("totals lost: %+v", metrics)
	}
}

func TestInvalidFIT(t *testing.T) {
	t.Parallel()
	valid := syntheticFIT(t, 1)
	corrupt := bytes.Clone(valid)

	corrupt[len(corrupt)-1] ^= 0xff
	for name, data := range map[string][]byte{
		"CRC": corrupt, "truncated": valid[:len(valid)-4], "multiple sessions": syntheticFIT(t, 2),
		"chained": append(bytes.Clone(valid), valid...), "XML": []byte(`<gpx/>`),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := fit.Decode(t.Context(), bytes.NewReader(data), source())
			if !errors.Is(err, activity.ErrInvalidRecording) {
				t.Fatalf("expected invalid FIT: %v", err)
			}
		})
	}
}
