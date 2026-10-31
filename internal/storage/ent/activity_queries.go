package ent

import (
	"context"

	"github.com/ericbutera/move/internal/activities"
)

func (client *ActivityClient) SaveMetadata(ctx context.Context, input activities.SaveActivityInput) error {
	command, metadata := input.Command, input.Metadata

	return client.Create().SetID(command.ID).SetOwnerPid(command.OwnerID).
		SetTitle(metadata.Title).SetStartAt(metadata.Start).SetLocation(metadata.Location).
		SetActivityType(string(metadata.Type)).Exec(ctx)
}
