package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-prestashop/internal/adapter/mcpserver"
	"mcp-prestashop/internal/adapter/prestashop"
	"mcp-prestashop/internal/config"
	"mcp-prestashop/internal/domain/catalog"
	"mcp-prestashop/internal/domain/customer"
	"mcp-prestashop/internal/domain/order"
)

// version can be overridden at build time using -ldflags "-X main.version=...".
var version = "0.1.0"

func main() {
	cfg, err := config.Load()
	if err != nil {
		// Log strictly to stderr so stdout remains reserved for MCP JSON-RPC frames.
		bootLogger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
		bootLogger.Error("configuration error", "error", err.Error())
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	psClient := prestashop.NewClient(cfg, logger)
	catalogRepo := prestashop.NewCatalogRepository(psClient)
	customerRepo := prestashop.NewCustomerRepository(psClient)
	orderRepo := prestashop.NewOrderRepository(psClient)

	services := mcpserver.Services{
		Catalog:  catalog.NewService(catalogRepo, catalogRepo, cfg.ReadOnly),
		Customer: customer.NewService(customerRepo, cfg.ReadOnly),
		Order:    order.NewService(orderRepo, cfg.ReadOnly),
	}

	server := mcpserver.New(version, services, logger)

	logger.Info("starting mcp-prestashop server",
		"version", version,
		"base_url", cfg.BaseURL,
		"read_only", cfg.ReadOnly,
		"scopes_count", len(cfg.Scopes),
	)

	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil && !errors.Is(err, context.Canceled) {
		logger.Error("mcp server stopped with error", "error", err.Error())
		os.Exit(1)
	}

	logger.Info("mcp-prestashop server shut down cleanly")
}
