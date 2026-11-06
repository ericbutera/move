package segmentviews

import (
	"context"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/segmentaward"
	"github.com/ericbutera/move/internal/storage/ent/segmenteffort"
	"github.com/google/uuid"
)

type rebuiltAward struct {
	id    uuid.UUID
	award segment.PersonalAchievement
}

// RebuildEarnedAwards explicitly repairs one definition's historical earned results.
func (repository *Repository) RebuildEarnedAwards(ctx context.Context, owner, id uuid.UUID) error {
	return repository.replace(ctx, owner, id, func(client *ent.Client) error {
		awards, err := readEarnedHistory(ctx, client, owner, id)
		if err != nil {
			return err
		}

		if err := replaceFrozenAwards(ctx, client, owner, id, awards); err != nil {
			return err
		}

		if _, err := client.SegmentAward.Delete().Where(segmentaward.SegmentIDEQ(id), segmentaward.UserPidEQ(owner)).Exec(ctx); err != nil {
			return err
		}

		return publishEarnedAwards(ctx, client, owner, id)
	})
}

func readEarnedHistory(ctx context.Context, client *ent.Client, owner, id uuid.UUID) ([]rebuiltAward, error) {
	rows, err := client.SegmentEffort.Query().Where(segmenteffort.SegmentIDEQ(id), segmenteffort.UserPidEQ(owner),
		segmenteffort.StartedAtNotNil(), segmenteffort.DurationSecondsGT(0)).
		Select(segmenteffort.FieldID, segmenteffort.FieldDurationSeconds).
		Order(segmenteffort.ByStartedAt(), segmenteffort.ByStartedAtNs(), segmenteffort.ByID()).ForUpdate().All(ctx)
	if err != nil {
		return nil, err
	}

	var best segment.PersonalRecords

	awards := make([]rebuiltAward, 0, len(rows))

	for _, row := range rows {
		award := best.Award(*row.DurationSeconds)
		if award.Rank > 0 {
			awards = append(awards, rebuiltAward{id: row.ID, award: award})
		}
	}

	return awards, nil
}

func replaceFrozenAwards(ctx context.Context, client *ent.Client, owner, id uuid.UUID, awards []rebuiltAward) error {
	if err := client.SegmentEffort.Update().Where(segmenteffort.SegmentIDEQ(id), segmenteffort.UserPidEQ(owner)).
		ClearEarnedAward().ClearEarnedPersonalRank().Exec(ctx); err != nil {
		return err
	}

	// Each row has a different result; one SQL batch avoids one UPDATE per effort.
	for offset := 0; offset < len(awards); offset += 1000 {
		end := min(offset+1000, len(awards))
		ids, kinds, ranks := make([]uuid.UUID, 0, end-offset), make([]string, 0, end-offset), make([]int, 0, end-offset)

		for _, award := range awards[offset:end] {
			ids, kinds, ranks = append(ids, award.id), append(kinds, award.award.Kind), append(ranks, award.award.Rank)
		}

		if _, err := client.ExecContext(ctx, `UPDATE segment_efforts e SET earned_award=a.kind,earned_personal_rank=a.rank
 FROM unnest($3::uuid[],$4::text[],$5::int[]) a(id,kind,rank)
 WHERE e.segment_id=$1 AND e.user_pid=$2 AND e.id=a.id`, id, owner, ids, kinds, ranks); err != nil {
			return err
		}
	}

	return nil
}
