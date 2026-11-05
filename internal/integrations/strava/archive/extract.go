// Package archive owns Strava account-export layout and metadata rules.
package archive

import (
	"context"
	"errors"
	"io"
	"path"
	"strconv"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	shared "github.com/ericbutera/move/internal/archive"
	"github.com/ericbutera/move/internal/integrations/strava/activitycsv"
)

type builder struct{ *shared.Extraction }

func Extract(ctx context.Context, extraction *shared.Extraction, archive *shared.Tree) (resultErr error) {
	builder := builder{Extraction: extraction}
	if builder.Position().Members != 0 || builder.Position().Part != 0 {
		return shared.Invalid("invalid Strava cursor")
	}

	catalog, err := activityCSV(archive)
	if err != nil {
		return err
	}

	reader, err := catalog.Open()
	if err != nil {
		return shared.Invalid("cannot read Strava activities.csv")
	}

	defer func() { resultErr = errors.Join(resultErr, reader.Close()) }()

	records, err := activitycsv.New(reader)
	if err != nil {
		return shared.Invalid(err.Error())
	}

	return builder.stravaRows(ctx, records, catalog.Name)
}

func activityCSV(archive *shared.Tree) (*shared.File, error) {
	var catalog *shared.File

	for _, file := range archive.Files {
		if path.Base(file.Name) == "activities.csv" {
			if catalog != nil {
				return nil, shared.Invalid("multiple activity CSV files")
			}

			catalog = file
		}
	}

	if catalog == nil || catalog.Size > activitycsv.MaxBytes {
		return nil, shared.Invalid("missing or oversized Strava activities.csv")
	}

	return catalog, nil
}

func (builder *builder) stravaRows(ctx context.Context, records *activitycsv.Reader, catalog string) error {
	rowIndex := 0

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		row, err := records.Next()
		if errors.Is(err, io.EOF) {
			if rowIndex < builder.Position().Index {
				return shared.Invalid("cursor exceeds Strava CSV")
			}

			builder.Complete()

			return nil
		}

		if err != nil {
			return shared.Invalid("malformed Strava activity CSV")
		}

		rowIndex++
		if rowIndex <= builder.Position().Index {
			continue
		}

		if builder.Full() {
			return nil
		}

		if err := builder.stravaRow(ctx, catalog, row); err != nil {
			return err
		}

		builder.Advance(rowIndex)
	}
}

func (builder *builder) stravaRow(ctx context.Context, catalog string, row activitycsv.Row) error {
	metadata := row.Metadata
	if metadata.ActivityID == "" {
		return shared.Invalid("missing Strava activity ID")
	}

	metadata.ArchiveSHA256 = builder.SourceSHA256()
	if row.Filename == "" {
		// Exact header plus record is a self-contained source. The full ZIP stays retained too.
		metadata.EntryPath = catalog
		name := "activity-" + strconv.Itoa(builder.Position().Index+1) + activity.ExtensionCSV

		return builder.RetainBytes(ctx, name, row.Source(), &metadata)
	}

	if path.Clean(row.Filename) != row.Filename || !strings.HasPrefix(row.Filename, "activities/") {
		return shared.Invalid("activity CSV contains an unsafe original path")
	}

	file := builder.Entry(path.Join(path.Dir(catalog), row.Filename))
	if file == nil {
		return builder.Emit(activity.ArchiveEntry{
			Filename: row.Filename, Error: "The original named by activities.csv is missing",
		})
	}

	name, extension, _ := shared.FileFormat(row.Filename)
	if extension == "" {
		return builder.Emit(activity.ArchiveEntry{Filename: name, Error: "Unsupported original file format"})
	}

	metadata.EntryPath = file.Name

	return builder.Retain(ctx, file, &metadata)
}
