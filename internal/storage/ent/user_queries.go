package ent

import (
	"context"
	"time"

	"github.com/ericbutera/move/internal/storage/ent/user"
	"github.com/google/uuid"
)

// LockEnabledOwner takes the owner row lock until the caller's transaction commits.
func (client *UserClient) LockEnabledOwner(ctx context.Context, ownerID int) (bool, error) {
	count, err := client.Update().Where(user.IDEQ(ownerID), user.DisabledEQ(false)).
		SetUpdatedAt(time.Now()).Save(ctx)

	return count == 1, err
}

func (client *UserClient) LockActivityOwner(ctx context.Context, ownerID uuid.UUID) error {
	_, err := client.Query().Where(user.PidEQ(ownerID)).ForUpdate().Only(ctx)

	return err
}
