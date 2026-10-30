package helpers

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/ericbutera/move/internal/api"
	"github.com/ericbutera/move/internal/test/fixtures"
)

func APIServer(options api.Options) http.Handler {
	options.Logger = slog.New(slog.DiscardHandler)

	return api.NewServer(options)
}

func ReadyAPIServer() http.Handler {
	return APIServer(api.Options{
		Readiness:   func(context.Context) error { return nil },
		ServiceName: fixtures.ServiceOverride, Version: fixtures.Version,
	})
}
