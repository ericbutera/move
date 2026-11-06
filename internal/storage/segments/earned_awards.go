package segments

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/segmenteffort"
	"github.com/google/uuid"
)

func importAwards(ctx context.Context, client *ent.Client, reference activity.Reference, id uuid.UUID, efforts []segment.Effort) (map[uuid.UUID]segment.PersonalAchievement, error) {
	previous, err := previousImportAwards(ctx, client, reference.RecordingID, id)
	if err != nil {
		return nil, err
	}

	records, err := leaderboardRecords(ctx, client, reference, id)
	if err != nil {
		return nil, err
	}

	result := make(map[uuid.UUID]segment.PersonalAchievement, len(efforts))

	for _, effort := range efforts {
		key := effortID(reference.RecordingID, id, effort)

		var award segment.PersonalAchievement
		if effort.StartedAt != nil && effort.DurationSeconds != nil {
			award = records.Award(*effort.DurationSeconds)
		}

		if saved, exists := previous[key]; exists {
			award = saved
		}

		result[key] = award
	}

	return result, nil
}

func leaderboardRecords(ctx context.Context, client *ent.Client, reference activity.Reference, id uuid.UUID) (segment.PersonalRecords, error) {
	rows, err := client.SegmentEffort.Query().Where(segmenteffort.SegmentIDEQ(id),
		segmenteffort.UserPidEQ(reference.UserID), segmenteffort.RecordingIDNEQ(reference.RecordingID),
		segmenteffort.StartedAtNotNil(), segmenteffort.DurationSecondsNotNil()).
		Select(segmenteffort.FieldDurationSeconds).
		Order(segmenteffort.ByDurationSeconds(), segmenteffort.ByID()).Limit(segment.PersonalAchievementLimit).All(ctx)

	var result segment.PersonalRecords
	if err != nil {
		return result, err
	}

	for _, row := range rows {
		result.Award(*row.DurationSeconds)
	}

	return result, nil
}

func previousImportAwards(ctx context.Context, client *ent.Client, recordingID, id uuid.UUID) (map[uuid.UUID]segment.PersonalAchievement, error) {
	rows, err := client.SegmentEffort.Query().Where(segmenteffort.RecordingIDEQ(recordingID), segmenteffort.SegmentIDEQ(id)).
		Select(segmenteffort.FieldID, segmenteffort.FieldEarnedAward, segmenteffort.FieldEarnedPersonalRank).All(ctx)
	if err != nil {
		return nil, err
	}

	result := make(map[uuid.UUID]segment.PersonalAchievement, len(rows))

	for _, row := range rows {
		var award segment.PersonalAchievement
		if row.EarnedAward != nil {
			award.Kind = *row.EarnedAward
		}

		if row.EarnedPersonalRank != nil {
			award.Rank = *row.EarnedPersonalRank
		}

		result[row.ID] = award
	}

	return result, nil
}
