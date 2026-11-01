package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/observability"
	activityworker "github.com/ericbutera/move/workers/activities"
	"github.com/samber/lo"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	settings := config.Load()
	logger := observability.NewLogger(settings.ServiceName, os.Stdout)
	lo.Must0(activityworker.Run(ctx, settings, logger))
}
