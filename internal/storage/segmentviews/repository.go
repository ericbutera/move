// Package segmentviews serves and produces saved segment analysis without provider calls.
package segmentviews

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	segmentrow "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/google/uuid"
)

type Repository struct{ client *ent.Client }

func New(client *ent.Client) *Repository { return &Repository{client: client} }

func (repository *Repository) authorize(ctx context.Context, owner, id uuid.UUID) error {
	found, err := repository.client.Segment.Query().Where(segmentrow.IDEQ(id), segmentrow.UserPidEQ(owner)).Exist(ctx)
	if err != nil {
		return err
	}

	if !found {
		return segment.ErrNotFound
	}

	return nil
}

func (repository *Repository) replace(ctx context.Context, owner, id uuid.UUID, publish func(*ent.Client) error) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	_, err = tx.Client().Segment.Query().Where(segmentrow.IDEQ(id), segmentrow.UserPidEQ(owner)).ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		return tx.Rollback()
	}

	if err != nil {
		return errors.Join(err, tx.Rollback())
	}

	if err := publish(tx.Client()); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}
