package bucket

import (
	"context"
	"io"
	"path"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// WriteStream exposes the bounded publication seam to external unit tests.
func WriteStream(ctx context.Context, storage *Bucket, owner uuid.UUID, name string, limit int64,
	produce func(io.Writer) error,
) (activity.Import, error) {
	return storage.writeStream(ctx, owner, name, strings.ToLower(path.Ext(name)), limit, produce)
}
