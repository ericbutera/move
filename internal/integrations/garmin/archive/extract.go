// Package archive owns garmin account-export layout and metadata rules.
package archive

import (
	"context"
	"errors"
	"path"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	shared "github.com/ericbutera/move/internal/archive"
	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
)

type builder struct {
	*shared.Extraction

	summaries summaryIndex
	partPath  string
}

func Extract(ctx context.Context, extraction *shared.Extraction, archive *shared.Tree) error {
	summaries, err := readSummaries(ctx, archive)
	if err != nil {
		return err
	}

	builder := builder{Extraction: extraction, summaries: summaries}

	parts := uploadedParts(archive)

	if len(parts) == 0 {
		return builder.uploadedPart(ctx, archive)
	}

	if builder.Position().Part > len(parts) {
		return shared.Invalid("cursor exceeds Garmin ZIP parts")
	}

	for partIndex := builder.Position().Part; partIndex < len(parts); partIndex++ {
		if builder.Full() {
			return nil
		}

		if err := builder.nestedPart(ctx, archive, parts[partIndex]); err != nil {
			return err
		}

		if builder.Position().Part == partIndex {
			return nil
		}
	}

	builder.Complete()

	return nil
}

func (builder *builder) uploadedPart(ctx context.Context, archive *shared.Tree) error {
	if !strings.HasPrefix(path.Base(builder.OriginalFilename()), "UploadedFiles_") ||
		builder.Position().Part != 0 || builder.Position().Members != 0 {
		return shared.Invalid("not a Garmin account export or uploaded-files part")
	}

	if err := builder.garminEntries(ctx, archive); err != nil {
		return err
	}

	if builder.Position().Index == len(archive.Files) {
		builder.Complete()
	}

	return nil
}

func (builder *builder) nestedPart(ctx context.Context, tree *shared.Tree, name string) error {
	part, err := tree.Sub(ctx, name)
	if err != nil {
		return err
	}

	builder.Index(part)
	builder.partPath = name

	if err := builder.garminEntries(ctx, part); err != nil {
		return err
	}

	if builder.Position().Index == len(part.Files) {
		builder.CompletePart(len(part.Files))
	}

	return nil
}

// UploadedPart identifies Garmin's nested uploaded-original ZIPs in both preparation and reading.
func UploadedPart(name string) bool {
	return strings.Contains("/"+name, "/DI_CONNECT/DI-Connect-Uploaded-Files/") &&
		strings.HasPrefix(path.Base(name), "UploadedFiles_") && strings.HasSuffix(strings.ToLower(name), ".zip")
}

func uploadedParts(tree *shared.Tree) []string {
	parts := []string{}

	for _, name := range tree.Directories {
		if UploadedPart(name) {
			parts = append(parts, name)
		}
	}

	return parts
}

func (builder *builder) garminEntries(ctx context.Context, archive *shared.Tree) error {
	if builder.Position().Index > len(archive.Files) {
		return shared.Invalid("cursor exceeds Garmin ZIP entries")
	}

	for index := builder.Position().Index; index < len(archive.Files) && !builder.Full(); index++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		if err := builder.garminEntry(ctx, archive.Files[index]); err != nil {
			return err
		}

		builder.Advance(index + 1)
	}

	return nil
}

func (builder *builder) garminEntry(ctx context.Context, file *shared.File) error {
	name, extension, wrapped := shared.FileFormat(file.Name)

	if extension == "" || extension == activity.ExtensionJSON {
		builder.Skip()

		return nil
	}

	if extension != activity.ExtensionFIT {
		return builder.Retain(ctx, file, nil)
	}

	identity, err := activityFile(ctx, file, wrapped)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		return builder.Emit(activity.ArchiveEntry{Filename: name, Error: "Unreadable FIT identity"})
	}

	if identity != nil && identity.Type != typedef.FileActivity {
		builder.Skip()

		return nil
	}

	metadata := builder.summaries.find(identity)

	if metadata == nil {
		return builder.Retain(ctx, file, nil)
	}

	linked := *metadata
	linked.ArchiveSHA256 = builder.SourceSHA256()
	linked.EntryPath = path.Join(builder.partPath, file.Name)

	return builder.Retain(ctx, file, &linked)
}

func activityFile(ctx context.Context, file *shared.File, wrapped bool) (*mesgdef.FileId, error) {
	reader, err := shared.OpenEntry(file, wrapped)
	if err != nil {
		return nil, err
	}

	identity, readErr := fit.Identity(ctx, reader)

	return identity, errors.Join(readErr, reader.Close())
}
