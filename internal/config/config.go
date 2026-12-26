package config

import (
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultTimeout is the default HTTP timeout for PrestaShop Admin API requests.
	DefaultTimeout = 30 * time.Second

	// TransportStdio runs the MCP server over standard input and output.
	TransportStdio = "stdio"
	// TransportHTTP runs the MCP server over Streamable HTTP.
	TransportHTTP = "http"

	// DefaultTransport is the default MCP transport mode.
	DefaultTransport = TransportStdio
	// DefaultHTTPAddr is the default listen address when MCP_TRANSPORT=http.
	DefaultHTTPAddr = "127.0.0.1:8090"
	// DefaultHTTPPath is the default Streamable HTTP endpoint path.
	DefaultHTTPPath = "/mcp"

	// ToolsetCatalog enables product and category MCP tools.
	ToolsetCatalog = "catalog"
	// ToolsetCustomers enables customer MCP tools.
	ToolsetCustomers = "customers"
	// ToolsetOrders enables customer orders, order states, returns, and messages MCP tools.
	ToolsetOrders = "orders"
	// ToolsetAll enables all supported domain toolsets.
	ToolsetAll = "all"
)

// AllToolsets lists all supported domain toolsets in canonical order.
var AllToolsets = []string{
	ToolsetCatalog,
	ToolsetCustomers,
	ToolsetOrders,
}

// DefaultScopes are requested when PRESTASHOP_SCOPES is unset and read-only mode is disabled.
var DefaultScopes = []string{
	"product_read",
	"product_write",
	"category_read",
	"category_write",
	"customer_read",
	"customer_write",
	"order_state_read",
	"order_return_read",
	"order_return_write",
	"order_message_read",
}

// DefaultReadOnlyScopes are requested when PRESTASHOP_SCOPES is unset and PRESTASHOP_READ_ONLY=true.
var DefaultReadOnlyScopes = []string{
	"product_read",
	"category_read",
	"customer_read",
	"order_state_read",
	"order_return_read",
	"order_message_read",
}

// Config holds the runtime configuration for the PrestaShop MCP server.
type Config struct {
	BaseURL       string
	ClientID      string
	ClientSecret  string
	Scopes        []string
	Toolsets      []string
	Timeout       time.Duration
	ReadOnly      bool
	DryRun        bool
	InsecureTLS   bool
	LogLevel      slog.Level
	ShopID        int
	ShopGroupID   int
	AllShops      bool
	Transport     string
	HTTPAddr      string
	HTTPPath      string
	HTTPAuthToken string
	HTTPStateless bool
}

// HasToolset reports whether the named toolset is enabled in the configuration.
func (c Config) HasToolset(name string) bool {
	target := strings.ToLower(strings.TrimSpace(name))
	for _, ts := range c.Toolsets {
		if strings.ToLower(strings.TrimSpace(ts)) == target {
			return true
		}
	}
	return false
}

// Load reads and validates configuration from process environment variables.
func Load() (Config, error) {
	return LoadFromLookup(os.LookupEnv)
}

