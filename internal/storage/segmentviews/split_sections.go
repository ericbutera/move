package segmentviews

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

func (repository *Repository) bestSplitSections(ctx context.Context, owner uuid.UUID, request models.SegmentSplitsRequest) (result []models.SegmentSplitSection, resultErr error) {
	result = make([]models.SegmentSplitSection, request.Count)
	for index := range result {
		result[index] = models.SegmentSplitSection{Number: index + 1, Top: []models.SplitResult{}}
	}

	rows, err := repository.client.QueryContext(ctx, `SELECT b.section_no,b.position,b.effort_id,b.activity_id,
 COALESCE(a.edited_title,r.title),b.seconds,b.average_speed_mps FROM segment_split_bests b
 JOIN activities a ON a.id=b.activity_id JOIN recordings r ON r.id=b.recording_id
 WHERE b.segment_id=$1 AND b.user_pid=$2 AND b.split_count=$3 ORDER BY b.section_no,b.position`,
		request.ID, owner, request.Count)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var (
			section, position int
			value             models.SplitResult
		)
		if err := rows.Scan(&section, &position, &value.EffortID, &value.ActivityID, &value.Title, &value.Seconds, &value.AverageSpeed); err != nil {
			return nil, err
		}

		entry := &result[section-1]

		entry.Top = append(entry.Top, value)
		if position == 0 {
			entry.Best = &value
		}
	}

	return result, rows.Err()
}
