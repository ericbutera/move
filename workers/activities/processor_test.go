package activities_test

import (
	"errors"
	"testing"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/ericbutera/move/internal/test/helpers"
	activityworker "github.com/ericbutera/move/workers/activities"
	"github.com/stretchr/testify/assert"
	"go.temporal.io/sdk/temporal"
)

func TestInvalidActivityStopsProcessingRetries(t *testing.T) {
	parser, file := helpers.ActivityParser(t, []byte(fixtures.UnparsedActivity))
	processor := activityworker.NewProcessor(nil, parser)
	_, err := processor.ParseActivityFile(t.Context(), activities.ImportInput{ActivityFile: file})

	var failure *temporal.ApplicationError

	assert.True(t, errors.As(err, &failure) && failure.NonRetryable())
}
