package main

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/samber/lo"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	lo.Must0(newCommand().ExecuteContext(ctx))
}
