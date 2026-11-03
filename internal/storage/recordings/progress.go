package recordings

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/internal/activity"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
)

// ProgressPoint is saved part-local progress, separate from the native distance counter.
// A new part restarts at zero; estimated progress is not verified competitive evidence.
type ProgressPoint struct {
	SampleNo, PartNo int
	PreviousSample   *int
	Time             *time.Time
	Meters, Delta    *float64
	Estimated        bool
	Status, Source   string
}

// Progress returns a bounded source-ordered window for the owner's selected complete recording.
func (repository *Repository) Progress(ctx context.Context, source activity.Import,
	reference activity.Reference, first, count int,
) (result []ProgressPoint, resultErr error) {
	if first < 0 || count < 1 || count > 10000 {
		return nil, activity.ErrInvalidRecording
	}

	value, verified, err := repository.Summary(ctx, source, reference.RecordingID.String())
	if err != nil {
		return nil, err
	}

	if verified != reference {
		return nil, activity.ErrInvalidReference
	}

	if value.ContinuityVersion < 2 || value.SchemaVersion < activity.SchemaVersion ||
		value.ParserVersion < activity.ParserVersion {
		return nil, activity.ErrIncompleteRecording
	}

	selected, err := repository.client.Activity.Query().Where(activityrow.IDEQ(reference.ID),
		activityrow.UserPidEQ(source.UserID), activityrow.RecordingIDEQ(reference.RecordingID),
		activityrow.DeletedAtIsNil()).Exist(ctx)
	if err != nil {
		return nil, err
	}

	if !selected {
		return nil, activity.ErrInvalidReference
	}

	rows, err := repository.client.QueryContext(ctx,
		"SELECT s.sample_no,s.progress_part_no,s.recorded_at,s.recorded_at_ns,s.progress_m,s.distance_delta_m,"+
			"s.progress_estimated,s.progress_status,s.distance_delta_source,s.distance_previous_sample FROM activity_samples s "+
			"JOIN activities a ON a.recording_id=s.recording_id AND a.id=$5 AND a.user_pid=$4 AND a.deleted_at IS NULL "+
			"WHERE s.recording_id=$1 AND s.sample_no >= $2 ORDER BY s.sample_no LIMIT $3",
		reference.RecordingID, first, count, source.UserID, reference.ID)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []ProgressPoint{}

	for rows.Next() {
		var point ProgressPoint

		var remainder int
		if err := rows.Scan(&point.SampleNo, &point.PartNo, &point.Time, &remainder,
			&point.Meters, &point.Delta, &point.Estimated, &point.Status, &point.Source, &point.PreviousSample); err != nil {
			return nil, err
		}

		point.Time = restoreTime(point.Time, remainder)
		result = append(result, point)
	}

	return result, rows.Err()
}
