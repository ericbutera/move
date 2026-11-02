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
	parts := []*zip.File{}

	for _, file := range archive.File {
		name := strings.TrimPrefix(file.Name, "/")
		if strings.Contains("/"+name, "/DI_CONNECT/DI-Connect-Uploaded-Files/") &&
			strings.HasPrefix(path.Base(name), "UploadedFiles_") && strings.HasSuffix(strings.ToLower(name), ".zip") {
			parts = append(parts, file)
		}
	}

	if len(parts) == 0 {
		if !strings.HasPrefix(path.Base(builder.source.OriginalFilename), "UploadedFiles_") {
			return invalid("not a Garmin account export or uploaded-files part")
		}

		return builder.garminEntries(ctx, archive)
	}

	slices.SortFunc(parts, func(a, b *zip.File) int { return strings.Compare(a.Name, b.Name) })

	for _, file := range parts {
		if err := nested(file, func(part *zip.Reader) error {
			if err := builder.index(part); err != nil {
				return err
			}

			return builder.garminEntries(ctx, part)
		}); err != nil {
			return err
		}
	}

	return nil
}

func (builder *builder) garminEntries(ctx context.Context, archive *zip.Reader) error {
	for _, file := range archive.File {
		if file.FileInfo().IsDir() {
			continue
		}

		name, extension, wrapped := fileFormat(file.Name)
		if extension == "" || extension == ".json" {
			builder.skipped++

			continue
		}

		recorded, err := activityFile(ctx, file, extension, wrapped)
		if err != nil {
			if err := builder.emit(activity.ArchiveEntry{Filename: name, Error: "Unreadable FIT identity"}); err != nil {
				return err
			}

			continue
		}

		if !recorded {
			builder.skipped++

			continue
		}
		// Summary IDs are not filename IDs. Native originals remain usable without
		// guessing a relation; the full ZIP retains unmatched summary metadata.
		if err := builder.retain(ctx, file, nil); err != nil {
			return err
		}
	}

	return nil
}

func activityFile(ctx context.Context, file *zip.File, extension string, wrapped bool) (bool, error) {
	if extension != ".fit" {
		return true, nil
	}

	reader, err := openMember(file, wrapped)
	if err != nil {
		return false, err
	}

	recorded, readErr := fit.IsActivity(ctx, reader)

	return recorded, errors.Join(readErr, reader.Close())
}
