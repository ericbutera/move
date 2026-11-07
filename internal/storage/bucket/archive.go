package bucket

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/core/observability"
	"github.com/google/uuid"
)

// Archive materializes one bounded ZIP on worker scratch disk, never in a byte slice.
// Local ReaderAt avoids an object-storage request for every decompressor read.
type Archive struct {
	*os.File

	Size int64
}

func (file *Archive) Close() error { return errors.Join(file.File.Close(), os.Remove(file.Name())) }

// OpenArchive verifies the retained source while streaming it to disposable worker storage.
func (bucket *Bucket) OpenArchive(ctx context.Context, source activity.Import,
	directory string,
) (result *Archive, resultErr error) {
	ctx, finish := observability.StartIO(ctx, "storage.read-archive")
	defer func() { finish(resultErr) }()

	key, err := bucket.key(source.RawActivity, source.UserID.String())
	if err != nil {
		return nil, err
	}

	attrs, err := bucket.bucket.Attributes(ctx, key)
	if err != nil {
		return nil, err
	}

	if attrs.Size <= 0 || attrs.Size > MaxArchiveBytes {
		return nil, activity.ErrInvalidRecording
	}

	reader, err := bucket.bucket.NewReader(ctx, key, nil)
	if err != nil {
		return nil, err
	}

	defer func() { resultErr = errors.Join(resultErr, reader.Close()) }()

	file, err := os.CreateTemp(directory, "source-*.zip")
	if err != nil {
		return nil, err
	}

	archive := &Archive{File: file, Size: attrs.Size}
	hash := sha256.New()

	n, readErr := io.Copy(io.MultiWriter(file, hash), io.LimitReader(reader, MaxArchiveBytes+1))
	if readErr == nil && (n != attrs.Size || hex.EncodeToString(hash.Sum(nil)) != source.SHA256) {
		readErr = activity.ErrInvalidRecording
	}

	if readErr != nil {
		return nil, errors.Join(readErr, archive.Close())
	}

	return archive, nil
}

// ReadArtifact is for retained source metadata and import reports, never for a bulk archive or full recording.
func (bucket *Bucket) ReadArtifact(ctx context.Context, owner uuid.UUID,
	reference activity.ObjectReference,
) ([]byte, error) {
	return bucket.ReadRawActivity(ctx, activity.Import{
		UserID: owner, RawActivity: reference.URI, SHA256: reference.SHA256,
	})
}

func (bucket *Bucket) WriteMetadata(ctx context.Context, owner uuid.UUID, value activity.SourceMetadata,
) (activity.ObjectReference, error) {
	return bucket.WriteArtifact(ctx, owner, "source.json", func(writer io.Writer) error {
		return json.NewEncoder(writer).Encode(value)
	})
}

func (bucket *Bucket) ReadMetadata(ctx context.Context, source activity.Import) (activity.SourceMetadata, error) {
	var value activity.SourceMetadata
	if source.Metadata == nil {
		return value, nil
	}

	data, err := bucket.ReadArtifact(ctx, source.UserID, *source.Metadata)
	if err != nil {
		return value, err
	}

	if err := json.Unmarshal(data, &value); err != nil {
		return value, activity.ErrInvalidRecording
	}

	if value.OriginalSHA256 != source.SHA256 || value.ActivityID == "" || value.Provider == "" {
		return value, activity.ErrInvalidReference
	}

	return value, nil
}
