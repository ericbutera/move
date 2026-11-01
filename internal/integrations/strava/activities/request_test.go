package activities_test

import (
	"testing"

	fixtures "github.com/ericbutera/move/internal/test/fixtures/integrations/strava"
	helpers "github.com/ericbutera/move/internal/test/helpers/integrations/strava"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/stretchr/testify/assert"
)

func TestActivityDeliveryIdentityIgnoresTransportAttempts(t *testing.T) {
	setup := helpers.NewAcceptedDeliveryHandler(t)
	setup.ExpectAcceptance()
	request := &stravav1.UpsertActivityRequest{Activity: setup.Activity, Attempt: &stravav1.DeliveryAttempt{Attempt: 1}}
	_, _ = setup.Handler.UpsertActivity(t.Context(), request)
	first := setup.Delivery.Hash
	request.Attempt.Attempt = 2
	_, _ = setup.Handler.UpsertActivity(t.Context(), request)
	assert.Equal(t, first, setup.Delivery.Hash)
}

func TestActivityDeliveryPreservesUnknownFields(t *testing.T) {
	setup := helpers.NewAcceptedDeliveryHandler(t)
	activity := fixtures.ActivityWithUnknownField(setup.Activity)
	_, _ = setup.Handler.UpsertActivity(t.Context(), &stravav1.UpsertActivityRequest{Activity: activity})
	decoded := helpers.DecodeActivity(setup.Delivery.Bytes)
	assert.Equal(t, activity.ProtoReflect().GetUnknown(), decoded.ProtoReflect().GetUnknown())
}

func TestActivityDeletionAndDisconnectHaveDifferentDeliveryIdentities(t *testing.T) {
	setup := helpers.NewAcceptedDeliveryHandler(t)
	setup.ExpectAcceptance()
	details := setup.Activity.GetContext()
	_, _ = setup.Handler.DeleteActivity(t.Context(), &stravav1.DeleteActivityRequest{Activity: &stravav1.ActivityDeletion{
		Context: details, ActivityId: fixtures.ActivityID,
	}})
	deletion := setup.Delivery.Hash
	_, _ = setup.Handler.Disconnect(t.Context(), &stravav1.DisconnectRequest{Connection: &stravav1.Disconnection{
		Context: details, AthleteId: fixtures.AthleteID,
	}})
	assert.NotEqual(t, deletion, setup.Delivery.Hash)
}
