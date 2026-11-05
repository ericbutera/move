package fit

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/muktihari/fit/profile/filedef"
	"github.com/muktihari/fit/profile/mesgdef"
)

func (result *builder) summarize(file *filedef.Activity) {
	summary := &result.Summary
	session := file.Sessions[0]
	summary.StartedAt = recording.TimePointer(session.StartTime)
	summary.EndedAt = summaryEnd(session.StartTime, session.TotalElapsedTime)

	summary.Metrics = sessionMetrics(session)
	if len(file.Sessions) > 1 {
		summary.Metrics = activity.Metrics{Provenance: map[string]string{}}
		if file.Activity != nil {
			recording.SetMetric(&summary.Metrics.Timer, uint32Value(file.Activity.TotalTimerTime, 1000),
				"timer", "recorded-activity", &summary.Metrics)
		}
	}

	if file.Activity != nil && !file.Activity.LocalTimestamp.IsZero() && !file.Activity.Timestamp.IsZero() {
		offset := int(file.Activity.LocalTimestamp.Sub(file.Activity.Timestamp).Seconds())
		if offset >= -14*3600 && offset <= 14*3600 {
			summary.UTCOffsetSeconds = &offset
		}
	}
}

func sessionMetrics(session *mesgdef.Session) activity.Metrics {
	metrics := activity.Metrics{
		AverageSpeed:     speed(session.EnhancedAvgSpeed, session.AvgSpeed),
		MaxSpeed:         speed(session.EnhancedMaxSpeed, session.MaxSpeed),
		AverageHeartRate: uint8Value(session.AvgHeartRate),
		MaxHeartRate:     uint8Value(session.MaxHeartRate),
		AverageCadence:   cadence(session.AvgCadence, session.AvgFractionalCadence),
		MaxCadence:       cadence(session.MaxCadence, session.MaxFractionalCadence),
		AveragePower:     uint16Value(session.AvgPower, 1),
		MaxPower:         uint16Value(session.MaxPower, 1),
		Distance:         uint32Value(session.TotalDistance, 100), Elapsed: uint32Value(session.TotalElapsedTime, 1000),
		Timer: uint32Value(session.TotalTimerTime, 1000), Moving: uint32Value(session.TotalMovingTime, 1000),
		Ascent: uint16Value(session.TotalAscent, 1), Descent: uint16Value(session.TotalDescent, 1),
		Energy: recording.KilocaloriesToJoules(uint16Value(session.TotalCalories, 1)),
	}
	recordMetrics(&metrics, "recorded-session")

	return metrics
}
