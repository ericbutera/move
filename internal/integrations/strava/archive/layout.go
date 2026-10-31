package archive

import (
	"archive/zip"
	"path"
	"strings"

	bulkarchive "github.com/ericbutera/move/internal/bulk/archive"
)

func FindIndex(reader *zip.Reader) (int, error) {
	index := -1

	for offset, member := range reader.File {
		if path.Base(member.Name) != "activities.csv" || strings.Count(member.Name, "/") > 1 {
			continue
		}

		if index >= 0 {
			return -1, bulkarchive.ErrArchive
		}

		index = offset
	}

	if index < 0 {
		return -1, nil
	}

	return index, nil
}
