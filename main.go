package main

import (
	"context"
	"os/signal"
	statusservice "status-service/cmd/status-service"
	"syscall"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	statusservice.RunServer(ctx)
}
