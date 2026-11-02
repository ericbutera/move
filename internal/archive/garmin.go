package archive

import (
	"archive/zip"
	"context"
	"errors"
	"path"
	"slices"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording/fit"
)

func (builder *builder) garmin(ctx context.Context, archive *zip.Reader) error {
	parts := uploadedParts(archive)
	if len(parts) == 0 {
		if !strings.HasPrefix(path.Base(builder.source.OriginalFilename), "UploadedFiles_") || builder.state.Part > 1 {
			return invalid("not a Garmin account export or uploaded-files part")
		}

		if builder.state.Part == 1 {
			return nil
		}

		if err := builder.garminEntries(ctx, archive); err != nil {
			return err
		}

		builder.advance(1, 0)

		return nil
	}

	if builder.state.Part > len(parts) {
		return invalid("checkpoint exceeds Garmin ZIP parts")
	}

	for partIndex := builder.state.Part; partIndex < len(parts); partIndex++ {
		if err := nested(parts[partIndex], func(part *zip.Reader) error {
			// CompletedEntries counts completed nested parts only. Reopening the interrupted
			// part must not count its directory entries a second time.
			if len(archive.File)+builder.state.CompletedEntries+len(part.File) > maxEntries {
				return invalid("too many ZIP entries")
			}

			if err := builder.index(part); err != nil {
				return err
			}

			if err := builder.garminEntries(ctx, part); err != nil {
				return err
			}

			builder.state.CompletedEntries += len(part.File)
			builder.advance(partIndex+1, 0)

			return nil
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
	if builder.state.Offset > len(archive.File) {
		return invalid("checkpoint exceeds Garmin ZIP entries")
	}

	for index := builder.state.Offset; index < len(archive.File); index++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		if err := builder.garminEntry(ctx, archive.File[index]); err != nil {
			return err
		}

		builder.advance(builder.state.Part, index+1)
	}

	return nil
}

func (builder *builder) garminEntry(ctx context.Context, file *zip.File) error {
	if file.FileInfo().IsDir() {
		return nil
	}

	name, extension, wrapped := fileFormat(file.Name)
	if extension == "" || extension == activity.ExtensionJSON {
		builder.state.Skipped++

		return nil
	}

	recorded, err := activityFile(ctx, file, extension, wrapped)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		return builder.emit(ctx, activity.ArchiveEntry{Filename: name, Error: "Unreadable FIT identity"})
	}

	if !recorded {
		builder.state.Skipped++

		return nil
	}
	// Summary IDs are not filename IDs. Native originals remain usable without
	// guessing a relation; the full ZIP retains unmatched summary metadata.
	return builder.retain(ctx, file, nil)
}

func activityFile(ctx context.Context, file *zip.File, extension string, wrapped bool) (bool, error) {
	if extension != activity.ExtensionFIT {
		return true, nil
	}

	reader, err := openEntry(file, wrapped)
	if err != nil {
		return false, err
	}

	recorded, readErr := fit.IsActivity(ctx, reader)

	return recorded, errors.Join(readErr, reader.Close())
}
