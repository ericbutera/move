package bulk_test

import (
	"testing"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/ericbutera/move/internal/bulk"
	bulkhelpers "github.com/ericbutera/move/internal/test/helpers/bulk"
	"github.com/stretchr/testify/assert"
	"go.temporal.io/sdk/testsuite"
)

func TestProviderActivityBecomesTheExpectedNativeSource(t *testing.T) {
	for _, provider := range []bulk.Provider{bulk.Garmin, bulk.Strava} {
		t.Run(string(provider), func(t *testing.T) {
			setup := bulkhelpers.NewRetention(t, provider)

			var suite testsuite.WorkflowTestSuite

			environment := suite.NewTestActivityEnvironment()
			environment.RegisterActivity(setup.Retention.Retain)
			value, _ := environment.ExecuteActivity(setup.Retention.Retain, setup.Item, provider)

			var command activityimport.Command

			_ = value.Get(&command)
			assert.Equal(t, setup.Command, command)
		})
	}
}
