package segmentviews

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/segmenteffort"
	"github.com/ericbutera/move/internal/storage/ent/segmentsummary"
	"github.com/google/uuid"
)

type standing struct {
	id, activityID, recordingID uuid.UUID
	startedAt                   *time.Time
	percentile                  *float64
	seconds                     *float64
	startedAtNS, rank           int
}

func readStandings(ctx context.Context, client *ent.Client, owner, id uuid.UUID,
) ([]standing, segment.Statistics, error) {
	rows, err := client.SegmentEffort.Query().Where(segmenteffort.SegmentIDEQ(id), segmenteffort.UserPidEQ(owner)).
		Select(segmenteffort.FieldID, segmenteffort.FieldActivityID, segmenteffort.FieldRecordingID,
			segmenteffort.FieldStartedAt, segmenteffort.FieldStartedAtNs, segmenteffort.FieldDurationSeconds).
		Order(segmenteffort.ByDurationSeconds(sql.OrderNullsLast()), segmenteffort.ByID()).All(ctx)

	var standings segment.Standings
	if err != nil {
		return nil, standings.Statistics, err
	}

	ranks := make([]standing, 0, len(rows))

	for _, row := range rows {
		rank := standings.Add(row.DurationSeconds)
		if rank > 0 {
			ranks = append(ranks, standing{
				id: row.ID, activityID: row.ActivityID, recordingID: row.RecordingID,
				startedAt: row.StartedAt, startedAtNS: row.StartedAtNs, seconds: row.DurationSeconds, rank: rank,
			})
		}
	}

	for index := range ranks {
		ranks[index].percentile = segment.EffortPercentile(ranks[index].rank, standings.TimedEffortCount)
	}

	return ranks, standings.Statistics, nil
}

func writeStandings(ctx context.Context, client *ent.Client, owner, id uuid.UUID, ranks []standing) error {
	for offset := 0; offset < len(ranks); offset += 1000 {
		batch := ranks[offset:min(offset+1000, len(ranks))]
		builders := make([]*ent.SegmentStandingCreate, 0, len(batch))

		for _, value := range batch {
			builders = append(builders, client.SegmentStanding.Create().SetID(value.id).SetRank(value.rank).SetNillablePercentile(value.percentile).
				SetActivityID(value.activityID).SetRecordingID(value.recordingID).SetSegmentID(id).SetUserPid(owner).
				SetNillableStartedAt(value.startedAt).SetStartedAtNs(value.startedAtNS).SetDurationSeconds(*value.seconds))
		}

		if err := client.SegmentStanding.CreateBulk(builders...).Exec(ctx); err != nil {
			return err
		}
	}

	return nil
}

func writeSummary(ctx context.Context, client *ent.Client, owner, id uuid.UUID, summary segment.Statistics) error {
	return client.SegmentSummary.Create().SetSegmentID(id).SetUserPid(owner).
		SetEffortCount(summary.EffortCount).SetTimedEffortCount(summary.TimedEffortCount).
		SetNillableBestSeconds(summary.BestSeconds).SetCalculatedAt(time.Now()).SetProgressCalculatedAt(time.Now()).SetProgressContextCalculatedAt(time.Now()).
		OnConflictColumns(segmentsummary.FieldSegmentID, segmentsummary.FieldUserPid).UpdateEffortCount().UpdateTimedEffortCount().
		UpdateBestSeconds().UpdateCalculatedAt().UpdateProgressCalculatedAt().UpdateProgressContextCalculatedAt().Exec(ctx)
}
