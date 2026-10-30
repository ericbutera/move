package ent

import (
	"context"
	"time"

	"github.com/ericbutera/move/internal/storage/ent/user"
)

// LockEnabledOwner takes the owner row lock until the caller's transaction commits.
func (client *UserClient) LockEnabledOwner(ctx context.Context, ownerID int) (bool, error) {
	count, err := client.Update().Where(user.IDEQ(ownerID), user.DisabledEQ(false)).
		SetUpdatedAt(time.Now()).Save(ctx)

	return count == 1, err
}
