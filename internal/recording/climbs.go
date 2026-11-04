package recording

import "github.com/ericbutera/move/internal/activity"

// Bike's minimum-size and summit-confirmation rules, applied to full observations.
const (
	MinClimbGainM           = 20.0
	MinClimbDistanceM       = 300.0
	MinClimbDurationSeconds = 90.0
	ClimbSummitDropM        = 5.0
)

type ClimbResult struct {
	Available bool
	Climbs    []activity.Climb
}

type climbPoint struct {
	frame    ObservationFrame
	progress SampleDecision
	ascent   float64
}

type climbCandidate struct{ valley, crest climbPoint }

// DetectClimbs never crosses missing heights or unsupported progress intervals.
// Sensor-only frames participate; display reduction never enters the calculation.
func DetectClimbs(samples []activity.Sample, decisions []SampleDecision) (ClimbResult, error) {
	result := ClimbResult{Climbs: []activity.Climb{}}
	if err := validateDecisions(samples, decisions); err != nil {
		return result, err
	}

	var previous *climbPoint

	var candidate *climbCandidate

	for frame := range ObservationFrames(samples) {
		point := climbPoint{frame: frame, progress: decisions[frame.EndSample-1]}
		if !usableClimbPoint(point) {
			result.finish(candidate)
			previous, candidate = nil, nil

			continue
		}

		if previous == nil || !climbConnected(*previous, point, decisions) {
			result.finish(candidate)
			candidate = &climbCandidate{valley: point, crest: point}
		} else {
			var totals sampleTotals

			totals.include(previous.frame.Sample, point.frame.Sample)
			point.ascent = previous.ascent + totals.ascent
			result.Available = true
			result.advance(candidate, point)
		}

		previous = &point
	}

	result.finish(candidate)

	return result, nil
}

func usableClimbPoint(point climbPoint) bool {
	return point.frame.Sample.Time != nil && Number(point.frame.Sample.Elevation) != nil &&
		point.progress.Progress != nil
}

func climbConnected(previous, current climbPoint, decisions []SampleDecision) bool {
	seconds := current.frame.Sample.Time.Sub(*previous.frame.Sample.Time).Seconds()

	return seconds > 0 && seconds < MaxProgressInterval &&
		current.progress.ProgressStatus == "continuous" &&
		current.progress.ProgressPart == previous.progress.ProgressPart &&
		*current.progress.Progress >= *previous.progress.Progress &&
		connectedHeight(previous.frame, decisions[current.frame.elevation])
}

func (result *ClimbResult) advance(candidate *climbCandidate, point climbPoint) {
	height := *point.frame.Sample.Elevation
	switch {
	case height > *candidate.crest.frame.Sample.Elevation:
		candidate.crest = point
	case *candidate.crest.frame.Sample.Elevation-height >= ClimbSummitDropM:
		result.finish(candidate)
		*candidate = climbCandidate{valley: point, crest: point}
	case candidate.crest.frame.FirstSample == candidate.valley.frame.FirstSample &&
		height < *candidate.valley.frame.Sample.Elevation:
		*candidate = climbCandidate{valley: point, crest: point}
	}
}

func (result *ClimbResult) finish(candidate *climbCandidate) {
	if candidate == nil {
		return
	}

	first, last := candidate.valley, candidate.crest
	distance := *last.progress.Progress - *first.progress.Progress
	seconds := last.frame.Sample.Time.Sub(*first.frame.Sample.Time).Seconds()

	gain := *last.frame.Sample.Elevation - *first.frame.Sample.Elevation
	if distance < MinClimbDistanceM || seconds < MinClimbDurationSeconds || gain < MinClimbGainM {
		return
	}

	grade := AverageGradePercent(gain, distance)
	if grade == nil {
		return
	}

	result.Climbs = append(result.Climbs, activity.Climb{
		Sequence: len(result.Climbs) + 1, FirstSample: first.frame.FirstSample, LastSample: last.frame.EndSample - 1,
		ProgressPart:   first.progress.ProgressPart,
		StartDistanceM: *first.progress.Progress, EndDistanceM: *last.progress.Progress,
		DistanceM: distance, DurationSeconds: seconds, AscentM: last.ascent - first.ascent,
		GainM: gain, AverageGradePercent: *grade,
	})
}
