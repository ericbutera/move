package segments

import (
	"context"

	"github.com/ericbutera/move/internal/segment"
	row "github.com/ericbutera/move/internal/storage/ent/segment"
)

// SetProcessing cannot change a deleted or later re-uploaded definition instance.
func (repository *Repository) SetProcessing(ctx context.Context,
	reference segment.Reference, status segment.ProcessingStatus,
) (bool, error) {
	count, err := repository.client.Segment.Update().Where(
		row.IDEQ(reference.ID), row.UserPidEQ(reference.UserID), row.CreatedAtEQ(reference.CreatedAt), row.Sha256EQ(reference.SHA256),
	).SetProcessingStatus(string(status)).Save(ctx)

	return count > 0, err
}
