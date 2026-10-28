package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ericbutera/move/internal/application"
	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/observability"
	"github.com/samber/lo"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	settings := config.Load()
	logger := observability.NewLogger(settings.ServiceName, os.Stdout)
	lo.Must0(application.Run(ctx, settings, logger))
}
