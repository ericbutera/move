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
		return builder.uploadedPart(ctx, archive)
	}

	if builder.Position().Part > len(parts) {
		return shared.Invalid("cursor exceeds Garmin ZIP parts")
	}

	for partIndex := builder.Position().Part; partIndex < len(parts); partIndex++ {
		if builder.Full() {
			return nil
		}

		if err := builder.nestedPart(ctx, len(archive.File), parts[partIndex]); err != nil {
			return err
		}

		if builder.Position().Part == partIndex {
			return nil
		}
	}

	builder.Complete()

	return nil
}

func (builder *builder) uploadedPart(ctx context.Context, archive *zip.Reader) error {
	if !strings.HasPrefix(path.Base(builder.OriginalFilename()), "UploadedFiles_") ||
		builder.Position().Part != 0 || builder.Position().Members != 0 {
		return shared.Invalid("not a Garmin account export or uploaded-files part")
	}

	if err := builder.garminEntries(ctx, archive); err != nil {
		return err
	}

	if builder.Position().Index == len(archive.File) {
		builder.Complete()
	}

	return nil
}

func (builder *builder) nestedPart(ctx context.Context, rootEntries int, file *zip.File) error {
	return shared.Nested(file, func(part *zip.Reader) error {
		// Reopening the current part must not count its entries twice.
		if rootEntries+builder.Position().Members+len(part.File) > shared.MaxEntries {
			return shared.Invalid("too many ZIP entries")
		}

		if err := builder.Index(part); err != nil {
			return err
		}

		if err := builder.garminEntries(ctx, part); err != nil {
			return err
		}

		if builder.Position().Index == len(part.File) {
			builder.CompletePart(len(part.File))
		}

		return nil
	})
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
	if builder.Position().Index > len(archive.File) {
		return shared.Invalid("cursor exceeds Garmin ZIP entries")
	}

	for index := builder.Position().Index; index < len(archive.File) && !builder.Full(); index++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		if err := builder.garminEntry(ctx, archive.File[index]); err != nil {
			return err
		}

		builder.Advance(index + 1)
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

		return builder.Emit(activity.ArchiveEntry{Filename: name, Error: "Unreadable FIT identity"})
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
