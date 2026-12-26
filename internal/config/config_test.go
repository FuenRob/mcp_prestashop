package config

import (
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"time"
)

func mapLookup(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		val, ok := values[key]
		return val, ok
	}
}

func TestLoadFromLookup_DefaultsAndNormalization(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		baseURL     string
		wantBaseURL string
	}{
		{
			name:        "plain base url",
			baseURL:     "https://shop.example.com",
			wantBaseURL: "https://shop.example.com",
		},
		{
			name:        "trailing slashes stripped",
			baseURL:     "https://shop.example.com///",
			wantBaseURL: "https://shop.example.com",
		},
		{
			name:        "admin-api suffix stripped",
			baseURL:     "https://shop.example.com/admin-api",
			wantBaseURL: "https://shop.example.com",
		},
		{
			name:        "admin-api suffix with trailing slash and subpath",
			baseURL:     "https://shop.example.com/store/admin-api/",
			wantBaseURL: "https://shop.example.com/store",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg, err := LoadFromLookup(mapLookup(map[string]string{
				"PRESTASHOP_BASE_URL":      tc.baseURL,
				"PRESTASHOP_CLIENT_ID":     "cid",
				"PRESTASHOP_CLIENT_SECRET": "csecret",
			}))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.BaseURL != tc.wantBaseURL {
				t.Errorf("BaseURL = %q, want %q", cfg.BaseURL, tc.wantBaseURL)
			}
			if cfg.Timeout != DefaultTimeout {
				t.Errorf("Timeout = %v, want %v", cfg.Timeout, DefaultTimeout)
			}
			if cfg.ReadOnly {
				t.Errorf("ReadOnly = true, want false")
			}
			if cfg.DryRun {
				t.Errorf("DryRun = true, want false")
			}
			if cfg.InsecureTLS {
				t.Errorf("InsecureTLS = true, want false")
			}
			if cfg.LogLevel != slog.LevelInfo {
				t.Errorf("LogLevel = %v, want %v", cfg.LogLevel, slog.LevelInfo)
			}
			if cfg.ShopID != 0 {
				t.Errorf("ShopID = %d, want 0", cfg.ShopID)
			}
			if cfg.ShopGroupID != 0 {
				t.Errorf("ShopGroupID = %d, want 0", cfg.ShopGroupID)
			}
			if cfg.AllShops {
				t.Errorf("AllShops = true, want false")
			}
			if cfg.Transport != DefaultTransport {
				t.Errorf("Transport = %q, want %q", cfg.Transport, DefaultTransport)
			}
			if cfg.HTTPAddr != DefaultHTTPAddr {
				t.Errorf("HTTPAddr = %q, want %q", cfg.HTTPAddr, DefaultHTTPAddr)
			}
			if cfg.HTTPPath != DefaultHTTPPath {
				t.Errorf("HTTPPath = %q, want %q", cfg.HTTPPath, DefaultHTTPPath)
			}
			if cfg.HTTPAuthToken != "" {
				t.Errorf("HTTPAuthToken = %q, want empty", cfg.HTTPAuthToken)
			}
			if cfg.HTTPStateless {
				t.Errorf("HTTPStateless = true, want false")
			}
			if !reflect.DeepEqual(cfg.Scopes, DefaultScopes) {
				t.Errorf("Scopes = %v, want %v", cfg.Scopes, DefaultScopes)
			}
			if !reflect.DeepEqual(cfg.Toolsets, AllToolsets) {
				t.Errorf("Toolsets = %v, want %v", cfg.Toolsets, AllToolsets)
			}
		})
	}
}

