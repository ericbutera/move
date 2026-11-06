package segmentviews

import (
	"context"
	"errors"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	segmentrow "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/google/uuid"
)

// CreateOverallStandings publishes at most ten riders and freezes new earned results.
func (repository *Repository) CreateOverallStandings(ctx context.Context, id uuid.UUID) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	_, err = tx.Client().Segment.Query().Where(segmentrow.IDEQ(id)).ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		return tx.Rollback()
	}

	if err != nil {
		return errors.Join(err, tx.Rollback())
	}

	err = publishOverallStandings(ctx, tx.Client(), id)
	if err != nil {
		return errors.Join(err, tx.Rollback())
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	// Release the definition lock before taking any recording/selection locks.
	return publishOverallActivitySummaries(ctx, repository.client, id)
}

func publishOverallStandings(ctx context.Context, client *ent.Client, id uuid.UUID) error {
	if _, err := client.ExecContext(ctx, "DELETE FROM segment_overall_standings WHERE segment_id=$1", id); err != nil {
		return err
	}

	ranks, err := readOverallStandings(ctx, client, id)
	if err != nil {
		return err
	}

	if err := writeOverallStandings(ctx, client, id, ranks); err != nil {
		return err
	}

	return recordOverallAwards(ctx, client, id)
}

func recordOverallAwards(ctx context.Context, client *ent.Client, id uuid.UUID) error {
	_, err := client.ExecContext(ctx, `INSERT INTO segment_overall_awards
 (effort_id,segment_id,segment_title,user_pid,activity_id,recording_id,rank,started_at,started_at_ns,duration_seconds)
 SELECT e.effort_id,e.segment_id,d.title,e.user_pid,e.activity_id,e.recording_id,s.rank,e.started_at,e.started_at_ns,e.duration_seconds
 FROM segment_overall_standings s JOIN segment_global_efforts e USING(effort_id) JOIN segments d ON d.id=e.segment_id
 WHERE s.segment_id=$1 ON CONFLICT(effort_id) DO NOTHING`, id)

	return err
}

// The table has a composite (segment_id,user_pid) key; this bounded batch copies Go-ranked facts.
func writeOverallStandings(ctx context.Context, client *ent.Client, id uuid.UUID, ranks []segment.OverallStanding) error {
	if len(ranks) == 0 {
		return nil
	}

	insert := sql.Dialect(dialect.Postgres).Insert("segment_overall_standings").Columns("segment_id", "user_pid", "effort_id", "rank")
	for _, standing := range ranks {
		insert.Values(id, standing.RiderID, standing.EffortID, standing.Rank)
	}

	query, args := insert.Query()
	_, err := client.ExecContext(ctx, query, args...)

	return err
}
