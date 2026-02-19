package main

import (
	"context"
	"os"

	"subscription-aggregator/internal/app"
	"subscription-aggregator/internal/config"

	_ "subscription-aggregator/docs"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	switch cmd {
	case "serve":
		if err := app.RunServe(ctx, cfg); err != nil {
			panic(err)
		}
	case "migrate":
		if err := app.RunMigrate(ctx, cfg); err != nil {
			panic(err)
		}
	default:
		panic("unknown command: " + cmd + " (use serve|migrate)")
	}
}
