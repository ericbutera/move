package segments

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	row "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/ericbutera/move/internal/storage/segmentstate"
	"github.com/google/uuid"
)

func (repository *Repository) ExportSegments(ctx context.Context, owner, after uuid.UUID) (segment.Collection, error) {
	definitions, err := repository.definitions(ctx, owner, after)

	result := segment.Collection{Format: segment.CollectionFormat, Segments: []segment.TransferEntry{}}
	if err != nil {
		return result, err
	}

	for _, definition := range definitions {
		result.Segments = append(result.Segments, segment.TransferFrom(definition.SavedSegment, definition.Points))
	}

	if len(definitions) == 25 {
		result.NextCursor = definitions[len(definitions)-1].ID.String()
	}

	return result, nil
}

// ImportDefinition serializes transfers with ordinary definition mutations for this owner.
func (repository *Repository) ImportDefinition(ctx context.Context, owner uuid.UUID, entry segment.TransferEntry, value segment.Definition) (segment.SavedSegment, bool, error) {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return segment.SavedSegment{}, false, err
	}

	id, skipped, err := importDefinition(ctx, tx.Client(), owner, entry, value)
	if err != nil {
		return segment.SavedSegment{}, false, errors.Join(err, tx.Rollback())
	}

	if err := tx.Commit(); err != nil {
		return segment.SavedSegment{}, false, err
	}

	saved, err := repository.Get(ctx, owner, id)

	return saved, skipped, err
}

func importDefinition(ctx context.Context, client *ent.Client, owner uuid.UUID, entry segment.TransferEntry, value segment.Definition) (uuid.UUID, bool, error) {
	if err := segmentstate.LockDefinitionChanges(ctx, client, owner); err != nil {
		return uuid.Nil, false, err
	}

	id, err := exactTransferDuplicate(ctx, client, owner, entry)
	if err != nil || id != uuid.Nil {
		return id, true, err
	}

	if err := createDefinition(ctx, client, owner, value); err != nil {
		return uuid.Nil, false, err
	}

	id, err = client.Segment.Query().Where(row.UserPidEQ(owner), row.Sha256EQ(value.SHA256)).OnlyID(ctx)

	return id, false, err
}

func exactTransferDuplicate(ctx context.Context, client *ent.Client, owner uuid.UUID, entry segment.TransferEntry) (uuid.UUID, error) {
	after := uuid.Nil
	for {
		rows, err := client.Segment.Query().Where(row.UserPidEQ(owner), row.ModeEQ(entry.Mode), row.IDGT(after)).Order(row.ByID()).Limit(25).All(ctx)
		if err != nil {
			return uuid.Nil, err
		}

		for _, saved := range rows {
			points, err := ReadPoints(ctx, client, saved.ID)
			if err != nil {
				return uuid.Nil, err
			}

			if entry.Matches(saved.Mode, points) {
				return saved.ID, nil
			}

			after = saved.ID
		}

		if len(rows) < 25 {
			return uuid.Nil, nil
		}
	}
}
