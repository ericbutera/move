package files_test

import (
	"testing"

	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
)

func TestXMLReadsTheActivityInsteadOfDocumentAndExtensionFields(t *testing.T) {
	for _, example := range fixtures.XMLActivityExamples() {
		t.Run(example.Name, func(t *testing.T) {
			parser, activityFile := helpers.ActivityParser(t, example.Data)
			parsedActivity, _ := parser.ParseActivityFile(t.Context(), activityFile)

			assert.Equal(t, example.Expected, parsedActivity)
		})
	}
}

func TestTCXLapsUseTheirOwnStartTimes(t *testing.T) {
	example := fixtures.MultipleLapTCX()
	parser, activityFile := helpers.ActivityParser(t, example.Data)
	parsedActivity, _ := parser.ParseActivityFile(t.Context(), activityFile)

	assert.Equal(t, example.Expected, parsedActivity)
}
