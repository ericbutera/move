package strava_test

import (
	"testing"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	"github.com/stretchr/testify/assert"
)

func TestCaptureSubmissionKeepsDistinctActivityIdentities(t *testing.T) {
	setup := helpers.NewStravaClientTest(t)
	input := fixtures.New(fixtures.DefaultSeed).StravaCapture()
	other := input
	other.ActivityID++

	setup.ExpectStart(integration.CaptureWorkflowName, input, 1)
	setup.ExpectStart(integration.CaptureWorkflowName, other, 1)
	_, _ = setup.Client.StartCapture(t.Context(), input)
	_, _ = setup.Client.StartCapture(t.Context(), other)
	assert.NotEqual(t, setup.Options[0].ID, setup.Options[1].ID)
}
