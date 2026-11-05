// Package activitycsv owns Strava account-export columns, units and exact row retention.
package activitycsv

import (
	"bytes"
	"encoding/csv"
	"io"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
)

const MaxBytes = 16 * 1024 * 1024

// Reader preserves original header/record bytes, including quoting and line endings.
type Reader struct {
	records *csv.Reader
	data    []byte
	header  []byte
	columns columns
}

type Row struct {
	Filename string
	Metadata activity.SourceMetadata
	fields   []string
	columns  columns
	header   []byte
	raw      []byte
}

func New(input io.Reader) (*Reader, error) {
	data, err := io.ReadAll(io.LimitReader(input, MaxBytes+1))
	if err != nil {
		return nil, err
	}

	if len(data) > MaxBytes {
		return nil, recording.Invalid("oversized Strava activities.csv")
	}

	records := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\ufeff"))))

	header, err := records.Read()
	if err != nil {
		return nil, recording.Invalid("cannot read Strava CSV header")
	}

	columns, err := parseColumns(header)
	if err != nil {
		return nil, err
	}
	// Keep the BOM in retained bytes without including it in the first column name.
	prefix := len(data) - len(bytes.TrimPrefix(data, []byte("\ufeff")))

	return &Reader{
		records: records, data: data[prefix:],
		header: data[:int(records.InputOffset())+prefix], columns: columns,
	}, nil
}

func (reader *Reader) Next() (Row, error) {
	start := reader.records.InputOffset()

	fields, err := reader.records.Read()
	if err != nil {
		return Row{}, err
	}

	row := Row{
		fields: fields, columns: reader.columns,
		header: reader.header, raw: reader.data[start:reader.records.InputOffset()],
	}
	row.Filename = row.text("Filename")
	row.Metadata = activity.SourceMetadata{
		Provider: activity.ProviderStrava, ActivityID: row.text("Activity ID"),
		Title: row.text("Activity Name"), SportType: row.text("Activity Type"),
		MovingSeconds: row.number("Moving Time"), DistanceMeters: row.number("Distance"),
		ElapsedSeconds: row.number("Elapsed Time"), AscentMeters: row.number("Elevation Gain"),
	}

	return row, nil
}

// Source contains the exact header and one exact CSV record, never a synthetic sensor file.
func (row Row) Source() []byte {
	data := make([]byte, 0, len(row.header)+len(row.raw))
	data = append(data, row.header...)

	return append(data, row.raw...)
}

func (row Row) text(name string) string {
	index, found := row.columns.fields[name]
	if !found {
		return ""
	}

	return strings.TrimSpace(row.fields[index])
}
