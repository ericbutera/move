package segmentviews

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/segmentglobaleffort"
	"github.com/google/uuid"
)

const overallCandidatePageSize = 1000

func readOverallStandings(ctx context.Context, client *ent.Client, id uuid.UUID) ([]segment.OverallStanding, error) {
	var board segment.OverallLeaderboard

	var after *ent.SegmentGlobalEffort

	for {
		rows, err := overallCandidatePage(ctx, client, id, after)
		if err != nil {
			return nil, err
		}

		for _, row := range rows {
			board.Add(segment.OverallCandidate{EffortID: row.ID, RiderID: row.UserPid, Seconds: row.DurationSeconds})

			if board.Full() {
				return board.Results, nil
			}
		}

		if len(rows) < overallCandidatePageSize {
			return board.Results, nil
		}

		after = rows[len(rows)-1]
	}
}

func overallCandidatePage(ctx context.Context, client *ent.Client, id uuid.UUID, after *ent.SegmentGlobalEffort) ([]*ent.SegmentGlobalEffort, error) {
	query := client.SegmentGlobalEffort.Query().Where(segmentglobaleffort.SegmentIDEQ(id)).
		Select(segmentglobaleffort.FieldID, segmentglobaleffort.FieldUserPid, segmentglobaleffort.FieldDurationSeconds,
			segmentglobaleffort.FieldStartedAt, segmentglobaleffort.FieldStartedAtNs).
		Order(segmentglobaleffort.ByDurationSeconds(), segmentglobaleffort.ByStartedAt(), segmentglobaleffort.ByStartedAtNs(), segmentglobaleffort.ByID()).Limit(overallCandidatePageSize)
	if after != nil {
		query.Where(func(selector *sql.Selector) {
			selector.Where(sql.CompositeGT([]string{segmentglobaleffort.FieldDurationSeconds, segmentglobaleffort.FieldStartedAt, segmentglobaleffort.FieldStartedAtNs, segmentglobaleffort.FieldID}, after.DurationSeconds, after.StartedAt, after.StartedAtNs, after.ID))
		})
	}

	return query.All(ctx)
}
