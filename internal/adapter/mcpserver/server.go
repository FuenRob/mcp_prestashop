package mcpserver

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-prestashop/internal/config"
	"mcp-prestashop/internal/domain"
	"mcp-prestashop/internal/domain/catalog"
	"mcp-prestashop/internal/domain/customer"
	"mcp-prestashop/internal/domain/order"
)

const dryRunMessage = "Dry-run enabled: no changes were sent to PrestaShop."

// Services bundles all domain services required by the MCP server adapter.
type Services struct {
	Catalog  *catalog.Service
	Customer *customer.Service
	Order    *order.Service
}

// Options configures optional runtime guardrails and toolset selection for the MCP server adapter.
type Options struct {
	ReadOnly      bool
	DefaultDryRun bool
	Toolsets      []string
}

// DryRunInput provides an optional per-call dry-run override for mutating tools.
type DryRunInput struct {
	DryRun *bool `json:"dryRun,omitempty" jsonschema:"When true, validates inputs and returns a preview without sending any write request to PrestaShop"`
}

// Effective resolves whether dry-run mode is active for a call using defaultDryRun when omitted.
func (in DryRunInput) Effective(defaultDryRun bool) bool {
	if in.DryRun != nil {
		return *in.DryRun
	}
	return defaultDryRun
}

// DryRunOutput is returned by mutating tools when dry-run mode prevents sending writes to PrestaShop.
type DryRunOutput struct {
	DryRun      bool                `json:"dryRun"`
	Tool        string              `json:"tool"`
	Method      string              `json:"method"`
	Path        string              `json:"path"`
	ShopContext *domain.ShopContext `json:"shopContext,omitempty"`
	Payload     any                 `json:"payload,omitempty"`
	Message     string              `json:"message"`
}

func newDryRunOutput(ctx context.Context, tool, method, path string, payload any) DryRunOutput {
	var shopCtx *domain.ShopContext
	if sc, ok := domain.ShopContextFrom(ctx); ok && !sc.IsZero() {
		scCopy := sc
		shopCtx = &scCopy
	}
	return DryRunOutput{
		DryRun:      true,
		Tool:        tool,
		Method:      method,
		Path:        path,
		ShopContext: shopCtx,
		Payload:     payload,
		Message:     dryRunMessage,
	}
}

// ShopContextInput provides optional per-call PrestaShop 9 multishop context overrides.
type ShopContextInput struct {
	ShopID      *int `json:"shopId,omitempty" jsonschema:"Optional PrestaShop multishop shop ID override for this call"`
	ShopGroupID *int `json:"shopGroupId,omitempty" jsonschema:"Optional PrestaShop multishop shop group ID override for this call"`
	AllShops    bool `json:"allShops,omitempty" jsonschema:"When true, runs this call in the all-shops multishop context"`
}

// Apply validates the multishop override fields and attaches them to ctx when present.
func (in ShopContextInput) Apply(ctx context.Context) (context.Context, error) {
	var sc domain.ShopContext
	if in.ShopID != nil {
		if *in.ShopID <= 0 {
			return ctx, fmt.Errorf("%w: shopId must be greater than zero", domain.ErrValidation)
		}
		sc.ShopID = *in.ShopID
	}
	if in.ShopGroupID != nil {
		if *in.ShopGroupID <= 0 {
			return ctx, fmt.Errorf("%w: shopGroupId must be greater than zero", domain.ErrValidation)
		}
		sc.ShopGroupID = *in.ShopGroupID
	}
	sc.AllShops = in.AllShops

	if err := sc.Validate(); err != nil {
		return ctx, err
	}
	if !sc.IsZero() {
		return domain.WithShopContext(ctx, sc), nil
	}
	return ctx, nil
}

// ListInput is the shared input schema for paginated PrestaShop 9 list tools.
type ListInput struct {
	Limit     *int              `json:"limit,omitempty" jsonschema:"Maximum number of items to return per page"`
	Offset    *int              `json:"offset,omitempty" jsonschema:"Zero-based offset for pagination"`
	OrderBy   string            `json:"orderBy,omitempty" jsonschema:"Field name to sort results by"`
	SortOrder string            `json:"sortOrder,omitempty" jsonschema:"Sort direction: asc or desc"`
	Filters   map[string]string `json:"filters,omitempty" jsonschema:"Key-value map of PrestaShop API filters (e.g. {\"name\": \"mug\"})"`
	ShopContextInput
}

