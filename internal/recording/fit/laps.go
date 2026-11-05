package fit

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/muktihari/fit/profile/mesgdef"
)

func lap(source *mesgdef.Lap) activity.Lap {
	metrics := activity.Metrics{
		Distance: uint32Value(source.TotalDistance, 100),
		Elapsed:  uint32Value(source.TotalElapsedTime, 1000),
		Timer:    uint32Value(source.TotalTimerTime, 1000),
		Moving:   uint32Value(source.TotalMovingTime, 1000),
		Ascent:   uint16Value(source.TotalAscent, 1), Descent: uint16Value(source.TotalDescent, 1),
		Energy:           recording.KilocaloriesToJoules(uint16Value(source.TotalCalories, 1)),
		AverageSpeed:     speed(source.EnhancedAvgSpeed, source.AvgSpeed),
		MaxSpeed:         speed(source.EnhancedMaxSpeed, source.MaxSpeed),
		AverageHeartRate: uint8Value(source.AvgHeartRate), MaxHeartRate: uint8Value(source.MaxHeartRate),
		AverageCadence: cadence(source.AvgCadence, source.AvgFractionalCadence),
		MaxCadence:     cadence(source.MaxCadence, source.MaxFractionalCadence),
		AveragePower:   uint16Value(source.AvgPower, 1), MaxPower: uint16Value(source.MaxPower, 1),
	}
	recordMetrics(&metrics, "recorded-lap")

	return activity.Lap{
		StartedAt: recording.TimePointer(source.StartTime), EndedAt: summaryEnd(source.StartTime, source.TotalElapsedTime),
		NativeTimestamp: recording.TimePointer(source.Timestamp),
		Metrics:         metrics,
	}
}
