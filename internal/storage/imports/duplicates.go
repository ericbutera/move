package imports

import (
	"context"
	"fmt"

	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/storage/ent"
)

func (repository *Repository) findDuplicates(
	ctx context.Context, source importer.Source, metadata importer.Metadata,
) ([]importer.Duplicate, error) {
	exact, err := repository.exactDuplicates(ctx, source)
	if err != nil || len(exact) > 0 {
		return exact, err
	}

	rows, err := repository.client.ActivityImport.FindOverlapCandidates(
		ctx, source.OwnerID,
		metadata.Start.Add(-importer.ActivityOverlapWindow), metadata.End.Add(importer.ActivityOverlapWindow),
	)
	if err != nil {
		return nil, err
	}

	matches := make([]importer.Duplicate, 0)

	for _, row := range rows {
		reason := importer.DuplicateReason(metadata, row.Metadata)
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
			"This is one candidate; enable allow duplicates to create a separate activity."
		matches = append(matches, duplicate(rows[0], reason))
	}

	return matches, nil
}

// An identical file is a duplicate regardless of timestamp/parser differences.
// Start at the indexed source hash; do not mix an unbounded-date branch into overlap matching.
func (repository *Repository) exactDuplicates(
	ctx context.Context, source importer.Source,
) ([]importer.Duplicate, error) {
	rows, err := repository.client.RecordingSource.FindImportedDuplicatesByHash(
		ctx, source.OwnerID, source.SHA256,
	)
	if err != nil {
		return nil, err
	}

	matches := make([]importer.Duplicate, 0, len(rows))
	for _, row := range rows {
		matches = append(matches, duplicate(row, "This exact recording has already been imported."))
	}

	return matches, nil
}

func duplicate(row *ent.ActivityImport, reason string) importer.Duplicate {
	return importer.Duplicate{
		ID: *row.ActivityID, Title: row.Metadata.Title, Start: row.Metadata.Start,
		Location: row.Metadata.Location, Type: row.Metadata.Type, Reason: reason,
	}
}