func (in ListInput) toDomain() domain.ListParams {
	return domain.ListParams{
		Limit:     in.Limit,
		Offset:    in.Offset,
		OrderBy:   in.OrderBy,
		SortOrder: in.SortOrder,
		Filters:   in.Filters,
	}
}

// DeleteOutput is the structured confirmation returned by destructive delete tools.
type DeleteOutput struct {
	Deleted  bool   `json:"deleted"`
	Resource string `json:"resource"`
	ID       int    `json:"id"`
	Mode     string `json:"mode,omitempty"`
}

// New constructs and configures the official MCP server with default runtime options.
func New(version string, services Services, logger *slog.Logger) *mcp.Server {
	return NewWithOptions(version, services, Options{}, logger)
}

// NewWithOptions constructs and configures the official MCP server with explicit runtime options.
func NewWithOptions(version string, services Services, opts Options, logger *slog.Logger) *mcp.Server {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "mcp-prestashop",
		Version: version,
	}, nil)

	server.AddReceivingMiddleware(loggingMiddleware(logger))

	enabled := enabledToolsets(opts.Toolsets)
	if enabled[config.ToolsetCatalog] && services.Catalog != nil {
		registerCatalogTools(server, services.Catalog, opts)
	}
	if enabled[config.ToolsetCustomers] && services.Customer != nil {
		registerCustomerTools(server, services.Customer, opts)
	}
	if enabled[config.ToolsetOrders] && services.Order != nil {
		registerOrderTools(server, services.Order, opts)
	}

	return server
}

func enabledToolsets(toolsets []string) map[string]bool {
	enabled := make(map[string]bool, len(config.AllToolsets))
	if len(toolsets) == 0 {
		for _, ts := range config.AllToolsets {
			enabled[ts] = true
		}
		return enabled
	}
	for _, raw := range toolsets {
		ts := strings.ToLower(strings.TrimSpace(raw))
		if ts == config.ToolsetAll {
			for _, all := range config.AllToolsets {
				enabled[all] = true
			}
			return enabled
		}
		if ts != "" {
			enabled[ts] = true
		}
	}
	return enabled
}

func loggingMiddleware(logger *slog.Logger) mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			start := time.Now()
			toolName := ""
			if method == "tools/call" && mcp.HasParams(req) {
				if params, ok := req.GetParams().(*mcp.CallToolParamsRaw); ok && params != nil {
					toolName = params.Name
				}
			}

			result, err := next(ctx, method, req)
			duration := time.Since(start)

			if method == "tools/call" {
				if err != nil {
					logger.ErrorContext(ctx, "mcp tool protocol error",
						"tool", toolName,
						"duration_ms", duration.Milliseconds(),
						"error", err.Error(),
					)
					return result, err
				}
				if callRes, ok := result.(*mcp.CallToolResult); ok && callRes != nil && callRes.IsError {
					logger.WarnContext(ctx, "mcp tool returned error",
						"tool", toolName,
						"duration_ms", duration.Milliseconds(),
					)
					return result, nil
				}
				logger.InfoContext(ctx, "mcp tool call completed",
					"tool", toolName,
					"duration_ms", duration.Milliseconds(),
				)
				return result, nil
			}

			if err != nil {
				logger.ErrorContext(ctx, "mcp request failed",
					"method", method,
					"duration_ms", duration.Milliseconds(),
					"error", err.Error(),
				)
			} else {
				logger.DebugContext(ctx, "mcp request completed",
					"method", method,
					"duration_ms", duration.Milliseconds(),
				)
			}
			return result, err
		}
	}
}

func boolPtr(v bool) *bool {
	return &v
}

func readAnnotations(title string) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    true,
		IdempotentHint:  true,
		DestructiveHint: boolPtr(false),
		OpenWorldHint:   boolPtr(true),
	}
}

func createAnnotations(title string) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    false,
		IdempotentHint:  false,
		DestructiveHint: boolPtr(false),
		OpenWorldHint:   boolPtr(true),
	}
}

func updateAnnotations(title string, idempotent bool) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    false,
		IdempotentHint:  idempotent,
		DestructiveHint: boolPtr(false),
		OpenWorldHint:   boolPtr(true),
	}
}

func deleteAnnotations(title string) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    false,
		IdempotentHint:  false,
		DestructiveHint: boolPtr(true),
		OpenWorldHint:   boolPtr(true),
	}
}
