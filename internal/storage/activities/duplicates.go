package activities

import (
	"context"
	"fmt"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/storage/ent"
)

func (repository *Repository) findDuplicates(
	ctx context.Context, activityFile activities.ActivityFile, metadata activities.Metadata,
) ([]activities.Duplicate, error) {
	exact, err := repository.exactDuplicates(ctx, activityFile)
	if err != nil || len(exact) > 0 {
		return exact, err
	}

	rows, err := repository.client.ActivityImport.FindOverlapCandidates(
		ctx, activityFile.OwnerID,
		metadata.Start.Add(-activities.ActivityOverlapWindow), metadata.End.Add(activities.ActivityOverlapWindow),
	)
	if err != nil {
		return nil, err
	}

	matches := make([]activities.Duplicate, 0)

	for _, row := range rows {
		reason := activities.DuplicateReason(metadata, row.Metadata)
		if reason == "" {
			continue
		}

		matches = append(matches, duplicate(row, reason))
		if len(matches) == ent.DuplicateResultLimit {
			break
		}
	}

	if len(rows) > ent.DuplicateCandidateLimit && len(matches) == 0 {
		reason := fmt.Sprintf("More than %d overlapping records need review. ", ent.DuplicateCandidateLimit) +
			"This upload was ignored; delete the matching activity before reprocessing."
		matches = append(matches, duplicate(rows[0], reason))
	}

	return matches, nil
}

// An identical file is a duplicate regardless of timestamp/parser differences.
// Start at the indexed source hash; do not mix an unbounded-date branch into overlap matching.
func (repository *Repository) exactDuplicates(
	ctx context.Context, activityFile activities.ActivityFile,
) ([]activities.Duplicate, error) {
	rows, err := repository.client.ActivitySource.FindImportedDuplicatesByHash(
		ctx, activityFile.OwnerID, activityFile.SHA256,
	)
	if err != nil {
		return nil, err
	}

	matches := make([]activities.Duplicate, 0, len(rows))
	for _, row := range rows {
		matches = append(matches, duplicate(row, "This exact activity has already been imported."))
	}

	return matches, nil
}

func duplicate(row *ent.ActivityImport, reason string) activities.Duplicate {
	return activities.Duplicate{
		ID: *row.ActivityID, Title: row.Metadata.Title, Start: row.Metadata.Start,
		Location: row.Metadata.Location, Type: row.Metadata.Type, Reason: reason,
	}
}
