package segment

import (
	"math"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
)

const MaxEffortPoints = 2000

// fullEffortPoints joins same-instant sensors to saved accepted GPS observations.
// Split analysis uses this complete trace before playback reduction.
func fullEffortPoints(samples []activity.Sample, decisions []recording.SampleDecision,
	effort Effort,
) ([]EffortPoint, error) {
	if err := recording.ValidateWindow(samples, decisions, [2]int{effort.FirstSample, effort.LastSample}); err != nil {
		return nil, err
	}

	first, last := samples[effort.FirstSample], samples[effort.LastSample]
	if first.Time == nil || last.Time == nil || !last.Time.After(*first.Time) {
		return []EffortPoint{}, nil
	}

	points, err := timedEffortPoints(samples, decisions, effort)
	if err != nil {
		return nil, err
	}

	if len(points) < 2 || *points[0].SampleNo != effort.FirstSample ||
		*points[len(points)-1].SampleNo != effort.LastSample {
		return nil, activity.ErrIncompleteRecording
	}

	normalizeEffortProgress(points, decisions)

	return points, nil
}

func timedEffortPoints(samples []activity.Sample, decisions []recording.SampleDecision,
	effort Effort,
) ([]EffortPoint, error) {
	points := []EffortPoint{}

	var previous *Observation

	curve := 0.0

	frames, err := recording.WindowObservationFrames(samples, [2]int{effort.FirstSample, effort.LastSample})
	if err != nil {
		return nil, err
	}

	for frame := range frames {
		sensors := frame.Sample
		sensors.Speed = frame.SpeedMPS(samples, decisions)

		for index := max(frame.FirstSample, effort.FirstSample); index < min(frame.EndSample, effort.LastSample+1); index++ {
			sample, decision := samples[index], decisions[index]
			if !decision.GPSAccepted || sample.Latitude == nil || sample.Longitude == nil || sample.Time == nil {
				continue
			}

			current := observationAt(sample, decision, index)

			delta, broken, err := effortInterval(previous, current)
			if err != nil {
				return nil, err
			}

			curve += delta
			seconds := sample.Time.Sub(*samples[effort.FirstSample].Time).Seconds()
			points = append(points, effortPoint(current, sensors, curve, seconds, broken))
			previous = &current
		}
	}

	return points, nil
}

// A display interval inherits matching eligibility and must advance in source time.
func effortInterval(previous *Observation, current Observation) (float64, bool, error) {
	if previous == nil {
		return 0, true, nil
	}

	if current.Time.Before(*previous.Time) {
		return 0, true, activity.ErrIncompleteRecording
	}

	if !connected(*previous, current) || current.Estimated || current.ProgressPart != previous.ProgressPart || current.Time.Equal(*previous.Time) {
		return 0, true, nil
	}

	return pointDistance(previous.Point, current.Point), false, nil
}

func effortPoint(point Observation, sensors activity.Sample, curve, seconds float64, broken bool) EffortPoint {
	return EffortPoint{
		SampleNo: new(point.Sample), Break: broken, Progress: curve, ElapsedSeconds: seconds,
		Latitude: point.Latitude, Longitude: point.Longitude,
		ElevationM: sensors.Elevation, HeartRateBPM: sensors.HeartRate,
		CadenceRPM: sensors.Cadence, PowerW: sensors.Power, SpeedMPS: recording.SupportedSpeed(sensors.Speed),
	}
}

// Flat source counters use the connected geographic curve, never elapsed-time progress.
func normalizeEffortProgress(points []EffortPoint, decisions []recording.SampleDecision) {
	start := decisions[*points[0].SampleNo]
	finish := decisions[*points[len(points)-1].SampleNo]
	first, last := start.Progress, finish.Progress
	curve := points[len(points)-1].Progress

	for index := range points {
		point := &points[index]

		progress := decisions[*point.SampleNo].Progress
		switch {
		case start.ProgressPart == finish.ProgressPart && first != nil && last != nil && *last > *first && progress != nil:
			point.Progress = (*progress - *first) / (*last - *first)
		case curve > 0:
			point.Progress /= curve
		default:
			point.Progress = 0
		}

		point.Progress = math.Min(1, math.Max(0, point.Progress))
	}
}

// Select by eligible point rank, not raw sample number. Carry every skipped break
// to the next retained point so reduction cannot introduce an interpolated bridge.
func reduceEffortPoints(points []EffortPoint) []EffortPoint {
	if len(points) <= MaxEffortPoints {
		return points
	}

	result := make([]EffortPoint, 0, MaxEffortPoints)
	pendingBreak := false
	next := 0

	for index, point := range points {
		pendingBreak = pendingBreak || point.Break

		if index != next {
			continue
		}

		point.Break = pendingBreak
		result = append(result, point)
		pendingBreak = false
		next = len(result) * (len(points) - 1) / (MaxEffortPoints - 1)
	}

	return result
}
