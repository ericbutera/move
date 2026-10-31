package archive

import (
	"archive/zip"
	"context"
	"encoding/csv"
	"errors"
	"io"
	"io/fs"
	"strings"

	bulkarchive "github.com/ericbutera/move/internal/bulk/archive"
)

func Scan(ctx context.Context, writer *bulkarchive.BatchWriter) error {
	index, indexErr := FindIndex(writer.Reader)
	if indexErr != nil || index < 0 {
		return bulkarchive.ErrArchive
	}

	file := writer.Reader.File[index]
	if file.UncompressedSize64 > 32<<20 {
		return bulkarchive.ErrArchive
	}

	source, err := file.Open()
	if err != nil {
		return errors.Join(bulkarchive.ErrArchive, err)
	}
	defer source.Close()

	heartbeat := func() error { return writer.Heartbeat(ctx) }
	input := bulkarchive.ProgressReader(io.LimitReader(source, (32<<20)+1), heartbeat)
	records := csv.NewReader(input)

	header, err := records.Read()
	if err != nil {
		return errors.Join(bulkarchive.ErrArchive, err)
	}

	filename, identity, err := columns(header)
	if err != nil {
		return err
	}

	members, err := uniqueMembers(writer.Reader)
	if err != nil {
		return err
	}

	indexReader := activityIndex{
		filename: filename, identity: identity, root: strings.TrimSuffix(file.Name, "activities.csv"), members: members,
	}

	return indexReader.scan(ctx, writer, records)
}

type activityIndex struct {
	filename, identity int
	root               string
	members            map[string]int
}

func (index activityIndex) scan(ctx context.Context, writer *bulkarchive.BatchWriter, records *csv.Reader) error {
	rowNumber := 0
	seenIDs := make(map[string]bool)
	seenFiles := make(map[string]bool)

	for {
		row, readErr := records.Read()
		if errors.Is(readErr, io.EOF) {
			break
		}

		if readErr != nil {
			if cancelErr := ctx.Err(); cancelErr != nil {
				return cancelErr
			}

			return errors.Join(bulkarchive.ErrArchive, readErr)
		}

		if !index.validRow(row, seenIDs, seenFiles) {
			return bulkarchive.ErrArchive
		}

		seenIDs[row[index.identity]] = true
		if row[index.filename] != "" {
			seenFiles[row[index.filename]] = true
		}

		rowNumber++
		if rowNumber > bulkarchive.MaxArchiveEntries {
			return bulkarchive.ErrArchive
		}

		if rowNumber <= writer.Checkpoint().Total {
			continue
		}

		entry := activity(row[index.filename], index.root, index.members)

		entry.Identity = row[index.identity]
		if entry.Name == "" {
			entry.Name = "Activity " + entry.Identity + " (no activity)"
		}

		var size uint64
		if entry.Outer >= 0 {
			size = writer.Reader.File[entry.Outer].UncompressedSize64
		}

		if err := writer.AddActivity(ctx, entry, size, bulkarchive.Checkpoint{}); err != nil {
			return err
		}
	}

	return nil
}

func (index activityIndex) validRow(row []string, seenIDs, seenFiles map[string]bool) bool {
	identity, filename := row[index.identity], row[index.filename]

	return identity != "" && len(identity) <= 128 && len(filename) <= 2048 &&
		!seenIDs[identity] && (filename == "" || !seenFiles[filename])
}

func columns(header []string) (int, int, error) {
	filename, identity := -1, -1

	for column, name := range header {
		switch name {
		case "Filename":
			if filename >= 0 {
				return -1, -1, bulkarchive.ErrArchive
			}

			filename = column
		case "Activity ID":
			if identity >= 0 {
				return -1, -1, bulkarchive.ErrArchive
			}

			identity = column
		}
	}

	if filename < 0 || identity < 0 {
		return -1, -1, bulkarchive.ErrArchive
	}

	return filename, identity, nil
}

func uniqueMembers(reader *zip.Reader) (map[string]int, error) {
	// ZIP readers already retain their central directory; this lookup is bounded by MaxArchiveEntries.
	members := make(map[string]int, len(reader.File))
	for offset, file := range reader.File {
		if _, exists := members[file.Name]; exists {
			return nil, bulkarchive.ErrArchive
		}

		members[file.Name] = offset
	}

	return members, nil
}

func activity(name, root string, members map[string]int) bulkarchive.Entry {
	entry := bulkarchive.Entry{Outer: -2, Inner: -1, Name: name, Error: "Activity file is missing from the export."}
	if !strings.HasPrefix(name, "activities/") || !fs.ValidPath(name) {
		return entry
	}

	if offset, exists := members[root+name]; exists {
		entry.Outer, entry.Error = offset, ""
	}

	return entry
}
