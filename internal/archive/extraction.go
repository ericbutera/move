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
	BatchSize     = 50
	MaxActivities = 20000
	MaxEntries    = 100000

	maxNestedBytes = 512 * 1024 * 1024
)

var ErrInvalidArchive = errors.New("unsupported or invalid activity history archive")

// Extract reads provider-specific entries using the shared retention and checkpoint operations.
type Extract func(context.Context, *Extraction, *zip.Reader) error

type Extractor struct{ objects *bucket.Bucket }

func New(objects *bucket.Bucket) *Extractor { return &Extractor{objects: objects} }

// Extract starts extraction from the retained source without a previous checkpoint.
func (extractor *Extractor) Extract(ctx context.Context, source activity.Import,
	provider activity.Provider, extract Extract,
) (activity.ArchiveManifest, error) {
	return extractor.Resume(ctx, source, provider, extract, CheckpointReference{}, nil)
}

// Resume restores the last delivered heartbeat. Completed originals and manifest
// pages are reused; the current ZIP is reopened/verified on disposable disk.
func (extractor *Extractor) Resume(ctx context.Context, source activity.Import,
	provider activity.Provider, extract Extract, reference CheckpointReference, progress func(CheckpointReference),
) (result activity.ArchiveManifest, resultErr error) {
	checkpoint, err := extractor.ReadCheckpoint(ctx, source, provider, reference)
	if err != nil {
		return result, err
	}

	extraction := Extraction{source: source, objects: extractor.objects, state: checkpoint, progress: progress}
	if err := extraction.Advance(ctx, checkpoint.Part, checkpoint.Offset); err != nil {
		return result, err
	}

	original, err := extractor.objects.OpenArchive(ctx, source)
	if err != nil {
		return result, err
	}

	defer func() { resultErr = errors.Join(resultErr, original.Close()) }()

	archive, err := zip.NewReader(original, original.Size)
	if err != nil {
		return result, Invalid("cannot open ZIP")
	}

	if err := extraction.Index(archive); err != nil {
		return result, err
	}

	err = extract(ctx, &extraction, archive)
	if err != nil {
		return result, err
	}

	return extraction.manifest(ctx)
}

type Extraction struct {
	source   activity.Import
	objects  *bucket.Bucket
	entries  map[string]*zip.File
	state    Checkpoint
	progress func(CheckpointReference)
}

func Invalid(message string) error { return fmt.Errorf("%w: %s", ErrInvalidArchive, message) }

func (extraction *Extraction) Index(archive *zip.Reader) error {
	if len(archive.File) > MaxEntries {
		return Invalid("too many ZIP entries")
	}

	extraction.entries = map[string]*zip.File{}

	for _, file := range archive.File {
		name := strings.TrimSuffix(file.Name, "/")
		if name == "" || strings.Contains(name, "\\") || path.IsAbs(name) || path.Clean(name) != name ||
			name == ".." || strings.HasPrefix(name, "../") || len(name) > 4096 {
			return Invalid("unsafe ZIP entry path")
		}

		if file.FileInfo().IsDir() {
			continue
		}

		if extraction.entries[name] != nil {
			return Invalid("duplicate ZIP entry path")
		}

		extraction.entries[name] = file
	}

	return nil
}

func (extraction *Extraction) Retain(ctx context.Context, file *zip.File, metadata *activity.SourceMetadata) error {
	name, extension, wrapped := FileFormat(file.Name)
	if extension == "" {
		extraction.state.Skipped++

		return nil
	}

	reader, err := OpenEntry(file, wrapped)
	if err != nil {
		return extraction.Emit(ctx, activity.ArchiveEntry{Filename: name, Error: "Cannot open activity file"})
	}

	data, readErr := io.ReadAll(io.LimitReader(reader, activity.MaxFileBytes+1))

	readErr = errors.Join(readErr, reader.Close())
	if readErr != nil || len(data) == 0 || len(data) > activity.MaxFileBytes {
		return extraction.Emit(ctx, activity.ArchiveEntry{
			Filename: name, Error: "Activity file is empty, corrupt or too large",
		})
	}

	source, err := extraction.objects.WriteRawActivity(ctx, extraction.source.UserID, name, extension, data)
	if err != nil {
		return err
	}

	if metadata != nil {
		metadata.OriginalSHA256 = source.SHA256

		reference, err := extraction.objects.WriteMetadata(ctx, source.UserID, *metadata)
		if err != nil {
			return err
		}

		source.Metadata = &reference
	}

	descriptor := activity.Source(source)

	return extraction.Emit(ctx, activity.ArchiveEntry{Filename: name, Source: &descriptor})
}

func FileFormat(name string) (string, string, bool) {
	name = path.Base(name)

	wrapped := strings.HasSuffix(strings.ToLower(name), ".gz")
	if wrapped {
		name = name[:len(name)-3]
	}

	if len(name) > 255 {
		return name, "", wrapped
	}

	extension, supported := activity.FileExtension(name)
	if supported {
		return name, extension, wrapped
	}

	return name, "", wrapped
}

// Checkpoint returns the latest completed extraction state.
func (extraction *Extraction) Checkpoint() Checkpoint { return extraction.state }

func (extraction *Extraction) OriginalFilename() string { return extraction.source.OriginalFilename }

func (extraction *Extraction) SourceSHA256() string { return extraction.source.SHA256 }

func (extraction *Extraction) Entry(name string) *zip.File { return extraction.entries[name] }

func (extraction *Extraction) Skip() { extraction.state.Skipped++ }

// CompletePart advances only after all entries in the current compressed part are retained.
func (extraction *Extraction) CompletePart(ctx context.Context, entries int) error {
	extraction.state.CompletedEntries += entries

	return extraction.Advance(ctx, extraction.state.Part+1, 0)
}
