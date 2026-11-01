package ent

import (
	"context"

	"github.com/ericbutera/move/internal/activities"
)

func (client *ActivityClient) SaveParsedActivity(ctx context.Context, input activities.SaveActivityInput) error {
	command, parsedActivity := input.Command, input.ParsedActivity

	return client.Create().SetID(command.ID).SetUserPid(command.UserID).
		SetTitle(parsedActivity.Title).SetStartAt(parsedActivity.Start).SetLocation(parsedActivity.Location).
		SetActivityType(string(parsedActivity.Type)).Exec(ctx)
}
