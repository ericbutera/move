package recordings

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

func sampleDecisions(value activity.Recording) []recording.SampleDecision {
	if value.ContinuityVersion >= 2 {
		return recording.ProjectSamples(value.Samples)
	}

	result := make([]recording.SampleDecision, len(value.Samples))

	var policy recording.Continuity

	part := 0

	for index := range value.Samples {
		point := value.Samples[index]

		step := recording.ContinuityStep{GPSAccepted: true, MetricsContinuous: !point.Break, Reason: "legacy"}
		if value.ContinuityVersion == 1 {
			step = policy.Next(&value.Samples[index])
			part = step.PartNo
		} else if index > 0 && (point.Break || point.Latitude == nil || value.Samples[index-1].Latitude == nil) {
			part++
		}

		step.PartNo = part
		result[index].ContinuityStep = step
		result[index].ProgressStatus = "legacy"
	}

	return result
}

func readSampleDecisions(ctx context.Context, client *ent.Client, id uuid.UUID,
) (result []recording.SampleDecision, resultErr error) {
	rows, err := client.QueryContext(ctx, "SELECT sample_no,metrics_continuous,gps_previous_sample,"+
		"elevation_previous_sample,distance_previous_sample,distance_delta_m,distance_delta_source,"+
		"progress_m,progress_part_no,progress_estimated,progress_status "+
		"FROM activity_samples WHERE recording_id=$1 ORDER BY sample_no LIMIT $2",
		id, recording.MaxSamples+1)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []recording.SampleDecision{}

	for rows.Next() {
		var index int

		var decision recording.SampleDecision
		if err := rows.Scan(&index, &decision.MetricsContinuous, &decision.GPSPrevious,
			&decision.ElevationPrevious, &decision.DistancePrevious, &decision.DistanceDelta,
			&decision.DistanceSource, &decision.Progress, &decision.ProgressPart,
			&decision.ProgressEstimated, &decision.ProgressStatus); err != nil {
			return nil, err
		}

		if index != len(result) || index >= recording.MaxSamples {
			return nil, activity.ErrIncompleteRecording
		}

		result = append(result, decision)
	}

	return result, rows.Err()
}
