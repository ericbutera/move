package activities

import (
	"context"
	"errors"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/segmentstate"
	"github.com/google/uuid"
)

// CreateMatchingSummaries publishes a bounded page from saved completion facts.
// It never loads observations, matches a route or generates playback points.
func (repository *Repository) CreateMatchingSummaries(ctx context.Context, references []activity.Reference) error {
	if len(references) == 0 {
		return nil
	}

	if len(references) > 25 {
		return activity.ErrInvalidReference
	}

	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := publishMatchingSummaries(ctx, tx.Client(), references); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func publishMatchingSummaries(ctx context.Context, client *ent.Client, references []activity.Reference) error {
	// Definition changes take this lock first, then invalidate their owner's
	// summaries. Recording/selection locks protect only this selected page.
	if err := segmentstate.LockDefinitionReads(ctx, client, references[0].UserID); err != nil {
		return err
	}

	current, err := lockSelectedReferences(ctx, client, references)
	if err != nil || len(current) == 0 {
		return err
	}

	summaries, err := readMatchingSummaries(ctx, client, current)
	if err != nil {
		return err
	}

	insert := sql.Dialect(dialect.Postgres).Insert("recording_match_summaries").Columns(
		"recording_id", "activity_id", "user_pid", "recording_sha256", "effort_count",
		"matching_complete", "playback_complete", "playback_populated", "calculated_at", "segment_count",
		"map_status", "map_reason")

	for _, reference := range current {
		summary := summaries[reference.RecordingID]
		display := activity.NewRouteDisplay(summary.MapPartCount, summary.MapPointCount)
		insert.Values(reference.RecordingID, reference.ID, reference.UserID, reference.SHA256, summary.EffortCount,
			summary.MatchingComplete, summary.PlaybackComplete(), summary.PlaybackPopulated,
			sql.Expr("CURRENT_TIMESTAMP"), summary.SegmentCount, display.Status, display.UnavailableReason)
	}

	insert.OnConflict(sql.ConflictColumns("recording_id"), sql.ResolveWithNewValues())

	query, arguments := insert.Query()
	if _, err := client.ExecContext(ctx, query, arguments...); err != nil {
		return err
	}

	return clearCompletedMatchingFailures(ctx, client, current, summaries)
}

func readMatchingSummaries(ctx context.Context, client *ent.Client, references []activity.Reference,
) (result map[uuid.UUID]activity.MatchingSummary, resultErr error) {
	ids := make([]uuid.UUID, 0, len(references))
	for _, reference := range references {
		ids = append(ids, reference.RecordingID)
	}

	rows, err := client.QueryContext(ctx, `SELECT requested.id,
 COALESCE((SELECT sum(effort_count) FROM segment_match_results WHERE recording_id=requested.id),0),
 NOT EXISTS(SELECT 1 FROM segments s WHERE s.user_pid=$1
 AND NOT EXISTS(SELECT 1 FROM segment_match_results m WHERE m.recording_id=requested.id AND m.segment_id=s.id)),
 (SELECT count(*) FROM segment_effort_views WHERE recording_id=requested.id),
 EXISTS(SELECT 1 FROM segment_effort_views WHERE recording_id=requested.id AND point_count>0),
 (SELECT count(*) FROM segment_match_results WHERE recording_id=requested.id AND effort_count>0),
 COALESCE((SELECT sum(route_source_part_count) FROM segment_match_results WHERE recording_id=requested.id),0),
 COALESCE((SELECT sum(route_source_point_count) FROM segment_match_results WHERE recording_id=requested.id),0)
 FROM unnest($2::uuid[]) requested(id)`, references[0].UserID, ids)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = make(map[uuid.UUID]activity.MatchingSummary, len(references))

	for rows.Next() {
		var id uuid.UUID

		var summary activity.MatchingSummary
		if err := rows.Scan(&id, &summary.EffortCount, &summary.MatchingComplete,
			&summary.ViewCount, &summary.PlaybackPopulated, &summary.SegmentCount,
			&summary.MapPartCount, &summary.MapPointCount); err != nil {
			return nil, err
		}

		result[id] = summary
	}

	return result, rows.Err()
}

func clearCompletedMatchingFailures(ctx context.Context, client *ent.Client, references []activity.Reference,
	summaries map[uuid.UUID]activity.MatchingSummary,
) error {
	ids := []uuid.UUID{}

	for _, reference := range references {
		if summaries[reference.RecordingID].PlaybackComplete() {
			ids = append(ids, reference.ID)
		}
	}

	if len(ids) == 0 {
		return nil
	}

	return client.Activity.Update().Where(activityrow.IDIn(ids...), activityrow.MatchingErrorNotNil()).
		ClearMatchingError().Exec(ctx)
}
