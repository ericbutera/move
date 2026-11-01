package files_test

import (
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
)

func TestActivityFileParsesTheActivityAndResolvesItsLocality(t *testing.T) {
	examples, _ := fixtures.ActivityExamples()
	examples = append(examples, fixtures.New(fixtures.DefaultSeed).HistoricalActivity())

	for _, example := range examples {
		t.Run(example.Name, func(t *testing.T) {
			parser, activityFile := helpers.ActivityParser(t, example.Data)
			parsedActivity, _ := parser.ParseActivityFile(t.Context(), activityFile)
			assert.Equal(t, example.Expected, parsedActivity)
		})
	}
}
