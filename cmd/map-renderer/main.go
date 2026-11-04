package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"github.com/ericbutera/move/workers/maps/app"
	"github.com/samber/lo"
)

func run(ctx context.Context, args []string) error {
	config, err := app.LoadConfig()
	if err != nil {
		return err
	}

	if len(args) == 1 && args[0] == "healthcheck" {
		return app.CheckHealth(ctx, config)
	}

	if len(args) != 0 {
		return ErrCommand
	}

	return app.Run(ctx, config)
}

var ErrCommand = errors.New("unknown renderer command")

func main() { lo.Must0(runMain()) }

func runMain() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	return run(ctx, os.Args[1:])
}
