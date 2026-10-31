package fixtures

import (
	"embed"
	"encoding/json"
	"time"

	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/timestamppb"
)

//go:embed webhooks/*.json
var gatewayMessages embed.FS

type GatewayMessageExample struct {
	Name      string
	Lifecycle GatewayCase
	Fields    []string
}

func GatewayMessageExamples() []GatewayMessageExample {
	lifecycle := GatewayLifecycle()

	return []GatewayMessageExample{
		{Name: "activity-create", Lifecycle: lifecycle[0]},
		{Name: "activity-title-update", Lifecycle: lifecycle[1], Fields: []string{"title"}},
		{Name: "activity-type-update", Lifecycle: lifecycle[1], Fields: []string{"type"}},
		{Name: "activity-private-update", Lifecycle: lifecycle[1], Fields: []string{"private"}},
		{Name: "activity-public-update", Lifecycle: lifecycle[1], Fields: []string{"private"}},
		{Name: "activity-combined-update", Lifecycle: lifecycle[1], Fields: []string{"private", "title", "type"}},
		{Name: "activity-delete", Lifecycle: lifecycle[2]},
		{Name: "athlete-deauthorization", Lifecycle: lifecycle[3], Fields: []string{"authorized"}},
		{Name: "athlete-deauthorization-boolean", Lifecycle: lifecycle[3], Fields: []string{"authorized"}},
	}
}

func (factory *Factory) GatewayMessagePayload(example GatewayMessageExample) *gatewayv1.DeliveryPayload {
	raw := lo.Must(gatewayMessages.ReadFile("webhooks/" + example.Name + ".json"))

	var event struct {
		ObjectID       int64 `json:"object_id"`
		AthleteID      int64 `json:"owner_id"`
		SubscriptionID int64 `json:"subscription_id"`
		EventTime      int64 `json:"event_time"`
	}
	lo.Must0(json.Unmarshal(raw, &event))

	payload := factory.GatewayPayload(example.Lifecycle)
	payload.Event.ObjectId = event.ObjectID
	payload.Event.OwnerId = event.AthleteID
	payload.Event.SubscriptionId = event.SubscriptionID
	payload.Event.EventTime = timestamppb.New(time.Unix(event.EventTime, 0))
	payload.Event.ProviderEventJson = raw
	payload.Binding.AthleteId = event.AthleteID

	return payload
}
