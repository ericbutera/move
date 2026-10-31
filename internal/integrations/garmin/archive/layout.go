package archive

import (
	"archive/zip"
	"strings"
)

func Matches(reader *zip.Reader) bool {
	for _, member := range reader.File {
		if uploadedFile(member.Name) {
			return true
		}
	}

	return false
}

func uploadedFile(name string) bool {
	prefixes := []string{
		"DI_CONNECT/DI-Connect-Uploaded-Files/",
		"DI_CONNECT/DI-Connect-Fitness-Uploaded-Files/",
	}
	for _, prefix := range prefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}

		if _, tail, found := strings.Cut(name, "/"); found && strings.HasPrefix(tail, prefix) {
			return true
		}
	}

	return false
}