func TestLoadFromLookup_ReadOnlyDefaultScopes(t *testing.T) {
	t.Parallel()

	cfg, err := LoadFromLookup(mapLookup(map[string]string{
		"PRESTASHOP_BASE_URL":      "https://shop.example.com",
		"PRESTASHOP_CLIENT_ID":     "cid",
		"PRESTASHOP_CLIENT_SECRET": "csecret",
		"PRESTASHOP_READ_ONLY":     "true",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.ReadOnly {
		t.Fatalf("ReadOnly = false, want true")
	}
	if !reflect.DeepEqual(cfg.Scopes, DefaultReadOnlyScopes) {
		t.Errorf("Scopes = %v, want %v", cfg.Scopes, DefaultReadOnlyScopes)
	}
}

func TestLoadFromLookup_CustomOptions(t *testing.T) {
	t.Parallel()

	cfg, err := LoadFromLookup(mapLookup(map[string]string{
		"PRESTASHOP_BASE_URL":      "http://localhost:8080",
		"PRESTASHOP_CLIENT_ID":     "cid",
		"PRESTASHOP_CLIENT_SECRET": "csecret",
		"PRESTASHOP_SCOPES":        "product_read, category_read product_read",
		"PRESTASHOP_TIMEOUT":       "45s",
		"PRESTASHOP_INSECURE_TLS":  "true",
		"LOG_LEVEL":                "DEBUG",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantScopes := []string{"product_read", "category_read"}
	if !reflect.DeepEqual(cfg.Scopes, wantScopes) {
		t.Errorf("Scopes = %v, want %v", cfg.Scopes, wantScopes)
	}
	if cfg.Timeout != 45*time.Second {
		t.Errorf("Timeout = %v, want 45s", cfg.Timeout)
	}
	if !cfg.InsecureTLS {
		t.Errorf("InsecureTLS = false, want true")
	}
	if cfg.LogLevel != slog.LevelDebug {
		t.Errorf("LogLevel = %v, want debug", cfg.LogLevel)
	}
}

func TestLoadFromLookup_DryRunAndTransportOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		extraEnv      map[string]string
		wantDryRun    bool
		wantTransport string
		wantHTTPAddr  string
		wantHTTPPath  string
		wantAuthToken string
		wantStateless bool
	}{
		{
			name:          "explicit stdio uppercase with dry run",
			extraEnv:      map[string]string{"MCP_TRANSPORT": "  STDIO ", "PRESTASHOP_DRY_RUN": "true"},
			wantDryRun:    true,
			wantTransport: TransportStdio,
			wantHTTPAddr:  DefaultHTTPAddr,
			wantHTTPPath:  DefaultHTTPPath,
		},
		{
			name: "http transport with custom addr, normalized path, token, stateless",
			extraEnv: map[string]string{
				"MCP_TRANSPORT":       "HTTP",
				"MCP_HTTP_ADDR":       "0.0.0.0:9090",
				"MCP_HTTP_PATH":       "api/mcp",
				"MCP_HTTP_AUTH_TOKEN": "  secret-token-123  ",
				"MCP_HTTP_STATELESS":  "true",
			},
			wantDryRun:    false,
			wantTransport: TransportHTTP,
			wantHTTPAddr:  "0.0.0.0:9090",
			wantHTTPPath:  "/api/mcp",
			wantAuthToken: "secret-token-123",
			wantStateless: true,
		},
		{
			name: "http path already has leading slash",
			extraEnv: map[string]string{
				"MCP_TRANSPORT": "http",
				"MCP_HTTP_PATH": " /custom-mcp ",
			},
			wantTransport: TransportHTTP,
			wantHTTPAddr:  DefaultHTTPAddr,
			wantHTTPPath:  "/custom-mcp",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "cid",
				"PRESTASHOP_CLIENT_SECRET": "csecret",
			}
			for k, v := range tc.extraEnv {
				env[k] = v
			}

			cfg, err := LoadFromLookup(mapLookup(env))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.DryRun != tc.wantDryRun {
				t.Errorf("DryRun = %v, want %v", cfg.DryRun, tc.wantDryRun)
			}
			if cfg.Transport != tc.wantTransport {
				t.Errorf("Transport = %q, want %q", cfg.Transport, tc.wantTransport)
			}
			if cfg.HTTPAddr != tc.wantHTTPAddr {
				t.Errorf("HTTPAddr = %q, want %q", cfg.HTTPAddr, tc.wantHTTPAddr)
			}
			if cfg.HTTPPath != tc.wantHTTPPath {
				t.Errorf("HTTPPath = %q, want %q", cfg.HTTPPath, tc.wantHTTPPath)
			}
			if cfg.HTTPAuthToken != tc.wantAuthToken {
				t.Errorf("HTTPAuthToken = %q, want %q", cfg.HTTPAuthToken, tc.wantAuthToken)
			}
			if cfg.HTTPStateless != tc.wantStateless {
				t.Errorf("HTTPStateless = %v, want %v", cfg.HTTPStateless, tc.wantStateless)
			}
		})
	}
}

func TestLoadFromLookup_MultishopOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		extraEnv        map[string]string
		wantShopID      int
		wantShopGroupID int
		wantAllShops    bool
	}{
		{
			name:       "shop id",
			extraEnv:   map[string]string{"PRESTASHOP_SHOP_ID": "2"},
			wantShopID: 2,
		},
		{
			name:            "shop group id",
			extraEnv:        map[string]string{"PRESTASHOP_SHOP_GROUP_ID": "3"},
			wantShopGroupID: 3,
		},
		{
			name:         "all shops enabled",
			extraEnv:     map[string]string{"PRESTASHOP_ALL_SHOPS": "true"},
			wantAllShops: true,
		},
		{
			name:     "all shops explicitly false with shop id",
			extraEnv: map[string]string{"PRESTASHOP_SHOP_ID": "1", "PRESTASHOP_ALL_SHOPS": "false"},
			wantShopID: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "cid",
				"PRESTASHOP_CLIENT_SECRET": "csecret",
			}
			for k, v := range tc.extraEnv {
				env[k] = v
			}

			cfg, err := LoadFromLookup(mapLookup(env))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.ShopID != tc.wantShopID {
				t.Errorf("ShopID = %d, want %d", cfg.ShopID, tc.wantShopID)
			}
			if cfg.ShopGroupID != tc.wantShopGroupID {
				t.Errorf("ShopGroupID = %d, want %d", cfg.ShopGroupID, tc.wantShopGroupID)
			}
			if cfg.AllShops != tc.wantAllShops {
				t.Errorf("AllShops = %v, want %v", cfg.AllShops, tc.wantAllShops)
			}
		})
	}
}

