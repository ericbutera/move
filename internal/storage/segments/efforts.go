package segments

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

// The guarded matching transaction supplies current ownership and exact source time.
func writeEfforts(ctx context.Context, client *ent.Client, reference activity.Reference,
	id uuid.UUID, efforts []segment.Effort, awards map[uuid.UUID]segment.PersonalAchievement,
) error {
	for offset := 0; offset < len(efforts); offset += 1000 {
		batch := efforts[offset:min(offset+1000, len(efforts))]
		builders := make([]*ent.SegmentEffortCreate, 0, len(batch))

		for _, effort := range batch {
			key := effortID(reference.RecordingID, id, effort)
			award := awards[key]

			builder := client.SegmentEffort.Create().SetID(key).SetSegmentID(id).
				SetRecordingID(reference.RecordingID).SetActivityID(reference.ID).SetUserPid(reference.UserID).
				SetNillableStartedAt(timestamp.Microseconds(effort.StartedAt)).SetStartedAtNs(timestamp.Nanoseconds(effort.StartedAt)).
				SetFirstSample(effort.FirstSample).SetLastSample(effort.LastSample).SetDistanceM(effort.DistanceMeters).
				SetNillableDurationSeconds(effort.DurationSeconds).SetNillableAscentM(effort.AscentM).
				SetNillableAverageGradePercent(effort.AverageGradePercent).SetNillableMaxHeartRateBpm(effort.MaxHeartRateBPM)
			if award.Rank > 0 {
				builder.SetEarnedAward(award.Kind).SetEarnedPersonalRank(award.Rank)
			}

			builders = append(builders, builder)
		}

		if err := client.SegmentEffort.CreateBulk(builders...).Exec(ctx); err != nil {
			return err
		}
	}

	return nil
}
