package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activities"
	helpers "github.com/ericbutera/move/internal/test/helpers/integrations/strava"
	"github.com/stretchr/testify/assert"
)

func TestStravaActivityImportWaitsForTheActivityImportResult(t *testing.T) {
	setup := helpers.NewWorkflowTest(t)

	var result activities.Result

	_ = setup.Environment.GetWorkflowResult(&result)
	assert.Equal(t, setup.Result, result)
}

func TestStravaActivityImportUsesTheSharedImportWorker(t *testing.T) {
	setup := helpers.NewWorkflowTest(t)
	assert.Equal(t, activities.TaskQueue, setup.Queue)
}
