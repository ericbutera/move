package archive

import (
	"archive/zip"
	"io/fs"
	"strings"
)

func ValidateMembers(reader *zip.Reader) error {
	if len(reader.File) > MaxArchiveEntries {
		return ErrArchive
	}

	seen := make(map[string]bool, len(reader.File))

	var expanded uint64
	for _, member := range reader.File {
		if !SafeMember(member) || seen[member.Name] || member.UncompressedSize64 > MaxExpandedSize-expanded {
			return ErrArchive
		}

		seen[member.Name] = true
		expanded += member.UncompressedSize64
	}

	return nil
}

func SafeMember(file *zip.File) bool {
	name := strings.TrimSuffix(file.Name, "/")

	return name != "" && len(name) <= 2048 && !strings.ContainsAny(name, "\\\x00") &&
		fs.ValidPath(name) && file.Mode()&fs.ModeSymlink == 0
}