func TestLoadFromLookup_ValidationErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{
			name:    "missing base url",
			env:     map[string]string{"PRESTASHOP_CLIENT_ID": "a", "PRESTASHOP_CLIENT_SECRET": "b"},
			wantErr: "PRESTASHOP_BASE_URL",
		},
		{
			name:    "invalid scheme",
			env:     map[string]string{"PRESTASHOP_BASE_URL": "ftp://shop.example.com", "PRESTASHOP_CLIENT_ID": "a", "PRESTASHOP_CLIENT_SECRET": "b"},
			wantErr: "scheme",
		},
		{
			name:    "missing client id",
			env:     map[string]string{"PRESTASHOP_BASE_URL": "https://shop.example.com", "PRESTASHOP_CLIENT_SECRET": "b"},
			wantErr: "PRESTASHOP_CLIENT_ID",
		},
		{
			name:    "missing client secret",
			env:     map[string]string{"PRESTASHOP_BASE_URL": "https://shop.example.com", "PRESTASHOP_CLIENT_ID": "a"},
			wantErr: "PRESTASHOP_CLIENT_SECRET",
		},
		{
			name: "invalid timeout format",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"PRESTASHOP_TIMEOUT":       "not-a-duration",
			},
			wantErr: "PRESTASHOP_TIMEOUT",
		},
		{
			name: "non-positive timeout",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"PRESTASHOP_TIMEOUT":       "0s",
			},
			wantErr: "greater than zero",
		},
		{
			name: "invalid read only bool",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"PRESTASHOP_READ_ONLY":     "nope",
			},
			wantErr: "PRESTASHOP_READ_ONLY",
		},
		{
			name: "invalid dry run bool",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"PRESTASHOP_DRY_RUN":       "sometimes",
			},
			wantErr: "PRESTASHOP_DRY_RUN",
		},
		{
			name: "invalid transport",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"MCP_TRANSPORT":            "sse",
			},
			wantErr: "MCP_TRANSPORT",
		},
		{
			name: "invalid http stateless bool",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"MCP_HTTP_STATELESS":       "invalid",
			},
			wantErr: "MCP_HTTP_STATELESS",
		},
		{
			name: "invalid log level",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"LOG_LEVEL":                "verbose",
			},
			wantErr: "LOG_LEVEL",
		},
		{
			name: "non-numeric shop id",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"PRESTASHOP_SHOP_ID":       "abc",
			},
			wantErr: "PRESTASHOP_SHOP_ID",
		},
		{
			name: "zero shop id",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"PRESTASHOP_SHOP_ID":       "0",
			},
			wantErr: "PRESTASHOP_SHOP_ID must be greater than zero",
		},
		{
			name: "negative shop group id",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"PRESTASHOP_SHOP_GROUP_ID": "-1",
			},
			wantErr: "PRESTASHOP_SHOP_GROUP_ID must be greater than zero",
		},
		{
			name: "invalid all shops bool",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"PRESTASHOP_ALL_SHOPS":     "yes-please",
			},
			wantErr: "PRESTASHOP_ALL_SHOPS",
		},
		{
			name: "conflicting shop id and shop group id",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"PRESTASHOP_SHOP_ID":       "1",
				"PRESTASHOP_SHOP_GROUP_ID": "2",
			},
			wantErr: "at most one of PRESTASHOP_SHOP_ID, PRESTASHOP_SHOP_GROUP_ID, or PRESTASHOP_ALL_SHOPS",
		},
		{
			name: "conflicting shop id and all shops",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"PRESTASHOP_SHOP_ID":       "1",
				"PRESTASHOP_ALL_SHOPS":     "true",
			},
			wantErr: "at most one of PRESTASHOP_SHOP_ID, PRESTASHOP_SHOP_GROUP_ID, or PRESTASHOP_ALL_SHOPS",
		},
		{
			name: "conflicting shop group id and all shops",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"PRESTASHOP_SHOP_GROUP_ID": "2",
				"PRESTASHOP_ALL_SHOPS":     "true",
			},
			wantErr: "at most one of PRESTASHOP_SHOP_ID, PRESTASHOP_SHOP_GROUP_ID, or PRESTASHOP_ALL_SHOPS",
		},
		{
			name: "all three multishop options set",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"PRESTASHOP_SHOP_ID":       "1",
				"PRESTASHOP_SHOP_GROUP_ID": "2",
				"PRESTASHOP_ALL_SHOPS":     "true",
			},
			wantErr: "at most one of PRESTASHOP_SHOP_ID, PRESTASHOP_SHOP_GROUP_ID, or PRESTASHOP_ALL_SHOPS",
		},
		{
			name: "invalid toolset name",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"PRESTASHOP_TOOLSETS":      "catalog,inventory",
			},
			wantErr: "invalid PRESTASHOP_TOOLSETS value \"inventory\": valid toolsets are catalog, customers, orders, all",
		},
		{
			name: "invalid toolset combined with all",
			env: map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "a",
				"PRESTASHOP_CLIENT_SECRET": "b",
				"PRESTASHOP_TOOLSETS":      "all,shipping",
			},
			wantErr: "invalid PRESTASHOP_TOOLSETS value \"shipping\"",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := LoadFromLookup(mapLookup(tc.env))
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error = %q, want substring %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestLoadFromLookup_ToolsetsAndDerivedScopes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		extraEnv     map[string]string
		wantToolsets []string
		wantScopes   []string
	}{
		{
			name:         "default empty toolsets enables all with full scopes",
			extraEnv:     map[string]string{},
			wantToolsets: []string{ToolsetCatalog, ToolsetCustomers, ToolsetOrders},
			wantScopes:   DefaultScopes,
		},
		{
			name:         "explicit all enables all with full scopes",
			extraEnv:     map[string]string{"PRESTASHOP_TOOLSETS": "all"},
			wantToolsets: []string{ToolsetCatalog, ToolsetCustomers, ToolsetOrders},
			wantScopes:   DefaultScopes,
		},
		{
			name:         "explicit ALL with mixed casing and extra items",
			extraEnv:     map[string]string{"PRESTASHOP_TOOLSETS": "  Catalog, ALL "},
			wantToolsets: []string{ToolsetCatalog, ToolsetCustomers, ToolsetOrders},
			wantScopes:   DefaultScopes,
		},
		{
			name:         "single catalog toolset derives catalog read/write scopes",
			extraEnv:     map[string]string{"PRESTASHOP_TOOLSETS": "catalog"},
			wantToolsets: []string{ToolsetCatalog},
			wantScopes:   []string{"product_read", "product_write", "category_read", "category_write"},
		},
		{
			name: "single catalog toolset in read-only mode derives catalog read scopes",
			extraEnv: map[string]string{
				"PRESTASHOP_TOOLSETS":  "catalog",
				"PRESTASHOP_READ_ONLY": "true",
			},
			wantToolsets: []string{ToolsetCatalog},
			wantScopes:   []string{"product_read", "category_read"},
		},
		{
			name:         "single customers toolset derives customer read/write scopes",
			extraEnv:     map[string]string{"PRESTASHOP_TOOLSETS": "customers"},
			wantToolsets: []string{ToolsetCustomers},
			wantScopes:   []string{"customer_read", "customer_write"},
		},
		{
			name: "single customers toolset in read-only mode derives customer read scope",
			extraEnv: map[string]string{
				"PRESTASHOP_TOOLSETS":  "customers",
				"PRESTASHOP_READ_ONLY": "true",
			},
			wantToolsets: []string{ToolsetCustomers},
			wantScopes:   []string{"customer_read"},
		},
		{
			name:         "single orders toolset derives order read/write scopes",
			extraEnv:     map[string]string{"PRESTASHOP_TOOLSETS": "orders"},
			wantToolsets: []string{ToolsetOrders},
			wantScopes:   []string{"order_state_read", "order_return_read", "order_return_write", "order_message_read"},
		},
		{
			name: "single orders toolset in read-only mode derives order read scopes",
			extraEnv: map[string]string{
				"PRESTASHOP_TOOLSETS":  "orders",
				"PRESTASHOP_READ_ONLY": "true",
			},
			wantToolsets: []string{ToolsetOrders},
			wantScopes:   []string{"order_state_read", "order_return_read", "order_message_read"},
		},
		{
			name:         "multiple toolsets with mixed separators, duplicates, and casing normalize to canonical order",
			extraEnv:     map[string]string{"PRESTASHOP_TOOLSETS": " ORDERS,  Customers  orders,CUSTOMERS "},
			wantToolsets: []string{ToolsetCustomers, ToolsetOrders},
			wantScopes:   []string{"customer_read", "customer_write", "order_state_read", "order_return_read", "order_return_write", "order_message_read"},
		},
		{
			name: "explicit PRESTASHOP_SCOPES overrides toolset-derived defaults",
			extraEnv: map[string]string{
				"PRESTASHOP_TOOLSETS":  "catalog",
				"PRESTASHOP_READ_ONLY": "true",
				"PRESTASHOP_SCOPES":    "product_read, customer_read",
			},
			wantToolsets: []string{ToolsetCatalog},
			wantScopes:   []string{"product_read", "customer_read"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := map[string]string{
				"PRESTASHOP_BASE_URL":      "https://shop.example.com",
				"PRESTASHOP_CLIENT_ID":     "cid",
				"PRESTASHOP_CLIENT_SECRET": "csecret",
			}
			for k, v := range tc.extraEnv {
				env[k] = v
			}

			cfg, err := LoadFromLookup(mapLookup(env))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(cfg.Toolsets, tc.wantToolsets) {
				t.Errorf("Toolsets = %v, want %v", cfg.Toolsets, tc.wantToolsets)
			}
			if !reflect.DeepEqual(cfg.Scopes, tc.wantScopes) {
				t.Errorf("Scopes = %v, want %v", cfg.Scopes, tc.wantScopes)
			}
		})
	}
}

func TestConfig_HasToolset(t *testing.T) {
	t.Parallel()

	cfg := Config{Toolsets: []string{ToolsetCatalog, ToolsetOrders}}

	if !cfg.HasToolset(ToolsetCatalog) {
		t.Errorf("HasToolset(catalog) = false, want true")
	}
	if !cfg.HasToolset("  ORDERS ") {
		t.Errorf("HasToolset(ORDERS) = false, want true")
	}
	if cfg.HasToolset(ToolsetCustomers) {
		t.Errorf("HasToolset(customers) = true, want false")
	}
	if cfg.HasToolset("unknown") {
		t.Errorf("HasToolset(unknown) = true, want false")
	}
}
