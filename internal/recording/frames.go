package recording

import (
	"iter"

	"github.com/ericbutera/move/internal/activity"
)

// SampleDecision is a saved projection alongside, never in place of, source rows.
type SampleDecision struct {
	ContinuityStep

	GPSPrevious       *int
	ElevationPrevious *int
	DistancePrevious  *int
	DistanceDelta     *float64
	DistanceSource    string
	Progress          *float64
	ProgressPart      int
	ProgressEstimated bool
	ProgressStatus    string
}

// ObservationFrame groups only consecutive rows with the same supplied timestamp.
// EndSample is exclusive. Sensor values use the last supplied value, including zero.
type ObservationFrame struct {
	FirstSample, EndSample int
	Sample                 activity.Sample
	gpsLast, elevation     int
}

// ObservationFrames shares the normalization frame policy with downstream views.
// It preserves source order and never groups across an explicit break.
func ObservationFrames(samples []activity.Sample) iter.Seq[ObservationFrame] {
	return observationFrames(samples, 0, len(samples)-1)
}

func observationFrames(samples []activity.Sample, first, last int) iter.Seq[ObservationFrame] {
	return func(yield func(ObservationFrame) bool) {
		for cursor := first; cursor <= last; {
			frame := frameAt(samples, cursor)
			if !yield(frame) {
				return
			}

			cursor = frame.EndSample
		}
	}
}

func frameAt(samples []activity.Sample, first int) ObservationFrame {
	frame := ObservationFrame{FirstSample: first, EndSample: first + 1, gpsLast: -1, elevation: -1}
	for frame.EndSample < len(samples) && sameInstant(samples[first], samples[frame.EndSample]) &&
		!samples[frame.EndSample].Break {
		frame.EndSample++
	}

	frame.Sample.Time, frame.Sample.Break = samples[first].Time, samples[first].Break
	for index := first; index < frame.EndSample; index++ {
		point := samples[index]
		if hasPosition(&point) {
			frame.gpsLast = index
			frame.Sample.Latitude, frame.Sample.Longitude = point.Latitude, point.Longitude
		}

		if point.Distance != nil {
			frame.Sample.Distance = point.Distance
		}

		if point.HeartRate != nil {
			frame.Sample.HeartRate = point.HeartRate
		}

		if point.Cadence != nil {
			frame.Sample.Cadence = point.Cadence
		}

		if point.Power != nil {
			frame.Sample.Power = point.Power
		}

		if point.Speed != nil {
			frame.Sample.Speed = point.Speed
		}

		if point.Elevation != nil {
			frame.elevation, frame.Sample.Elevation = index, point.Elevation
		}
	}

	return frame
}

func sameInstant(first, second activity.Sample) bool {
	return first.Time != nil && second.Time != nil && first.Time.Equal(*second.Time)
}

// ProjectSamples consumes complete source-time groups, including groups across SQL batches.
// Multiple GPS fixes are kept in source order; missing timestamps never establish a group.
func ProjectSamples(samples []activity.Sample) []SampleDecision {
	result := make([]SampleDecision, len(samples))
	route := routeProjection{}
	progress := progressProjection{}

	var previous *ObservationFrame

	for frame := range ObservationFrames(samples) {
		continuous := route.project(samples, frame, result)
		if previous != nil && continuous && frame.elevation >= 0 && previous.elevation >= 0 {
			result[frame.elevation].ElevationPrevious = new(previous.elevation)
		}

		progress.project(previous, frame, continuous, result)
		previous = &frame
	}

	return result
}

type routeProjection struct {
	policy Continuity
	last   *int
}

func (route *routeProjection) project(samples []activity.Sample, frame ObservationFrame,
	result []SampleDecision,
) bool {
	if frame.gpsLast < 0 {
		step := route.policy.Next(&frame.Sample)
		route.last = nil

		for index := frame.FirstSample; index < frame.EndSample; index++ {
			result[index].ContinuityStep = step
		}

		return step.MetricsContinuous
	}

	continuous, firstGPS := true, true

	for index := frame.FirstSample; index < frame.EndSample; index++ {
		point := samples[index]
		result[index].Reason = "supplemental"

		if !hasPosition(&point) {
			continue
		}

		if firstGPS {
			point.Break = frame.Sample.Break
		}

		step := route.policy.Next(&point)
		continuous = continuous && step.MetricsContinuous

		result[index].ContinuityStep = step
		if step.GPSConnected {
			result[index].GPSPrevious = route.last
		}

		route.last = new(index)
		if !step.GPSAccepted {
			route.last = nil
		}

		firstGPS = false
	}

	return continuous
}

// ValidateWindow requires aligned source/decision rows and inclusive native bounds.
func ValidateWindow(samples []activity.Sample, decisions []SampleDecision, bounds [2]int) error {
	if len(samples) != len(decisions) || !validWindowBounds(len(samples), bounds) {
		return activity.ErrIncompleteRecording
	}

	return nil
}
