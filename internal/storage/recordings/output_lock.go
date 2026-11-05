package recordings

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/storage/ent"
	recordingrow "github.com/ericbutera/move/internal/storage/ent/recording"
	"github.com/google/uuid"
)

// OutputLock serializes derived writers without blocking references to the immutable recording key.
func OutputLock(options *sql.LockOptions) {
	options.Strength = sql.LockNoKeyUpdate
}

// LockOutputs holds one recording through output publication inside the caller's transaction.
func LockOutputs(ctx context.Context, client *ent.Client, id uuid.UUID) error {
	_, err := client.Recording.Query().Where(recordingrow.IDEQ(id)).ForUpdate(OutputLock).IDs(ctx)

	return err
}
