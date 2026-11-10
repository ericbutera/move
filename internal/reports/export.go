package reports

import (
	"bytes"
	"encoding/csv"
	"strconv"
	"strings"
	"time"
)

func CSV(entries []Entry, result Result, group Grouping) ([]byte, error) {
	var buffer bytes.Buffer

	writer := csv.NewWriter(&buffer)

	rows := [][]string{
		{"Report", group.Report, "Time basis", group.TimeBasis, "Timezone", group.Location.String()},
		{"Undated activities excluded", strconv.Itoa(result.Undated)},
	}
	if group.Report == "summary" {
		rows = append(rows, summaryCSV(result.Years)...)
	} else {
		rows = append(rows, activityCSV(entries, group)...)
	}

	for _, row := range rows {
		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}

	writer.Flush()

	return buffer.Bytes(), writer.Error()
}

func number(value *float64) string {
	if value == nil {
		return ""
	}

	return strconv.FormatFloat(*value, 'f', -1, 64)
}

func summaryCSV(years []Year) [][]string {
	rows := make([][]string, 0, len(years)+1)

	rows = append(rows, []string{"Year", "Activities", "Distance (m)", "Activities with distance", "Average distance (m)", "Ascent (m)", "Activities with ascent", "Time (s)", "Activities with time"})
	for _, year := range years {
		rows = append(rows, []string{
			strconv.Itoa(year.Year), strconv.Itoa(year.Activities), number(year.Distance.Value), strconv.Itoa(year.Distance.Known),
			number(year.AverageDistance.Value), number(year.Ascent.Value), strconv.Itoa(year.Ascent.Known), number(year.Time.Value), strconv.Itoa(year.Time.Known),
		})
	}

	return rows
}

func activityCSV(entries []Entry, group Grouping) [][]string {
	rows := [][]string{{"Activity ID", "Activity", "Activity type", "Local date", "Distance (m)", "Ascent (m)", "Time (s)", "Average heart rate (bpm)", "Max heart rate (bpm)"}}

	for _, entry := range entries {
		if entry.StartedAt == nil {
			continue
		}

		rows = append(rows, []string{
			entry.ID.String(), safeCell(entry.Title), string(entry.Sport), entry.StartedAt.In(group.Location).Format(time.RFC3339),
			number(entry.Distance), number(entry.Ascent), number(entry.Duration(group.TimeBasis)), number(entry.AverageHR), number(entry.MaxHR),
		})
	}

	return rows
}

func safeCell(value string) string {
	trimmed := strings.TrimLeft(value, " \t\r\n")
	if len(trimmed) > 0 && strings.ContainsAny(trimmed[:1], "=+-@") {
		return "'" + value
	}

	return value
}
