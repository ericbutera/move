package archive

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/ericbutera/move/internal/activity"
	shared "github.com/ericbutera/move/internal/archive"
	"github.com/muktihari/fit/profile/basetype"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
)

const (
	maxSummaryBytes       = 32 * 1024 * 1024
	centimetersPerMeter   = 100
	millisecondsPerSecond = 1000
)

type summaryIdentity struct {
	serial  uint32
	created int64
}

type summaryIndex map[summaryIdentity]*activity.SourceMetadata

//nolint:tagliatelle // Garmin defines this external account-export JSON envelope.
type summaryGroup struct {
	Activities []summary `json:"summarizedActivitiesExport"`
}

//nolint:tagliatelle // Garmin defines these external account-export JSON keys.
type summary struct {
	ActivityID      uint64   `json:"activityId"`
	DeviceID        uint64   `json:"deviceId"`
	BeginTimestamp  int64    `json:"beginTimestamp"`
	Name            string   `json:"name"`
	ActivityType    string   `json:"activityType"`
	LocationName    string   `json:"locationName"`
	Distance        *float64 `json:"distance"`
	ElapsedDuration *float64 `json:"elapsedDuration"`
	MovingDuration  *float64 `json:"movingDuration"`
	ElevationGain   *float64 `json:"elevationGain"`
}

func readSummaries(ctx context.Context, tree *shared.Tree) (summaryIndex, error) {
	index := summaryIndex{}
	count := 0

	for _, file := range tree.Files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if !strings.Contains("/"+file.Name, "/DI_CONNECT/DI-Connect-Fitness/") ||
			!strings.HasSuffix(file.Name, "_summarizedActivities.json") {
			continue
		}

		rows, err := readSummaryFile(file)
		if err != nil {
			return nil, err
		}

		count += len(rows)

		if count > shared.MaxActivities {
			return nil, shared.Invalid("too many Garmin activity summaries")
		}

		for _, row := range rows {
			index.add(row)
		}
	}

	return index, nil
}

func readSummaryFile(file *shared.File) (rows []summary, resultErr error) {
	if file.Size > maxSummaryBytes {
		return nil, shared.Invalid("oversized Garmin activity summaries")
	}

	reader, err := file.Open()
	if err != nil {
		return nil, err
	}

	defer func() { resultErr = errors.Join(resultErr, reader.Close()) }()

	var groups []summaryGroup

	decoder := json.NewDecoder(io.LimitReader(reader, maxSummaryBytes+1))

	if err := decoder.Decode(&groups); err != nil {
		return nil, shared.Invalid("malformed Garmin activity summaries")
	}

	var trailing any

	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, shared.Invalid("trailing Garmin activity summaries")
	}

	for _, group := range groups {
		rows = append(rows, group.Activities...)
	}

	return rows, nil
}

func (index summaryIndex) add(row summary) {
	if row.ActivityID == 0 || row.DeviceID == 0 || row.DeviceID > math.MaxUint32 || row.BeginTimestamp <= 0 {
		return
	}

	key := summaryIdentity{serial: uint32(row.DeviceID), created: row.BeginTimestamp}

	if _, exists := index[key]; exists {
		index[key] = nil

		return
	}

	metadata := row.metadata()
	index[key] = &metadata
}

func (index summaryIndex) find(file *mesgdef.FileId) *activity.SourceMetadata {
	if file == nil || file.Manufacturer != typedef.ManufacturerGarmin || file.SerialNumber == basetype.Uint32zInvalid ||
		file.TimeCreated.IsZero() || file.Number != basetype.Uint16Invalid {
		return nil
	}

	return index[summaryIdentity{serial: file.SerialNumber, created: file.TimeCreated.UnixMilli()}]
}

func (row summary) metadata() activity.SourceMetadata {
	started := time.UnixMilli(row.BeginTimestamp).UTC()

	return activity.SourceMetadata{
		Provider: activity.ProviderGarmin, ActivityID: strconv.FormatUint(row.ActivityID, 10),
		StartedAt: &started, Title: row.Name, SportType: knownSportType(row.ActivityType), LocationName: row.LocationName,
		DistanceMeters: scaledSummary(row.Distance, centimetersPerMeter), ElapsedSeconds: scaledSummary(row.ElapsedDuration, millisecondsPerSecond),
		MovingSeconds: scaledSummary(row.MovingDuration, millisecondsPerSecond), AscentMeters: scaledSummary(row.ElevationGain, centimetersPerMeter),
	}
}

func scaledSummary(value *float64, divisor float64) *float64 {
	if value == nil || *value < 0 || math.IsNaN(*value) || math.IsInf(*value, 0) {
		return nil
	}

	return new(*value / divisor)
}

func knownSportType(value string) string {
	candidate := activity.Recording{}
	candidate.SetType(activity.TypeFields{SportType: value})

	if candidate.Summary.Sport == activity.SportUnknown {
		return ""
	}

	return value
}
