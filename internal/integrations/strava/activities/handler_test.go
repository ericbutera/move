package activities_test

import (
	"testing"

	helpers "github.com/ericbutera/move/internal/test/helpers/integrations/strava"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/stretchr/testify/assert"
)

func TestActivityDeliveryPreservesProviderAuthority(t *testing.T) {
	setup := helpers.NewAcceptedDeliveryHandler(t)
	setup.Activity.Context.Authority = stravav1.EventAuthority_EVENT_AUTHORITY_PROVIDER_CONFIRMED
	_, _ = setup.Handler.UpsertActivity(t.Context(), &stravav1.UpsertActivityRequest{Activity: setup.Activity})
	assert.Equal(t, setup.Activity.GetContext().GetAuthority(), setup.Delivery.Context.GetAuthority())
}
