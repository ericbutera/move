package archive

import (
	"context"
	"path"
	"strings"

	bulkarchive "github.com/ericbutera/move/internal/bulk/archive"
)

func Scan(ctx context.Context, writer *bulkarchive.BatchWriter) error {
	for outer := writer.Checkpoint().Outer; outer < len(writer.Reader.File); outer++ {
		file := writer.Reader.File[outer]
		if !uploadedFile(file.Name) || file.FileInfo().IsDir() {
			continue
		}

		if strings.EqualFold(path.Ext(file.Name), ".zip") {
			if err := scanZip(ctx, writer, outer); err != nil {
				return err
			}

			continue
		}

		if !bulkarchive.ActivityFile(file.Name) {
			continue
		}

		entry := bulkarchive.Entry{Outer: outer, Inner: -1, Name: file.Name}
		next := bulkarchive.Checkpoint{Outer: outer + 1}

		if err := writer.AddActivity(ctx, entry, file.UncompressedSize64, next); err != nil {
			return err
		}
	}

	return nil
}

func scanZip(ctx context.Context, writer *bulkarchive.BatchWriter, outer int) error {
	pulse := func() error { return writer.Heartbeat(ctx) }

	nested, err := bulkarchive.RetainNested(writer.Path, outer, writer.Reader.File[outer], pulse)
	if err != nil {
		return err
	}
	defer nested.Close()

	if bulkarchive.ValidateMembers(&nested.Reader) != nil {
		return bulkarchive.ErrArchive
	}

	start := 0
	if outer == writer.Checkpoint().Outer {
		start = writer.Checkpoint().Inner
	}

	for inner := start; inner < len(nested.File); inner++ {
		member := nested.File[inner]
		if !bulkarchive.SafeMember(member) {
			return bulkarchive.ErrArchive
		}

		if member.FileInfo().IsDir() {
			continue
		}

		if !bulkarchive.ActivityFile(member.Name) {
			continue
		}

		entry := bulkarchive.Entry{Outer: outer, Inner: inner, Name: member.Name}
		next := bulkarchive.Checkpoint{Outer: outer, Inner: inner + 1}

		if err = writer.AddActivity(ctx, entry, member.UncompressedSize64, next); err != nil {
			return err
		}
	}

	return nil
}
