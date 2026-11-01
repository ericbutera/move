package application

import (
	"context"

	"github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/integrations/strava/account"
	accountstore "github.com/ericbutera/move/internal/integrations/strava/account/storage"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/samber/lo"
)

func newAccount(
	client *ent.Client, settings account.Config,
) (*account.Service, func(context.Context) error, func() error) {
	repository := accountstore.NewRepository(client, settings.AppID)
	if !settings.Enabled {
		return account.NewService(repository, nil), repository.Ready, func() error { return nil }
	}

	authorization, connection, err := strava.NewAuthorizationClient(settings)
	lo.Must0(err)

	return account.NewService(repository, authorization), repository.Ready, connection.Close
}
