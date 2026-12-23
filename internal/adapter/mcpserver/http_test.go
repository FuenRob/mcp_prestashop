package mcpserver_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-prestashop/internal/adapter/mcpserver"
	"mcp-prestashop/internal/domain/catalog"
	"mcp-prestashop/internal/domain/customer"
	"mcp-prestashop/internal/domain/order"
)

type bearerRoundTripper struct {
	base  http.RoundTripper
	token string
}

func (b *bearerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	cloned := req.Clone(req.Context())
	if b.token != "" {
		cloned.Header.Set("Authorization", "Bearer "+b.token)
	}
	return b.base.RoundTrip(cloned)
}

func newTestHTTPServer(t *testing.T, opts mcpserver.Options, httpOpts mcpserver.HTTPOptions) (*httptest.Server, *mockCatalogRepo) {
	t.Helper()

	catRepo := &mockCatalogRepo{}
	custRepo := &mockCustomerRepo{}
	ordRepo := &mockOrderRepo{}

	server := mcpserver.NewWithOptions(httpOpts.Version, mcpserver.Services{
		Catalog:  catalog.NewService(catRepo, catRepo, opts.ReadOnly),
		Customer: customer.NewService(custRepo, opts.ReadOnly),
		Order:    order.NewService(ordRepo, opts.ReadOnly),
	}, opts, nil)

	ts := httptest.NewServer(mcpserver.NewHTTPHandler(server, httpOpts))
	t.Cleanup(ts.Close)
	return ts, catRepo
}

func TestHTTPHealthz(t *testing.T) {
	t.Parallel()

	ts, _ := newTestHTTPServer(t, mcpserver.Options{}, mcpserver.HTTPOptions{
		Version:   "1.2.3",
		Path:      "/mcp",
		AuthToken: "secret-token",
	})

	// /healthz must remain accessible without Authorization even when AuthToken is set.
	resp, err := ts.Client().Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var body struct {
		Status  string `json:"status"`
		Version string `json:"version"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode /healthz JSON: %v", err)
	}
	if body.Status != "ok" || body.Version != "1.2.3" {
		t.Errorf("healthz body = %+v, want {Status:ok Version:1.2.3}", body)
	}
}

func TestHTTPBearerAuthMiddleware(t *testing.T) {
	t.Parallel()

	ts, _ := newTestHTTPServer(t, mcpserver.Options{}, mcpserver.HTTPOptions{
		Version:   "test",
		Path:      "/mcp",
		AuthToken: "super-secret-token",
		Stateless: true,
	})

	tests := []struct {
		name       string
		authHeader string
		wantStatus int
	}{
		{
			name:       "missing authorization header",
			authHeader: "",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "wrong bearer token",
			authHeader: "Bearer wrong-token",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "non-bearer scheme",
			authHeader: "Basic dXNlcjpwYXNz",
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{}`))
			if err != nil {
				t.Fatalf("NewRequest: %v", err)
			}
			req.Header.Set("Content-Type", "application/json")
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}

			resp, err := ts.Client().Do(req)
			if err != nil {
				t.Fatalf("Do: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.wantStatus)
			}
			if got := resp.Header.Get("WWW-Authenticate"); got != "Bearer" {
				t.Errorf("WWW-Authenticate = %q, want Bearer", got)
			}
			var errBody struct {
				Error string `json:"error"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
				t.Fatalf("decode error JSON: %v", err)
			}
			if errBody.Error != "unauthorized" {
				t.Errorf("error body = %q, want unauthorized", errBody.Error)
			}
		})
	}
}

func TestStreamableHTTPEndToEndWithAuth(t *testing.T) {
	t.Parallel()

	const token = "streamable-test-token"
	ts, catRepo := newTestHTTPServer(t, mcpserver.Options{}, mcpserver.HTTPOptions{
		Version:   "test",
		Path:      "/mcp",
		AuthToken: token,
		Stateless: false,
	})

	authedHTTPClient := &http.Client{
		Transport: &bearerRoundTripper{
			base:  ts.Client().Transport,
			token: token,
		},
	}

	client := mcp.NewClient(&mcp.Implementation{Name: "http-test-client", Version: "1.0.0"}, nil)
	transport := &mcp.StreamableClientTransport{
		Endpoint:   ts.URL + "/mcp",
		HTTPClient: authedHTTPClient,
	}

	ctx := context.Background()
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		t.Fatalf("client.Connect over Streamable HTTP: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })

	listRes, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(listRes.Tools) != 27 {
		t.Fatalf("tool count = %d, want 27", len(listRes.Tools))
	}

	// Call read tool over HTTP.
	readRes, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "list_products",
		Arguments: map[string]any{"limit": 5},
	})
	if err != nil || readRes.IsError {
		t.Fatalf("list_products failed: err=%v isError=%v text=%s", err, readRes.IsError, firstTextContent(t, readRes))
	}
	if !strings.Contains(firstTextContent(t, readRes), "Classic Mug") {
		t.Errorf("unexpected list_products output: %s", firstTextContent(t, readRes))
	}

	// Call destructive tool with dryRun=true over HTTP and verify zero writes.
	dryRes, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "delete_product",
		Arguments: map[string]any{"productId": 99, "dryRun": true},
	})
	if err != nil || dryRes.IsError {
		t.Fatalf("delete_product dry-run failed: err=%v isError=%v text=%s", err, dryRes.IsError, firstTextContent(t, dryRes))
	}
	var preview mcpserver.DryRunOutput
	if err := json.Unmarshal([]byte(firstTextContent(t, dryRes)), &preview); err != nil {
		t.Fatalf("unmarshal DryRunOutput: %v", err)
	}
	if !preview.DryRun || preview.Method != http.MethodDelete || preview.Path != "/products/99" {
		t.Errorf("unexpected DryRunOutput: %+v", preview)
	}
	if catRepo.writeCalls != 0 {
		t.Errorf("expected 0 repository writes, got %d", catRepo.writeCalls)
	}
}
