package application

import (
	"github.com/ericbutera/move/internal/account"
	"github.com/ericbutera/move/internal/integrations/stravagateway"
	accountstore "github.com/ericbutera/move/internal/storage/account"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/samber/lo"
)

func newAccount(client *ent.Client, settings account.Config) (*account.Service, func() error) {
	repository := accountstore.NewRepository(client, settings.AppID)
	if !settings.Enabled {
		return account.NewService(repository, nil), func() error { return nil }
	}

	gateway, connection, err := stravagateway.NewAuthorizationClient(settings)
	lo.Must0(err)

	return account.NewService(repository, gateway), connection.Close
}
