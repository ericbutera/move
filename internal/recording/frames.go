package recording

import "github.com/ericbutera/move/internal/activity"

// SampleDecision is a versioned projection alongside, never in place of, source rows.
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

type observationFrame struct {
	first, end int
	gpsLast    int
	elevation  int
	sample     activity.Sample
}

func frameAt(samples []activity.Sample, first int) observationFrame {
	frame := observationFrame{first: first, end: first + 1, gpsLast: -1, elevation: -1}
	for frame.end < len(samples) && sameInstant(samples[first], samples[frame.end]) && !samples[frame.end].Break {
		frame.end++
	}

	frame.sample.Time, frame.sample.Break = samples[first].Time, samples[first].Break
	for index := first; index < frame.end; index++ {
		point := samples[index]
		if hasPosition(&point) {
			frame.gpsLast = index
			frame.sample.Latitude, frame.sample.Longitude = point.Latitude, point.Longitude
		}

		if point.Distance != nil {
			frame.sample.Distance = point.Distance
		}

		if point.HeartRate != nil {
			frame.sample.HeartRate = point.HeartRate
		}

		if point.Cadence != nil {
			frame.sample.Cadence = point.Cadence
		}

		if point.Power != nil {
			frame.sample.Power = point.Power
		}

		if point.Speed != nil {
			frame.sample.Speed = point.Speed
		}

		if point.Elevation != nil {
			frame.elevation, frame.sample.Elevation = index, point.Elevation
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

	var previous *observationFrame

	for first := 0; first < len(samples); {
		frame := frameAt(samples, first)

		continuous := route.project(samples, frame, result)
		if previous != nil && continuous && frame.elevation >= 0 && previous.elevation >= 0 {
			result[frame.elevation].ElevationPrevious = new(previous.elevation)
		}

		progress.project(previous, frame, continuous, result)
		previous = &frame
		first = frame.end
	}

	return result
}

type routeProjection struct {
	policy Continuity
	last   *int
}

func (route *routeProjection) project(samples []activity.Sample, frame observationFrame,
	result []SampleDecision,
) bool {
	if frame.gpsLast < 0 {
		step := route.policy.Next(&frame.sample)
		route.last = nil

		for index := frame.first; index < frame.end; index++ {
			result[index].ContinuityStep = step
		}

		return step.MetricsContinuous
	}

	continuous, firstGPS := true, true

	for index := frame.first; index < frame.end; index++ {
		point := samples[index]
		result[index].Reason = "supplemental"

		if !hasPosition(&point) {
			continue
		}

		if firstGPS {
			point.Break = frame.sample.Break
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
