// Package archive owns garmin account-export layout and metadata rules.
package archive

import (
	"archive/zip"
	"context"
	"errors"
	"path"
	"slices"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	shared "github.com/ericbutera/move/internal/archive"
	"github.com/ericbutera/move/internal/recording/fit"
)

type builder struct{ *shared.Extraction }

func Extract(ctx context.Context, extraction *shared.Extraction, archive *zip.Reader) error {
	builder := builder{Extraction: extraction}

	parts := uploadedParts(archive)
	if len(parts) == 0 {
		if !strings.HasPrefix(path.Base(builder.OriginalFilename()), "UploadedFiles_") || builder.Checkpoint().Part > 1 {
			return shared.Invalid("not a Garmin account export or uploaded-files part")
		}

		if builder.Checkpoint().Part == 1 {
			return nil
		}

		if err := builder.garminEntries(ctx, archive); err != nil {
			return err
		}

		return builder.Advance(ctx, 1, 0)
	}

	if builder.Checkpoint().Part > len(parts) {
		return shared.Invalid("checkpoint exceeds Garmin ZIP parts")
	}

	for partIndex := builder.Checkpoint().Part; partIndex < len(parts); partIndex++ {
		if err := shared.Nested(parts[partIndex], func(part *zip.Reader) error {
			// CompletedEntries counts completed nested parts only. Reopening the interrupted
			// part must not count its directory entries a second time.
			if len(archive.File)+builder.Checkpoint().CompletedEntries+len(part.File) > shared.MaxEntries {
				return shared.Invalid("too many ZIP entries")
			}

			if err := builder.Index(part); err != nil {
				return err
			}

			if err := builder.garminEntries(ctx, part); err != nil {
				return err
			}

			return builder.CompletePart(ctx, len(part.File))
		}); err != nil {
			return err
		}
	}

	return nil
}

func uploadedParts(archive *zip.Reader) []*zip.File {
	parts := []*zip.File{}

	for _, file := range archive.File {
		name := strings.TrimPrefix(file.Name, "/")
		if strings.Contains("/"+name, "/DI_CONNECT/DI-Connect-Uploaded-Files/") &&
			strings.HasPrefix(path.Base(name), "UploadedFiles_") && strings.HasSuffix(strings.ToLower(name), ".zip") {
			parts = append(parts, file)
		}
	}

	slices.SortFunc(parts, func(a, b *zip.File) int { return strings.Compare(a.Name, b.Name) })

	return parts
}

func (builder *builder) garminEntries(ctx context.Context, archive *zip.Reader) error {
	if builder.Checkpoint().Offset > len(archive.File) {
		return shared.Invalid("checkpoint exceeds Garmin ZIP entries")
	}

	for index := builder.Checkpoint().Offset; index < len(archive.File); index++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		if err := builder.garminEntry(ctx, archive.File[index]); err != nil {
			return err
		}

		if err := builder.Advance(ctx, builder.Checkpoint().Part, index+1); err != nil {
			return err
		}
	}

	return nil
}

func (builder *builder) garminEntry(ctx context.Context, file *zip.File) error {
	if file.FileInfo().IsDir() {
		return nil
	}

	name, extension, wrapped := shared.FileFormat(file.Name)
	if extension == "" || extension == activity.ExtensionJSON {
		builder.Skip()

		return nil
	}

	recorded, err := activityFile(ctx, file, extension, wrapped)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		return builder.Emit(ctx, activity.ArchiveEntry{Filename: name, Error: "Unreadable FIT identity"})
	}

	if !recorded {
		builder.Skip()

		return nil
	}
	// Summary IDs are not filename IDs. Native originals remain usable without
	// guessing a relation; the full ZIP retains unmatched summary metadata.
	return builder.Retain(ctx, file, nil)
}

func activityFile(ctx context.Context, file *zip.File, extension string, wrapped bool) (bool, error) {
	if extension != activity.ExtensionFIT {
		return true, nil
	}

	reader, err := shared.OpenEntry(file, wrapped)
	if err != nil {
		return false, err
	}

	recorded, readErr := fit.IsActivity(ctx, reader)

	return recorded, errors.Join(readErr, reader.Close())
}