// LoadFromLookup reads and validates configuration using a custom lookup function.
func LoadFromLookup(lookup func(string) (string, bool)) (Config, error) {
	rawBaseURL, ok := lookup("PRESTASHOP_BASE_URL")
	if !ok || strings.TrimSpace(rawBaseURL) == "" {
		return Config{}, fmt.Errorf("PRESTASHOP_BASE_URL is required")
	}

	baseURL, err := normalizeBaseURL(rawBaseURL)
	if err != nil {
		return Config{}, fmt.Errorf("invalid PRESTASHOP_BASE_URL: %w", err)
	}

	clientID, ok := lookup("PRESTASHOP_CLIENT_ID")
	clientID = strings.TrimSpace(clientID)
	if !ok || clientID == "" {
		return Config{}, fmt.Errorf("PRESTASHOP_CLIENT_ID is required")
	}

	clientSecret, ok := lookup("PRESTASHOP_CLIENT_SECRET")
	clientSecret = strings.TrimSpace(clientSecret)
	if !ok || clientSecret == "" {
		return Config{}, fmt.Errorf("PRESTASHOP_CLIENT_SECRET is required")
	}

	readOnly, err := parseOptionalBool(lookup, "PRESTASHOP_READ_ONLY", false)
	if err != nil {
		return Config{}, err
	}

	dryRun, err := parseOptionalBool(lookup, "PRESTASHOP_DRY_RUN", false)
	if err != nil {
		return Config{}, err
	}

	insecureTLS, err := parseOptionalBool(lookup, "PRESTASHOP_INSECURE_TLS", false)
	if err != nil {
		return Config{}, err
	}

	transport := DefaultTransport
	if rawTransport, exists := lookup("MCP_TRANSPORT"); exists && strings.TrimSpace(rawTransport) != "" {
		parsed, err := parseTransport(rawTransport)
		if err != nil {
			return Config{}, err
		}
		transport = parsed
	}

	httpAddr := DefaultHTTPAddr
	if rawAddr, exists := lookup("MCP_HTTP_ADDR"); exists && strings.TrimSpace(rawAddr) != "" {
		httpAddr = strings.TrimSpace(rawAddr)
	}

	httpPath := DefaultHTTPPath
	if rawPath, exists := lookup("MCP_HTTP_PATH"); exists && strings.TrimSpace(rawPath) != "" {
		httpPath = normalizeHTTPPath(rawPath)
	}

	httpAuthToken := ""
	if rawToken, exists := lookup("MCP_HTTP_AUTH_TOKEN"); exists {
		httpAuthToken = strings.TrimSpace(rawToken)
	}

	httpStateless, err := parseOptionalBool(lookup, "MCP_HTTP_STATELESS", false)
	if err != nil {
		return Config{}, err
	}

	shopID, err := parseOptionalPositiveInt(lookup, "PRESTASHOP_SHOP_ID")
	if err != nil {
		return Config{}, err
	}

	shopGroupID, err := parseOptionalPositiveInt(lookup, "PRESTASHOP_SHOP_GROUP_ID")
	if err != nil {
		return Config{}, err
	}

	allShops, err := parseOptionalBool(lookup, "PRESTASHOP_ALL_SHOPS", false)
	if err != nil {
		return Config{}, err
	}

	multishopCount := 0
	if shopID > 0 {
		multishopCount++
	}
	if shopGroupID > 0 {
		multishopCount++
	}
	if allShops {
		multishopCount++
	}
	if multishopCount > 1 {
		return Config{}, fmt.Errorf("at most one of PRESTASHOP_SHOP_ID, PRESTASHOP_SHOP_GROUP_ID, or PRESTASHOP_ALL_SHOPS may be set")
	}

	timeout := DefaultTimeout
	if rawTimeout, exists := lookup("PRESTASHOP_TIMEOUT"); exists && strings.TrimSpace(rawTimeout) != "" {
		parsed, err := time.ParseDuration(strings.TrimSpace(rawTimeout))
		if err != nil {
			return Config{}, fmt.Errorf("invalid PRESTASHOP_TIMEOUT %q: %w", rawTimeout, err)
		}
		if parsed <= 0 {
			return Config{}, fmt.Errorf("PRESTASHOP_TIMEOUT must be greater than zero")
		}
		timeout = parsed
	}

	logLevel := slog.LevelInfo
	if rawLevel, exists := lookup("LOG_LEVEL"); exists && strings.TrimSpace(rawLevel) != "" {
		parsed, err := parseLogLevel(rawLevel)
		if err != nil {
			return Config{}, err
		}
		logLevel = parsed
	}

	toolsets := append([]string(nil), AllToolsets...)
	if rawToolsets, exists := lookup("PRESTASHOP_TOOLSETS"); exists && strings.TrimSpace(rawToolsets) != "" {
		parsed, err := parseToolsets(rawToolsets)
		if err != nil {
			return Config{}, err
		}
		toolsets = parsed
	}

	var scopes []string
	if rawScopes, exists := lookup("PRESTASHOP_SCOPES"); exists && strings.TrimSpace(rawScopes) != "" {
		scopes = parseScopes(rawScopes)
	}
	if len(scopes) == 0 {
		scopes = DefaultScopesForToolsets(toolsets, readOnly)
	}

	return Config{
		BaseURL:       baseURL,
		ClientID:      clientID,
		ClientSecret:  clientSecret,
		Scopes:        scopes,
		Toolsets:      toolsets,
		Timeout:       timeout,
		ReadOnly:      readOnly,
		DryRun:        dryRun,
		InsecureTLS:   insecureTLS,
		LogLevel:      logLevel,
		ShopID:        shopID,
		ShopGroupID:   shopGroupID,
		AllShops:      allShops,
		Transport:     transport,
		HTTPAddr:      httpAddr,
		HTTPPath:      httpPath,
		HTTPAuthToken: httpAuthToken,
		HTTPStateless: httpStateless,
	}, nil
}

func normalizeBaseURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", err
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("scheme must be http or https")
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("host is required")
	}

	parsed.Path = strings.TrimRight(parsed.Path, "/")
	if strings.HasSuffix(strings.ToLower(parsed.Path), "/admin-api") {
		parsed.Path = parsed.Path[:len(parsed.Path)-len("/admin-api")]
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	parsed.RawQuery = ""
	parsed.Fragment = ""

	return strings.TrimRight(parsed.String(), "/"), nil
}

func parseOptionalBool(lookup func(string) (string, bool), key string, defaultVal bool) (bool, error) {
	raw, exists := lookup(key)
	if !exists || strings.TrimSpace(raw) == "" {
		return defaultVal, nil
	}
	val, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return false, fmt.Errorf("invalid %s %q: %w", key, raw, err)
	}
	return val, nil
}

func parseOptionalPositiveInt(lookup func(string) (string, bool), key string) (int, error) {
	raw, exists := lookup(key)
	if !exists || strings.TrimSpace(raw) == "" {
		return 0, nil
	}
	val, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: %w", key, raw, err)
	}
	if val <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", key)
	}
	return val, nil
}

func parseTransport(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case TransportStdio:
		return TransportStdio, nil
	case TransportHTTP:
		return TransportHTTP, nil
	default:
		return "", fmt.Errorf("invalid MCP_TRANSPORT %q: expected stdio or http", raw)
	}
}

func normalizeHTTPPath(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return DefaultHTTPPath
	}
	if !strings.HasPrefix(trimmed, "/") {
		return "/" + trimmed
	}
	return trimmed
}

func parseLogLevel(raw string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("invalid LOG_LEVEL %q: expected debug, info, warn, or error", raw)
	}
}

func parseScopes(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
	})
	seen := make(map[string]struct{}, len(parts))
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		s := strings.TrimSpace(p)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func parseToolsets(raw string) ([]string, error) {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
	})
	selected := make(map[string]bool, len(AllToolsets))
	hasAll := false
	tokenCount := 0

	for _, p := range parts {
		token := strings.ToLower(strings.TrimSpace(p))
		if token == "" {
			continue
		}
		tokenCount++
		switch token {
		case ToolsetAll:
			hasAll = true
		case ToolsetCatalog, ToolsetCustomers, ToolsetOrders:
			selected[token] = true
		default:
			return nil, fmt.Errorf("invalid PRESTASHOP_TOOLSETS value %q: valid toolsets are %s, %s, %s, %s",
				token, ToolsetCatalog, ToolsetCustomers, ToolsetOrders, ToolsetAll)
		}
	}

	if tokenCount == 0 || hasAll {
		return append([]string(nil), AllToolsets...), nil
	}

	out := make([]string, 0, len(selected))
	for _, ts := range AllToolsets {
		if selected[ts] {
			out = append(out, ts)
		}
	}
	return out, nil
}

// DefaultScopesForToolsets derives the least-privilege OAuth2 scopes for the given toolsets and read-only mode.
func DefaultScopesForToolsets(toolsets []string, readOnly bool) []string {
	enabled := make(map[string]bool, len(AllToolsets))
	if len(toolsets) == 0 {
		for _, ts := range AllToolsets {
			enabled[ts] = true
		}
	} else {
		for _, raw := range toolsets {
			ts := strings.ToLower(strings.TrimSpace(raw))
			if ts == ToolsetAll {
				for _, all := range AllToolsets {
					enabled[all] = true
				}
				break
			}
			enabled[ts] = true
		}
	}

	scopes := make([]string, 0, len(DefaultScopes))
	if enabled[ToolsetCatalog] {
		if readOnly {
			scopes = append(scopes, "product_read", "category_read")
		} else {
			scopes = append(scopes, "product_read", "product_write", "category_read", "category_write")
		}
	}
	if enabled[ToolsetCustomers] {
		if readOnly {
			scopes = append(scopes, "customer_read")
		} else {
			scopes = append(scopes, "customer_read", "customer_write")
		}
	}
	if enabled[ToolsetOrders] {
		if readOnly {
			scopes = append(scopes, "order_state_read", "order_return_read", "order_message_read")
		} else {
			scopes = append(scopes, "order_state_read", "order_return_read", "order_return_write", "order_message_read")
		}
	}
	return scopes
}
