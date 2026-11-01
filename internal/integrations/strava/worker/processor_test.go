package worker_test

import (
	"testing"

	helpers "github.com/ericbutera/move/internal/test/helpers/integrations/strava"
	"github.com/stretchr/testify/assert"
)

func TestStravaImportPreparesTheSavedActivityFile(t *testing.T) {
	setup := helpers.NewProcessorTest(t)
	input, _ := setup.Processor.PrepareActivityFile(t.Context(), setup.Input)
	assert.Equal(t, setup.Expected, input)
}
