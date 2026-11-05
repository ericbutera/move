package activities

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

func (repository *Repository) RecordViewFailure(ctx context.Context,
	reference activity.Reference, message string,
) error {
	return repository.recordFailure(ctx, reference, "views_error", message)
}

func (repository *Repository) RecordMatchingFailure(ctx context.Context,
	reference activity.Reference, message string,
) error {
	return repository.recordFailure(ctx, reference, "matching_error", message)
}

func (repository *Repository) RecordFitnessFailure(ctx context.Context,
	reference activity.Reference, message string,
) error {
	return repository.recordFailure(ctx, reference, "fitness_error", message)
}

func (repository *Repository) recordFailure(ctx context.Context,
	reference activity.Reference, column, message string,
) error {
	// Column names are fixed by the domain-specific methods above.
	query := "UPDATE activities SET " + column + `=NULLIF($1,'') WHERE id=$2 AND user_pid=$3
 AND recording_id=$4 AND recording_sha256=$5 AND deleted_at IS NULL AND ` + column + ` IS DISTINCT FROM NULLIF($1,'')`
	_, err := repository.client.ExecContext(ctx,
		query, message, reference.ID, reference.UserID, reference.RecordingID, reference.SHA256)

	return err
}

func (repository *Repository) SelectedReference(ctx context.Context,
	owner, id uuid.UUID,
) (activity.Reference, error) {
	source, err := repository.ReplacementSource(ctx, owner, id)

	return source.Expected, err
}

func readFailures(ctx context.Context, client *ent.Client, id uuid.UUID, result *models.ActivityAnalysis) error {
	row, err := client.Activity.Get(ctx, id)
	if err != nil {
		return err
	}

	result.ViewsError, result.MatchingError, result.FitnessError = row.ViewsError, row.MatchingError, row.FitnessError
	result.ClimbsError = row.ClimbsError
	result.HeartRateZonesError = row.HeartRateZonesError

	return nil
}

func (repository *Repository) RecordClimbFailure(ctx context.Context,
	reference activity.Reference, message string,
) error {
	return repository.recordFailure(ctx, reference, "climbs_error", message)
}

func (repository *Repository) RecordHeartRateZoneFailure(ctx context.Context,
	reference activity.Reference, message string,
) error {
	return repository.recordFailure(ctx, reference, "heart_rate_zones_error", message)
}
