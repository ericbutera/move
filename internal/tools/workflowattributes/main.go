// Command workflowattributes explicitly registers Move's root execution search indexes.
package main

import (
	"context"
	"log/slog"

	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/core/temporal"
	"github.com/ericbutera/move/internal/core/workflowmetadata"
	"github.com/samber/lo"
)

func main() {
	settings := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), settings.StartupTimeout)
	defer cancel()

	connection := temporal.Connect(ctx, settings, slog.Default())
	defer connection.Close()

	lo.Must0(workflowmetadata.Register(ctx, connection.OperatorService(), settings.TemporalNamespace))
}
