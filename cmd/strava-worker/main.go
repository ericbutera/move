package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ericbutera/move/internal/core/observability"
	"github.com/ericbutera/move/internal/stravaworker"
	"github.com/samber/lo"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	settings := stravaworker.Load()
	logger := observability.NewLogger(settings.ServiceName, os.Stdout)
	lo.Must0(stravaworker.Run(ctx, settings, logger))
}
