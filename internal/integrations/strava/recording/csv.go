package recording

import (
	"errors"
	"io"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/integrations/strava/activitycsv"
	common "github.com/ericbutera/move/internal/recording"
)

// DecodeCSV accepts exactly one retained summary row. Observations remain absent.
func DecodeCSV(input io.Reader, source activity.Import) (activity.Recording, error) {
	value := common.New(source)

	reader, err := activitycsv.New(input)
	if err != nil {
		return value, err
	}

	row, err := reader.Next()
	if err != nil {
		return value, common.Invalid("missing Strava summary row")
	}

	if _, err := reader.Next(); !errors.Is(err, io.EOF) {
		return value, common.Invalid("expected one Strava summary row")
	}

	value.Summary, err = row.Summary()
	if err != nil {
		return value, err
	}

	value.SetType(activity.TypeFields{Vocabulary: "strava", Provider: "strava", SportType: row.Metadata.SportType})

	if err := common.Prepare(&value); err != nil {
		return value, err
	}

	return value, nil
}
