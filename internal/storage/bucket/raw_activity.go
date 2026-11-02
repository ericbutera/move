package bucket

import (
	"bytes"
	"context"
	"io"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// WriteRawActivity publishes a bounded original through the same content-addressed writer as archives.
func (bucket *Bucket) WriteRawActivity(ctx context.Context, owner uuid.UUID,
	filename, extension string, data []byte,
) (activity.Import, error) {
	return bucket.writeStream(ctx, owner, filename, extension, activity.MaxFileBytes, func(writer io.Writer) error {
		_, err := io.Copy(writer, bytes.NewReader(data))

		return err
	})
}
