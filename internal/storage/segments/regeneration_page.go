package segments

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

// MatchRegenerationPage records distant empty completions together, then runs
// ordinary source-guarded matching only for nearby or previously positive pairs.
func (repository *Repository) MatchRegenerationPage(ctx context.Context, page segment.RegenerationPage) ([]activity.Reference, error) {
	if err := page.Validate(); err != nil {
		return nil, err
	}

	remaining, err := repository.completeExcludedPage(ctx, page)
	if err != nil {
		return nil, err
	}

	var matchErr error
	for _, reference := range remaining {
		matchErr = errors.Join(matchErr, repository.MatchDefinition(ctx, reference, page.Definition.ID))
	}

	if matchErr != nil {
		return nil, matchErr
	}

	positive, err := positiveRegenerationRecordings(ctx, repository.client, page)
	if err != nil {
		return nil, err
	}

	views := []activity.Reference{}

	for _, reference := range page.Activities {
		if positive[reference.RecordingID] {
			views = append(views, reference)
		}
	}

	return views, nil
}

func positiveRegenerationRecordings(ctx context.Context, client *ent.Client, page segment.RegenerationPage) (result map[uuid.UUID]bool, resultErr error) {
	ids := regenerationRecordingIDs(page.Activities)

	rows, err := client.QueryContext(ctx, `SELECT recording_id FROM segment_match_results
 WHERE segment_id=$1 AND recording_id=ANY($2::uuid[]) AND effort_count>0
 UNION SELECT recording_id FROM segment_global_efforts WHERE segment_id=$1 AND recording_id=ANY($2::uuid[])`, page.Definition.ID, ids)
	if err != nil {
		return nil, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = make(map[uuid.UUID]bool, len(ids))

	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		result[id] = true
	}

	return result, rows.Err()
}

func regenerationRecordingIDs(references []activity.Reference) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(references))
	for _, reference := range references {
		ids = append(ids, reference.RecordingID)
	}

	return ids
}
