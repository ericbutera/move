package bucket

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/core/observability"
)

// key restricts reads to this bucket and owner, for immutable originals.
func (bucket *Bucket) key(uri string, owner string) (string, error) {
	reference, err := url.Parse(uri)
	if err != nil {
		return "", activity.ErrInvalidReference
	}

	key := strings.TrimPrefix(reference.Path, bucket.uri.Path)
	if reference.Scheme != bucket.uri.Scheme || reference.Host != bucket.uri.Host || reference.RawQuery != "" ||
		reference.Fragment != "" || !strings.HasPrefix(reference.Path, bucket.uri.Path) || path.Clean(key) != key ||
		!strings.HasPrefix(key, owner+"/") {
		return "", activity.ErrInvalidReference
	}

	return key, nil
}

// ReadRawActivity reads the original once and checks its immutable identity before parsing.
func (bucket *Bucket) ReadRawActivity(ctx context.Context, source activity.Import) (result []byte, resultErr error) {
	ctx, finish := observability.StartIO(ctx, "storage.read-original")
	defer func() { finish(resultErr) }()

	key, err := bucket.key(source.RawActivity, source.UserID.String())
	if err != nil {
		return nil, err
	}

	reader, err := bucket.bucket.NewReader(ctx, key, nil)
	if err != nil {
		return nil, err
	}

	data, readErr := io.ReadAll(io.LimitReader(reader, activity.MaxFileBytes+1))
	if err := errors.Join(readErr, reader.Close()); err != nil {
		return nil, err
	}

	digest := sha256.Sum256(data)
	if len(data) == 0 || len(data) > activity.MaxFileBytes || hex.EncodeToString(digest[:]) != source.SHA256 {
		return nil, fmt.Errorf("%w: original size or hash mismatch", activity.ErrInvalidRecording)
	}

	return data, nil
}
