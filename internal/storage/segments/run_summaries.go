package segments

import (
	"context"
	"strconv"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

func effortID(recordingID, segmentID uuid.UUID, effort segment.Effort) uuid.UUID {
	key := segmentID.String() + ":" + strconv.Itoa(effort.FirstSample) + ":" + strconv.Itoa(effort.LastSample)

	return uuid.NewSHA1(recordingID, []byte(key))
}

func writeRunSummary(ctx context.Context, client *ent.Client, reference activity.Reference,
	id uuid.UUID, efforts []segment.Effort,
) error {
	summary := segment.SummarizeRuns(efforts)

	var best *uuid.UUID
	if summary.BestIndex != nil {
		best = new(effortID(reference.RecordingID, id, efforts[*summary.BestIndex]))
	}

	_, err := client.ExecContext(ctx, `UPDATE segment_match_results SET best_effort_id=$3,
 peak_heart_rate_bpm=$4,trend=$5 WHERE recording_id=$1 AND segment_id=$2`,
		reference.RecordingID, id, best, summary.PeakHeartRateBPM, summary.Trend)

	return err
}
