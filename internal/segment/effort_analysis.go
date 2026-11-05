package segment

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
)

type EffortAnalysis struct {
	Points []EffortPoint
	Splits []EffortSplit
}

func EffortPoints(samples []activity.Sample, decisions []recording.SampleDecision, effort Effort) ([]EffortPoint, error) {
	points, err := fullEffortPoints(samples, decisions, effort)
	if err != nil {
		return nil, err
	}

	return reduceEffortPoints(points), nil
}

func AnalyzeEffort(samples []activity.Sample, decisions []recording.SampleDecision, effort Effort) (EffortAnalysis, error) {
	points, err := fullEffortPoints(samples, decisions, effort)
	if err != nil {
		return EffortAnalysis{}, err
	}

	result := EffortAnalysis{Points: reduceEffortPoints(points), Splits: []EffortSplit{}}
	if effort.DurationSeconds != nil && validDuration(*effort.DurationSeconds) {
		result.Splits = EffortSplits(points, effort.DistanceMeters)
	}

	return result, nil
}
