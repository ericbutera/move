package storage

import (
	"context"

	"github.com/ericbutera/move/internal/storage/ent/stravaconnection"
	"github.com/google/uuid"
)

// RemoveLink updates account status without touching saved activities or accepted workflows.
func (repository *Repository) RemoveLink(ctx context.Context, link uuid.UUID) error {
	_, err := repository.client.StravaConnection.Delete().
		Where(stravaconnection.AppIDEQ(repository.appID), stravaconnection.LinkIDEQ(link)).Exec(ctx)

	return err
}
