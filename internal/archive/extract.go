// Package archive extracts supported activity originals and bounded manifests from account exports.
package archive

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/bucket"
)

const (
	BatchSize        = 50
	MaxActivities    = 20000
	maxMembers       = 100000
	maxOriginalBytes = 50 * 1024 * 1024
	maxNestedBytes   = 512 * 1024 * 1024
)

var ErrInvalidArchive = errors.New("unsupported or invalid activity history archive")

type Extractor struct{ objects *bucket.Bucket }

func New(objects *bucket.Bucket) *Extractor { return &Extractor{objects: objects} }

// Extract starts extraction from the retained source without a previous checkpoint.
func (extractor *Extractor) Extract(ctx context.Context, source activity.Import,
	provider activity.Provider,
) (activity.ArchiveManifest, error) {
	return extractor.Resume(ctx, source, provider, Checkpoint{}, nil)
}

// Resume restores the last delivered heartbeat. Completed originals and manifest
// pages are reused; the current ZIP is reopened/verified on disposable disk.
func (extractor *Extractor) Resume(ctx context.Context, source activity.Import,
	provider activity.Provider, checkpoint Checkpoint, progress func(Checkpoint),
) (result activity.ArchiveManifest, resultErr error) {
	if checkpoint.Version == 0 {
		checkpoint = Checkpoint{Version: 1, Owner: source.UserID, ArchiveSHA256: source.SHA256, Provider: provider}
	}

	if err := checkpoint.validate(source, provider); err != nil {
		return result, err
	}

	builder := builder{source: source, objects: extractor.objects, state: checkpoint, progress: progress}
	builder.advance(checkpoint.Part, checkpoint.Offset)

	original, err := extractor.objects.OpenArchive(ctx, source)
	if err != nil {
		return result, err
	}

	defer func() { resultErr = errors.Join(resultErr, original.Close()) }()

	archive, err := zip.NewReader(original, original.Size)
	if err != nil {
		return result, invalid("cannot open ZIP")
	}

	if err := builder.index(archive); err != nil {
		return result, err
	}

	switch provider {
	case activity.ProviderStrava:
		err = builder.strava(ctx, archive)
	case activity.ProviderGarmin:
		err = builder.garmin(ctx, archive)
	default:
		err = invalid("unknown export provider")
	}

	if err != nil {
		return result, err
	}

	return builder.manifest(ctx)
}

type builder struct {
	source   activity.Import
	objects  *bucket.Bucket
	entries  map[string]*zip.File
	state    Checkpoint
	progress func(Checkpoint)
}

func invalid(message string) error { return fmt.Errorf("%w: %s", ErrInvalidArchive, message) }

func (builder *builder) index(archive *zip.Reader) error {
	if len(archive.File) > maxMembers {
		return invalid("too many ZIP entries")
	}

	builder.entries = map[string]*zip.File{}

	for _, file := range archive.File {
		name := strings.TrimSuffix(file.Name, "/")
		if name == "" || strings.Contains(name, "\\") || path.IsAbs(name) || path.Clean(name) != name ||
			name == ".." || strings.HasPrefix(name, "../") || len(name) > 4096 {
			return invalid("unsafe ZIP entry path")
		}

		if file.FileInfo().IsDir() {
			continue
		}

		if builder.entries[name] != nil {
			return invalid("duplicate ZIP entry path")
		}

		builder.entries[name] = file
	}

	return nil
}

func (builder *builder) retain(ctx context.Context, file *zip.File, metadata *activity.SourceMetadata) error {
	name, extension, wrapped := fileFormat(file.Name)
	if extension == "" {
		builder.state.Skipped++

		return nil
	}

	reader, err := openMember(file, wrapped)
	if err != nil {
		return builder.emit(ctx, activity.ArchiveEntry{Filename: name, Error: "Cannot open activity file"})
	}

	data, readErr := io.ReadAll(io.LimitReader(reader, maxOriginalBytes+1))

	readErr = errors.Join(readErr, reader.Close())
	if readErr != nil || len(data) == 0 || len(data) > maxOriginalBytes {
		return builder.emit(ctx, activity.ArchiveEntry{Filename: name, Error: "Activity file is empty, corrupt or too large"})
	}

	source, err := builder.objects.WriteRawActivity(ctx, builder.source.UserID, name, extension, data)
	if err != nil {
		return err
	}

	if metadata != nil {
		metadata.OriginalSHA256 = source.SHA256

		reference, err := builder.objects.WriteMetadata(ctx, source.UserID, *metadata)
		if err != nil {
			return err
		}

		source.Metadata = &reference
	}

	descriptor := activity.Source(source)

	return builder.emit(ctx, activity.ArchiveEntry{Filename: name, Source: &descriptor})
}

func fileFormat(name string) (string, string, bool) {
	name = path.Base(name)

	wrapped := strings.HasSuffix(strings.ToLower(name), ".gz")
	if wrapped {
		name = name[:len(name)-3]
	}

	if len(name) > 255 {
		return name, "", wrapped
	}

	extension := strings.ToLower(path.Ext(name))
	switch extension {
	case ".fit", ".gpx", ".tcx", ".json":
		return name, extension, wrapped
	default:
		return name, "", wrapped
	}
}
