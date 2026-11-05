// Package archive reads bounded batches of activity originals from retained account exports.
package archive

import (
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

// Extract reads provider-specific entries using shared retention and cursor operations.
type Extract func(context.Context, *Extraction, *Tree) error

type Extractor struct {
	objects   *bucket.Bucket
	directory string
}

func New(objects *bucket.Bucket, directory string) *Extractor {
	return &Extractor{objects: objects, directory: directory}
}

// Batch reads at most BatchSize logical records from a published read-only workspace.
// The original ZIP is opened only by Prepare, never by batch readers.
func (extractor *Extractor) Batch(ctx context.Context, source activity.Import,
	workspace activity.ArchiveWorkspace, position activity.ArchivePosition, extract Extract,
) (result activity.ArchiveBatch, err error) {
	if err := ValidatePosition(position); err != nil {
		return result, err
	}

	extraction := Extraction{
		source: source, objects: extractor.objects,
		batch: activity.ArchiveBatch{Next: position},
	}

	directory, err := extractor.workspacePath(source, workspace)
	if err != nil {
		return result, err
	}

	tree, err := OpenTree(ctx, directory+"/ready")
	if err != nil {
		return result, err
	}

	extraction.Index(tree)

	if err := extract(ctx, &extraction, tree); err != nil && !errors.Is(err, errBatchFull) {
		return result, err
	}

	return extraction.batch, nil
}

type Extraction struct {
	source  activity.Import
	objects *bucket.Bucket
	entries map[string]*File
	batch   activity.ArchiveBatch
	visited int
}

func Invalid(message string) error { return fmt.Errorf("%w: %s", ErrInvalidArchive, message) }

func (extraction *Extraction) Index(tree *Tree) { extraction.entries = tree.entries }

func (extraction *Extraction) Retain(ctx context.Context, file *File, metadata *activity.SourceMetadata) error {
	name, extension, wrapped := FileFormat(file.Name)
	if extension == "" {
		extraction.Skip()

		return nil
	}

	reader, err := OpenEntry(file, wrapped)
	if err != nil {
		return extraction.Emit(activity.ArchiveEntry{Filename: name, Error: "Cannot open activity file"})
	}

	data, readErr := io.ReadAll(io.LimitReader(reader, activity.MaxFileBytes+1))

	readErr = errors.Join(readErr, reader.Close())
	if readErr != nil || len(data) == 0 || len(data) > activity.MaxFileBytes {
		return extraction.Emit(activity.ArchiveEntry{
			Filename: name, Error: "Activity file is empty, corrupt or too large",
		})
	}

	return extraction.RetainBytes(ctx, name, data, metadata)
}

// RetainBytes stores bounded source bytes and their verified archive relation.
func (extraction *Extraction) RetainBytes(ctx context.Context, name string, data []byte,
	metadata *activity.SourceMetadata,
) error {
	source, err := extraction.objects.WriteRawActivity(ctx, extraction.source.UserID, name, path.Ext(name), data)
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

	return extraction.Emit(activity.ArchiveEntry{Filename: name, Source: &descriptor})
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

func (extraction *Extraction) Position() activity.ArchivePosition { return extraction.batch.Next }

func (extraction *Extraction) OriginalFilename() string { return extraction.source.OriginalFilename }

func (extraction *Extraction) SourceSHA256() string { return extraction.source.SHA256 }

func (extraction *Extraction) Entry(name string) *File { return extraction.entries[name] }

func (extraction *Extraction) Skip() { extraction.batch.Skipped++ }
