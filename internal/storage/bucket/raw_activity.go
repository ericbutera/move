package bucket

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"mime"
	"path"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"gocloud.dev/blob"
)

// WriteRawActivity saves one bounded upload using its content hash.
// The caller supplies a validated extension; the original filename is kept only as metadata.
func (bucket *Bucket) WriteRawActivity(
	ctx context.Context, userID uuid.UUID, originalFilename, extension string, rawActivity []byte,
) (activity.Import, error) {
	digest := sha256.Sum256(rawActivity)
	hash := hex.EncodeToString(digest[:])
	key := path.Join(userID.String(), hash[:2], hash+extension)

	// Bulk archives must stream to a Writer rather than buffering bytes for WriteAll.
	options := &blob.WriterOptions{
		Metadata:           map[string]string{"original_filename": originalFilename},
		ContentDisposition: mime.FormatMediaType("attachment", map[string]string{"filename": originalFilename}),
	}

	if err := bucket.bucket.WriteAll(ctx, key, rawActivity, options); err != nil {
		return activity.Import{}, err
	}

	return activity.Import{
		UserID: userID, RawActivity: bucket.uri.JoinPath(key).String(), SHA256: hash,
		OriginalFilename: originalFilename,
	}, nil
}
