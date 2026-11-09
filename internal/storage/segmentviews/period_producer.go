package segmentviews

import (
	"context"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/segmentperiodbest"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

func writePeriodBests(ctx context.Context, client *ent.Client, owner, id uuid.UUID, periods []segment.PeriodBest) error {
	if _, err := client.SegmentPeriodBest.Delete().Where(segmentperiodbest.SegmentIDEQ(id), segmentperiodbest.UserPidEQ(owner)).Exec(ctx); err != nil {
		return err
	}

	for offset := 0; offset < len(periods); offset += 1000 {
		batch := periods[offset:min(offset+1000, len(periods))]

		builders := make([]*ent.SegmentPeriodBestCreate, 0, len(batch))
		for _, period := range batch {
			best := period.Best
			builders = append(builders, client.SegmentPeriodBest.Create().SetSegmentID(id).SetUserPid(owner).
				SetGrain(period.Grain).SetPeriodStart(period.PeriodStart).SetEffortID(best.EffortID).
				SetActivityID(best.ActivityID).SetRecordingID(best.RecordingID).
				SetStartedAt(*timestamp.Microseconds(&best.StartedAt)).SetStartedAtNs(timestamp.Nanoseconds(&best.StartedAt)).
				SetDurationSeconds(best.DurationSeconds).SetNillablePercentile(best.Percentile).SetNillableImprovementPreviousSeconds(best.ImprovementPreviousSeconds).
				SetImprovementFirstSeconds(best.ImprovementFirstSeconds))
		}

		if err := client.SegmentPeriodBest.CreateBulk(builders...).Exec(ctx); err != nil {
			return err
		}
	}

	return nil
}
