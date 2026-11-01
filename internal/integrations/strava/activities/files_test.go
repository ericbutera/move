package activities_test

import (
	"testing"

	fixtures "github.com/ericbutera/move/internal/test/fixtures/integrations/strava"
	helpers "github.com/ericbutera/move/internal/test/helpers/integrations/strava"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/proto"
)

func TestActivityDeliveryPreservesFileAvailabilityAndDescriptors(t *testing.T) {
	for _, state := range fixtures.ActivityFileStates() {
		t.Run(state.String(), func(t *testing.T) {
			setup := helpers.NewAcceptedDeliveryHandler(t)
			setup.Activity.Sources = fixtures.New(fixtures.DefaultSeed).FilesForState(state)
			_, _ = setup.Handler.UpsertActivity(t.Context(), &stravav1.UpsertActivityRequest{Activity: setup.Activity})
			assert.True(t, proto.Equal(setup.Activity.GetSources(), setup.Delivery.Files))
		})
	}
}
