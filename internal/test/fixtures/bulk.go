package fixtures

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/csv"
	"strconv"
)

type ArchiveFile struct {
	Name string
	Data []byte
}

func Archive(files []ArchiveFile) ([]byte, error) {
	var data bytes.Buffer

	writer := zip.NewWriter(&data)
	for _, file := range files {
		target, err := writer.Create(file.Name)
		if err != nil {
			return nil, err
		}

		if _, err = target.Write(file.Data); err != nil {
			return nil, err
		}
	}

	if err := writer.Close(); err != nil {
		return nil, err
	}

	return data.Bytes(), nil
}

func StravaExport(files []ArchiveFile) ([]byte, error) {
	var data bytes.Buffer

	writer := csv.NewWriter(&data)
	if err := writer.Write([]string{"Activity ID", "Filename"}); err != nil {
		return nil, err
	}

	for index, file := range files {
		if err := writer.Write([]string{strconv.Itoa(index + 1), file.Name}); err != nil {
			return nil, err
		}
	}

	writer.Flush()

	if err := writer.Error(); err != nil {
		return nil, err
	}

	return Archive(append(files, ArchiveFile{Name: "activities.csv", Data: data.Bytes()}))
}

const StravaPhoneActivity = `{
 "metadata":{"activity_name":"Synthetic ride","activity_type":"Ride",
 "start_date":"2026-10-01T10:00:00Z","elapsed_time":600},
 "data":[]
}`

func GzipActivity(data []byte) ([]byte, error) {
	var output bytes.Buffer

	writer := gzip.NewWriter(&output)
	if _, err := writer.Write(data); err != nil {
		return nil, err
	}

	if err := writer.Close(); err != nil {
		return nil, err
	}

	return output.Bytes(), nil
}

// StravaActivities creates synthetic indexed records whose activities are missing.
func StravaActivities(total int) ([]byte, error) {
	var data bytes.Buffer

	writer := csv.NewWriter(&data)
	if err := writer.Write([]string{"Activity ID", "Filename"}); err != nil {
		return nil, err
	}

	for id := 1; id <= total; id++ {
		if err := writer.Write([]string{strconv.Itoa(id), ""}); err != nil {
			return nil, err
		}
	}

	writer.Flush()

	if err := writer.Error(); err != nil {
		return nil, err
	}

	return Archive([]ArchiveFile{{Name: "activities.csv", Data: data.Bytes()}})
}

func GarminExport(total int) ([]byte, error) {
	files := make([]ArchiveFile, 0, total)
	for index := range total {
		files = append(files, ArchiveFile{Name: "ride-" + strconv.Itoa(index) + ".gpx", Data: []byte(GPXRecording)})
	}

	nested, err := Archive(files)
	if err != nil {
		return nil, err
	}

	return Archive([]ArchiveFile{{Name: "DI_CONNECT/DI-Connect-Uploaded-Files/files.zip", Data: nested}})
}
