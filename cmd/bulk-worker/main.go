package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/observability"
	"github.com/ericbutera/move/workers/bulk"
	"github.com/samber/lo"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	settings := config.Load()
	settings.BulkEnabled = true
	lo.Must0(settings.Validate())
	logger := observability.NewLogger(settings.ServiceName, os.Stdout)
	lo.Must0(bulk.Run(ctx, settings, logger))
}
