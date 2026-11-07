package bucket

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"path"
	"strings"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/core/observability"
	"github.com/google/uuid"
	"gocloud.dev/blob"
	"gocloud.dev/gcerrors"
)

const (
	MaxArchiveBytes  int64 = 8 * 1024 * 1024 * 1024
	MaxArtifactBytes int64 = 32 * 1024 * 1024
)

var ErrTooLarge = errors.New("uploaded file exceeds the size limit")

type limitedWriter struct {
	destination io.Writer
	remaining   int64
}

func (writer *limitedWriter) Write(data []byte) (int, error) {
	if int64(len(data)) > writer.remaining {
		return 0, ErrTooLarge
	}

	n, err := writer.destination.Write(data)
	writer.remaining -= int64(n)

	return n, err
}

// WriteArchive streams an upload to a temporary object, then publishes its content-addressed original.
// The original filename remains metadata; the archive is never buffered in a byte slice.
func (bucket *Bucket) WriteArchive(ctx context.Context, owner uuid.UUID, filename string,
	reader io.Reader,
) (activity.Import, error) {
	return bucket.writeStream(ctx, owner, filename, activity.ExtensionZIP, MaxArchiveBytes, func(writer io.Writer) error {
		_, err := io.Copy(writer, reader)

		return err
	})
}

// WriteArtifact publishes bounded extraction/report/metadata output only after the writer closes successfully.
func (bucket *Bucket) WriteArtifact(ctx context.Context, owner uuid.UUID, filename string,
	produce func(io.Writer) error,
) (activity.ObjectReference, error) {
	source, err := bucket.writeStream(ctx, owner, filename, strings.ToLower(path.Ext(filename)), MaxArtifactBytes, produce)

	return activity.ObjectReference{URI: source.RawActivity, SHA256: source.SHA256}, err
}

func (bucket *Bucket) writeStream(ctx context.Context, owner uuid.UUID, filename, extension string, limit int64,
	produce func(io.Writer) error,
) (result activity.Import, resultErr error) {
	ctx, finish := observability.StartIO(ctx, "storage.write-original")
	defer func() { finish(resultErr) }()

	pending := path.Join(owner.String(), "pending", uuid.NewString())
	defer func() { resultErr = errors.Join(resultErr, bucket.removePending(ctx, pending)) }()

	writing, cancel := context.WithCancel(ctx)
	defer cancel()

	writer, err := bucket.bucket.NewWriter(writing, pending, &blob.WriterOptions{
		Metadata:           map[string]string{"original_filename": filename},
		ContentDisposition: mime.FormatMediaType("attachment", map[string]string{"filename": filename}),
	})
	if err != nil {
		return activity.Import{}, err
	}

	hash := sha256.New()

	bounded := &limitedWriter{destination: io.MultiWriter(writer, hash), remaining: limit}
	if err := produce(bounded); err != nil {
		cancel()

		return activity.Import{}, errors.Join(err, writer.Close())
	}

	if bounded.remaining == limit {
		cancel()

		return activity.Import{}, errors.Join(activity.ErrInvalidRecording, writer.Close())
	}

	if err := writer.Close(); err != nil {
		return activity.Import{}, err
	}

	digest := hex.EncodeToString(hash.Sum(nil))

	key := path.Join(owner.String(), digest[:2], digest+extension)
	if err := bucket.bucket.Copy(ctx, key, pending, nil); err != nil {
		return activity.Import{}, err
	}

	return activity.Import{
		UserID: owner, RawActivity: bucket.uri.JoinPath(key).String(), SHA256: digest,
		OriginalFilename: filename,
	}, nil
}

func (bucket *Bucket) removePending(ctx context.Context, key string) error {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()

	err := bucket.bucket.Delete(cleanup, key)
	if gcerrors.Code(err) == gcerrors.NotFound {
		return nil
	}

	return err
}
