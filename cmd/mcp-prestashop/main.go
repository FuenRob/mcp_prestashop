package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	server := mcpserver.NewWithOptions(version, services, mcpserver.Options{
		ReadOnly:      cfg.ReadOnly,
		DefaultDryRun: cfg.DryRun,
		Toolsets:      cfg.Toolsets,
	}, logger)

	switch cfg.Transport {
	case config.TransportStdio:
		logger.Info("starting mcp-prestashop server",
			"version", version,
			"transport", cfg.Transport,
			"base_url", cfg.BaseURL,
			"read_only", cfg.ReadOnly,
			"dry_run", cfg.DryRun,
			"toolsets", cfg.Toolsets,
			"scopes_count", len(cfg.Scopes),
		)

		if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil && !errors.Is(err, context.Canceled) {
			logger.Error("mcp server stopped with error", "error", err.Error())
			os.Exit(1)
		}

	case config.TransportHTTP:
		httpHandler := mcpserver.NewHTTPHandler(server, mcpserver.HTTPOptions{
			Version:   version,
			Path:      cfg.HTTPPath,
			AuthToken: cfg.HTTPAuthToken,
			Stateless: cfg.HTTPStateless,
			Logger:    logger,
		})

		httpServer := &http.Server{
			Addr:              cfg.HTTPAddr,
			Handler:           httpHandler,
			ReadHeaderTimeout: 10 * time.Second,
		}

		logger.Info("starting mcp-prestashop server",
			"version", version,
			"transport", cfg.Transport,
			"http_addr", cfg.HTTPAddr,
			"http_path", cfg.HTTPPath,
			"http_stateless", cfg.HTTPStateless,
			"http_auth_enabled", cfg.HTTPAuthToken != "",
			"base_url", cfg.BaseURL,
			"read_only", cfg.ReadOnly,
			"dry_run", cfg.DryRun,
			"toolsets", cfg.Toolsets,
			"scopes_count", len(cfg.Scopes),
		)

		errCh := make(chan error, 1)
		go func() {
			errCh <- httpServer.ListenAndServe()
		}()

		select {
		case <-ctx.Done():
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := httpServer.Shutdown(shutdownCtx); err != nil {
				logger.Error("http server shutdown error", "error", err.Error())
				os.Exit(1)
			}
		case err := <-errCh:
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				logger.Error("http server stopped with error", "error", err.Error())
				os.Exit(1)
			}
		}

	default:
		logger.Error("unsupported MCP transport", "transport", cfg.Transport)
		os.Exit(1)
	}

	logger.Info("mcp-prestashop server shut down cleanly")
}
