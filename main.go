package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"gabe565.com/healthchecks-mcp/internal/config"
	"gabe565.com/healthchecks-mcp/internal/healthchecks"
	"gabe565.com/healthchecks-mcp/internal/server"
	"gabe565.com/utils/httpx"
	"gabe565.com/utils/versionx"
	"github.com/caarlos0/env/v11"
)

var version = "beta"

func main() {
	if err := run(); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

func run() error {
	conf, err := env.ParseAs[config.Config]()
	if err != nil {
		return err
	}
	if err := conf.Finalize(); err != nil {
		return err
	}

	// Logs always go to stderr: stdout carries the MCP stdio transport.
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: conf.LogLevel})))

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	commit := versionx.CommitFromVCS().Short()
	slog.Info("Healthchecks MCP", "version", version, "commit", commit,
		"transport", conf.Transport, "writes", conf.AllowWrites)

	client, err := healthchecks.New(conf.URL, conf.APIKey,
		healthchecks.WithUserAgent(httpx.BuildUserAgent("healthchecks-mcp", version, commit)),
	)
	if err != nil {
		return err
	}

	s, err := server.New(&conf, client, version)
	if err != nil {
		return err
	}
	return server.Run(ctx, &conf, s)
}
