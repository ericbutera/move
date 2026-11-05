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

func TestFITRetainsCompleteNativeLapMetrics(t *testing.T) {
	t.Parallel()

	lap := nativeLap()
	result := decodeLaps(t, lap)
	require.Equal(t, expectedFITLapMetrics(), result.Laps[0].Metrics)
	require.Equal(t, new(lap.StartTime), result.Laps[0].StartedAt)
	require.Equal(t, new(lap.StartTime.Add(60125*time.Millisecond)), result.Laps[0].EndedAt)
	require.Equal(t, new(lap.Timestamp), result.Laps[0].NativeTimestamp)
	require.Equal(t, new(418400.0), result.Summary.Metrics.Energy)
	require.Equal(t, "recorded-session", result.Summary.Metrics.Provenance["energy"])
	require.Equal(t, new(80.5), result.Summary.Metrics.AverageCadence)
	require.Equal(t, new(100.25), result.Summary.Metrics.MaxCadence)
	require.Equal(t, new(0.0), result.Summary.Metrics.AverageSpeed)
	require.Equal(t, new(12.0), result.Summary.Metrics.MaxSpeed)
}

func TestFITMissingLapDeclarationsStayMissing(t *testing.T) {
	t.Parallel()

	lap := mesgdef.NewLap(nil)
	lap.TotalWork, lap.AvgFractionalCadence = 100000, 64
	result := decodeLaps(t, lap)
	require.Equal(t, activity.Metrics{Provenance: map[string]string{}}, result.Laps[0].Metrics)
}

func TestFITLapZeroDeclarationsAndLegacySpeed(t *testing.T) {
	t.Parallel()

	lap := mesgdef.NewLap(nil)
	lap.TotalCalories, lap.TotalTimerTime, lap.AvgPower, lap.AvgCadence = 0, 0, 0, 0
	lap.AvgSpeed, lap.MaxSpeed = 5000, 10000
	metrics := decodeLaps(t, lap).Laps[0].Metrics
	require.Equal(t, []*float64{new(0.0), new(0.0), new(0.0), new(0.0), new(5.0), new(10.0)},
		[]*float64{
			metrics.Energy, metrics.Timer, metrics.AveragePower, metrics.AverageCadence,
			metrics.AverageSpeed, metrics.MaxSpeed,
		})
	require.Nil(t, metrics.Elapsed)
	require.Nil(t, metrics.Moving)
	require.Equal(t, "recorded-lap", metrics.Provenance["energy"])
}

func TestFITEnhancedZeroSpeedWinsOverLegacy(t *testing.T) {
	t.Parallel()

	lap := nativeLap()
	lap.EnhancedAvgSpeed, lap.EnhancedMaxSpeed = 0, 0
	metrics := decodeLaps(t, lap).Laps[0].Metrics
	require.Equal(t, new(0.0), metrics.AverageSpeed)
	require.Equal(t, new(0.0), metrics.MaxSpeed)
}

func TestFITCadenceWithoutFractionKeepsWholeValue(t *testing.T) {
	t.Parallel()

	lap := nativeLap()
	lap.AvgFractionalCadence, lap.MaxFractionalCadence = basetype.Uint8Invalid, basetype.Uint8Invalid
	metrics := decodeLaps(t, lap).Laps[0].Metrics
	require.Equal(t, new(80.0), metrics.AverageCadence)
	require.Equal(t, new(100.0), metrics.MaxCadence)
}

func nativeLap() *mesgdef.Lap {
	lap := mesgdef.NewLap(nil)
	session := timingSession()
	lap.StartTime, lap.Timestamp = session.StartTime, session.Timestamp
	lap.TotalDistance, lap.TotalElapsedTime, lap.TotalTimerTime, lap.TotalMovingTime = 12345, 60125, 50250, 40000
	lap.TotalAscent, lap.TotalDescent, lap.TotalCalories, lap.TotalWork = 10, 8, 20, 999
	lap.EnhancedAvgSpeed, lap.EnhancedMaxSpeed, lap.AvgSpeed, lap.MaxSpeed = 2500, 12000, 2000, 11000
	lap.AvgHeartRate, lap.MaxHeartRate, lap.AvgCadence, lap.MaxCadence = 140, 160, 80, 100
	lap.AvgFractionalCadence, lap.MaxFractionalCadence, lap.AvgPower, lap.MaxPower = 64, 32, 200, 400

	return lap
}

func decodeLaps(t *testing.T, laps ...*mesgdef.Lap) activity.Recording {
	t.Helper()

	id := mesgdef.NewFileId(nil)
	id.Type = typedef.FileActivity
	session := timingSession()
	session.TotalCalories, session.AvgCadence, session.AvgFractionalCadence = 100, 80, 64
	session.MaxCadence, session.MaxFractionalCadence = 100, 32
	session.EnhancedAvgSpeed, session.EnhancedMaxSpeed, session.AvgSpeed, session.MaxSpeed = 0, 12000, 2000, 11000
	messages := make([]proto.Message, 0, len(laps)+2)

	messages = append(messages, id.ToMesg(nil))
	for _, lap := range laps {
		messages = append(messages, lap.ToMesg(nil))
	}

	messages = append(messages, session.ToMesg(nil))
	result, err := fit.DecodeSamples(t.Context(), bytes.NewReader(encodeFIT(t, messages)), source())
	require.NoError(t, err)
	require.Len(t, result.Laps, len(laps))

	return result
}

func expectedFITLapMetrics() activity.Metrics {
	return activity.Metrics{
		Distance: new(123.45), Elapsed: new(60.125), Timer: new(50.25), Moving: new(40.0),
		Ascent: new(10.0), Descent: new(8.0), Energy: new(83680.0),
		AverageSpeed: new(2.5), MaxSpeed: new(12.0), AverageHeartRate: new(140.0), MaxHeartRate: new(160.0),
		AverageCadence: new(80.5), MaxCadence: new(100.25), AveragePower: new(200.0), MaxPower: new(400.0),
		Provenance: map[string]string{
			"distance": "recorded-lap", "elapsed": "recorded-lap", "timer": "recorded-lap", "moving": "recorded-lap",
			"ascent": "recorded-lap", "descent": "recorded-lap", "energy": "recorded-lap",
			"average_speed": "recorded-lap", "max_speed": "recorded-lap", "average_heart_rate": "recorded-lap",
			"max_heart_rate": "recorded-lap", "average_cadence": "recorded-lap", "max_cadence": "recorded-lap",
			"average_power": "recorded-lap", "max_power": "recorded-lap",
		},
	}
}

func TestFITLapWriteTimestampCannotSupplyMissingElapsed(t *testing.T) {
	t.Parallel()

	lap := nativeLap()
	lap.TotalElapsedTime = basetype.Uint32Invalid
	value := decodeLaps(t, lap)
	require.Nil(t, value.Laps[0].EndedAt)
	require.Equal(t, new(lap.Timestamp), value.Laps[0].NativeTimestamp)
}
