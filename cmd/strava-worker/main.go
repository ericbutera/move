package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ericbutera/move/internal/core/observability"
	strava "github.com/ericbutera/move/internal/integrations/strava/worker"
	"github.com/samber/lo"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	settings := strava.Load()
	logger := observability.NewLogger(settings.ServiceName, os.Stdout)
	lo.Must0(strava.Run(ctx, settings, logger))
}
