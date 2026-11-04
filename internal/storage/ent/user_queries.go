package ent

import (
	"context"
	"time"

	"github.com/ericbutera/move/internal/storage/ent/user"
	"github.com/google/uuid"
)

// LockEnabledUser takes the user row lock until the caller's transaction commits.
func (client *UserClient) LockEnabledUser(ctx context.Context, userID int) (bool, error) {
	count, err := client.Update().Where(user.IDEQ(userID), user.DisabledEQ(false)).
		SetUpdatedAt(time.Now()).Save(ctx)

	return count == 1, err
}

func (client *UserClient) LockActivityUser(ctx context.Context, userID uuid.UUID) error {
	_, err := client.Update().Where(user.PidEQ(userID), user.DisabledEQ(false)).SetUpdatedAt(time.Now()).Save(ctx)

	return err
}
