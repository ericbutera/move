package strava

import sdk "github.com/ericbutera/move/sdk/strava"

// WebhookInput contains only routing metadata; ingress must resolve its authorized connection first.
type WebhookInput struct {
	Scope

	ObjectType     sdk.WebhookEventObjectType `json:"object_type"`
	ObjectID       int64                      `json:"object_id"`
	Aspect         sdk.WebhookEventAspectType `json:"aspect"`
	AthleteID      int64                      `json:"athlete_id"`
	SubscriptionID int64                      `json:"subscription_id"`
	EventTime      int64                      `json:"event_time"`
}

func NewWebhookInput(scope Scope, event sdk.WebhookEvent) WebhookInput {
	return WebhookInput{
		Scope: scope, ObjectType: event.ObjectType, ObjectID: event.ObjectId,
		Aspect: event.AspectType, AthleteID: event.OwnerId,
		SubscriptionID: event.SubscriptionId, EventTime: event.EventTime,
	}
}

func (input WebhookInput) Validate() error {
	if err := input.Scope.Validate(); err != nil {
		return err
	}

	if !input.ObjectType.Valid() || !input.Aspect.Valid() || input.ObjectID <= 0 ||
		input.AthleteID <= 0 || input.SubscriptionID <= 0 || input.EventTime <= 0 {
		return terminal("Valid Strava webhook routing metadata is required", invalidInput)
	}

	return nil
}
