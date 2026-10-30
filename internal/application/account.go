package application

import (
	"context"

	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/integrations/stravagateway"
	accountstore "github.com/ericbutera/move/internal/storage/account"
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

	gateway, connection, err := stravagateway.NewAuthorizationClient(settings)
	lo.Must0(err)

	return account.NewService(repository, gateway), repository.Ready, connection.Close
}
