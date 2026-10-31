package bulk

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"path"
	"path/filepath"
	"strings"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/bulk"
	"github.com/ericbutera/move/internal/bulk/archive"
	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/recording"
	"github.com/google/uuid"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
)

type SourceRepository interface {
	Source(context.Context, uuid.UUID, uuid.UUID) (activityimport.Source, error)
	Retain(context.Context, activityimport.Source) error
}

type ItemRepository interface {
	Item(context.Context, bulk.Key) (bulk.Item, error)
	Job(context.Context, bulk.Key) (bulk.Job, error)
	ReserveSource(context.Context, bulk.Item, int64) error
}

type Retention struct {
	archives   string
	activities string
	sources    SourceRepository
	repository ItemRepository
}

func NewRetention(archives, activities string, sources SourceRepository, repository ItemRepository) *Retention {
	return &Retention{archives: archives, activities: activities, sources: sources, repository: repository}
}

func (retention *Retention) Retain(
	ctx context.Context, input bulk.Item, provider bulk.Provider,
) (activityimport.Command, error) {
	item, err := retention.repository.Item(ctx, input.Key)
	if err != nil {
		return activityimport.Command{}, err
	}

	job, err := retention.repository.Job(ctx, bulk.Key{ID: item.JobID, OwnerID: item.OwnerID})
	if err != nil {
		return activityimport.Command{}, err
	}

	item.AttemptID = input.AttemptID
	if job.AttemptID != input.AttemptID || input.JobID != item.JobID || !job.Inventoried || job.Provider != provider {
		return activityimport.Command{}, bulk.ErrProgress
	}

	command := activityimport.NewInput(item.OwnerID, item.ID, false)
	if _, err = retention.sources.Source(ctx, item.OwnerID, item.ID); err == nil {
		return command, nil
	}

	if !errors.Is(err, importer.ErrNotFound) {
		return command, err
	}

	source, err := retention.extract(ctx, item, provider)
	if err != nil {
		return command, err
	}

	return command, retention.sources.Retain(ctx, source)
}

func (retention *Retention) extract(
	ctx context.Context, item bulk.Item, provider bulk.Provider,
) (activityimport.Source, error) {
	if item.Entry.Error != "" {
		return activityimport.Source{}, invalidActivity()
	}

	name, err := sourceFilename(item.Entry.Name, provider)
	if err != nil {
		return activityimport.Source{}, err
	}

	reader, offset, err := retention.open(ctx, item)
	if err != nil {
		return activityimport.Source{}, archiveFailure(err)
	}
	defer reader.Close()

	if offset < 0 || offset >= len(reader.File) {
		return activityimport.Source{}, invalidActivity()
	}

	data, readErr := activityBytes(ctx, reader.File[offset], item.Entry.Name)
	if len(data) > 0 {
		if err = retention.repository.ReserveSource(ctx, item, int64(len(data))); err != nil {
			return activityimport.Source{}, archiveFailure(err)
		}
	}

	if readErr != nil {
		return activityimport.Source{}, readErr
	}

	target := filepath.Join(retention.activities, item.ID.String())
	if err = archive.PersistStream(target, bytes.NewReader(data), recording.MaxRecordingSize); err != nil {
		return activityimport.Source{}, err
	}

	digest := sha256.Sum256(data)
	source := activityimport.Source{
		ID: item.ID, OwnerID: item.OwnerID, Filename: name, SHA256: hex.EncodeToString(digest[:]), Size: int64(len(data)),
	}

	return source, nil
}

func (retention *Retention) open(ctx context.Context, item bulk.Item) (*zip.ReadCloser, int, error) {
	location := filepath.Join(retention.archives, item.JobID.String())

	original, err := archive.Open(location)
	if err != nil {
		return nil, 0, err
	}

	if item.Entry.Inner < 0 {
		return original, item.Entry.Outer, nil
	}

	defer original.Close()

	if item.Entry.Outer < 0 || item.Entry.Outer >= len(original.File) {
		return nil, 0, archive.ErrArchive
	}

	pulse := func() error {
		activity.RecordHeartbeat(ctx, item.ID)

		return ctx.Err()
	}
	nested, err := archive.RetainNested(location, item.Entry.Outer, original.File[item.Entry.Outer], pulse)

	return nested, item.Entry.Inner, err
}

func sourceFilename(name string, provider bulk.Provider) (string, error) {
	name = strings.TrimSuffix(strings.ToLower(path.Base(name)), ".gz")
	if archive.ActivityFile(name) {
		return name, nil
	}

	if provider == bulk.Strava && path.Ext(name) == ".json" {
		return strings.TrimSuffix(name, ".json") + ".strava.json", nil
	}

	return "", invalidActivity()
}

func activityBytes(ctx context.Context, file *zip.File, name string) ([]byte, error) {
	if file.UncompressedSize64 > uint64(recording.MaxRecordingSize) {
		return nil, invalidActivity()
	}

	source, err := file.Open()
	if err != nil {
		return nil, invalidActivity()
	}
	defer source.Close()

	var reader io.Reader = source
	if strings.HasSuffix(strings.ToLower(name), ".gz") {
		inflated, gzipErr := gzip.NewReader(reader)
		if gzipErr != nil {
			return nil, invalidActivity()
		}
		defer inflated.Close()

		reader = inflated
	}

	pulse := func() error {
		activity.RecordHeartbeat(ctx, name)

		return ctx.Err()
	}
	data, err := io.ReadAll(io.LimitReader(archive.ProgressReader(reader, pulse), recording.MaxRecordingSize+1))

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	if err != nil || len(data) == 0 || int64(len(data)) > recording.MaxRecordingSize {
		return data, invalidActivity()
	}

	return data, nil
}

func invalidActivity() error {
	return temporal.NewNonRetryableApplicationError(
		"Activity file is missing, unsupported or invalid", bulk.InvalidActivity, nil,
	)
}
