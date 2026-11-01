package files_test

import (
	"strconv"
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	stravafixtures "github.com/ericbutera/move/internal/test/fixtures/integrations/strava"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
)

func TestStravaActivityFileUsesTheSharedParser(t *testing.T) {
	for _, withGPS := range []bool{false, true} {
		t.Run("gps="+strconv.FormatBool(withGPS), func(t *testing.T) {
			parser, file := helpers.ActivityParser(t, stravafixtures.ActivityBytes(withGPS), fixtures.WithActivityFileFilename("activity.json"))
			parsedActivity, _ := parser.ParseActivityFile(t.Context(), file)
			assert.Equal(t, stravafixtures.ParsedActivity(withGPS), parsedActivity)
		})
	}
}

func TestLargeStravaActivityFileProducesTheParsedActivity(t *testing.T) {
	parser, file := helpers.ActivityParser(t, stravafixtures.LargeActivityBytes(), fixtures.WithActivityFileFilename("activity.json"))
	parsedActivity, _ := parser.ParseActivityFile(t.Context(), file)
	assert.Equal(t, stravafixtures.ParsedActivity(false), parsedActivity)
}

func TestManualUploadCannotUseDisguisedStravaJSON(t *testing.T) {
	parser, file := helpers.ActivityParser(t, stravafixtures.ActivityBytes(false), fixtures.WithActivityFileFilename("activity.gpx"))
	_, err := parser.ParseActivityFile(t.Context(), file)
	assert.ErrorIs(t, err, activities.ErrInvalidActivityFile)
}

func TestXMLCannotMasqueradeAsStravaJSON(t *testing.T) {
	parser, file := helpers.ActivityParser(t, []byte(fixtures.GPXActivity), fixtures.WithActivityFileFilename("activity.json"))
	_, err := parser.ParseActivityFile(t.Context(), file)
	assert.ErrorIs(t, err, activities.ErrInvalidActivityFile)
}
