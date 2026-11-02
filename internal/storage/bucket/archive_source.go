package bucket

import (
	"context"
	"encoding/hex"
	"path"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"gocloud.dev/gcerrors"
)

// ArchiveSource restores a retained upload for owner-scoped status/retry without another upload.
func (bucket *Bucket) ArchiveSource(ctx context.Context, owner uuid.UUID, hash string) (activity.Import, error) {
	decoded, err := hex.DecodeString(hash)
	if err != nil || len(decoded) != 32 {
		return activity.Import{}, activity.ErrNotFound
	}

	key := path.Join(owner.String(), hash[:2], hash+activity.ExtensionZIP)

	attrs, err := bucket.bucket.Attributes(ctx, key)
	if gcerrors.Code(err) == gcerrors.NotFound {
		return activity.Import{}, activity.ErrNotFound
	}

	if err != nil {
		return activity.Import{}, err
	}

	return activity.Import{
		UserID: owner, SHA256: hash, RawActivity: bucket.uri.JoinPath(key).String(),
		OriginalFilename: attrs.Metadata["original_filename"],
	}, nil
}
