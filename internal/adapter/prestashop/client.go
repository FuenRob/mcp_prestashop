package prestashop

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"mcp-prestashop/internal/config"
	"mcp-prestashop/internal/domain"
)

const (
	adminAPIPrefix       = "/admin-api"
	maxResponseBodyBytes = 10 * 1024 * 1024 // 10 MiB
)

// Client is the base HTTP client for the PrestaShop 9 Admin API.
type Client struct {
	apiBaseURL  string
	httpClient  *http.Client
	tokens      *TokenProvider
	logger      *slog.Logger
	shopID      int
	shopGroupID int
	allShops    bool
}

// NewClient initializes a PrestaShop 9 Admin API client with OAuth2 token management.
func NewClient(cfg config.Config, logger *slog.Logger) *Client {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	if cfg.InsecureTLS {
		transport.TLSClientConfig = &tls.Config{
			InsecureSkipVerify: true, //nolint:gosec // Explicitly opt-in for local dev stores with self-signed certs.
		}
	}

	httpClient := &http.Client{
		Timeout:   cfg.Timeout,
		Transport: transport,
	}

	baseURL := strings.TrimRight(cfg.BaseURL, "/")
	tokens := NewTokenProvider(baseURL, cfg.ClientID, cfg.ClientSecret, cfg.Scopes, httpClient)

	return &Client{
		apiBaseURL:  baseURL + adminAPIPrefix,
		httpClient:  httpClient,
		tokens:      tokens,
		logger:      logger,
		shopID:      cfg.ShopID,
		shopGroupID: cfg.ShopGroupID,
		allShops:    cfg.AllShops,
	}
}

// doJSON performs an authenticated JSON request against the PrestaShop 9 Admin API.
// On a 401 Unauthorized response, it invalidates the cached token and retries once.
func (c *Client) doJSON(ctx context.Context, method, path string, query url.Values, reqBody any, respOut any) error {
	var encodedBody []byte
	if reqBody != nil {
		var err error
		encodedBody, err = json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("marshal request body for %s %s: %w", method, path, err)
		}
	}

	endpoint := path
	if !strings.HasPrefix(endpoint, "/") {
		endpoint = "/" + endpoint
	}
	fullURL := c.apiBaseURL + endpoint
	effectiveQuery := c.withShopContext(ctx, query)
	if len(effectiveQuery) > 0 {
		fullURL += "?" + effectiveQuery.Encode()
	}

	for attempt := 0; attempt < 2; attempt++ {
		token, err := c.tokens.Token(ctx)
		if err != nil {
			return err
		}

		var bodyReader io.Reader
		if encodedBody != nil {
			bodyReader = bytes.NewReader(encodedBody)
		}

		req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
		if err != nil {
			return fmt.Errorf("create request %s %s: %w", method, endpoint, err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/json")
		if encodedBody != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		c.logger.DebugContext(ctx, "prestashop api request", "method", method, "endpoint", endpoint, "attempt", attempt+1)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("execute %s %s: %w", method, endpoint, err)
		}

		respBytes, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
		resp.Body.Close()
		if readErr != nil {
			return fmt.Errorf("read response for %s %s: %w", method, endpoint, readErr)
		}

		if resp.StatusCode == http.StatusUnauthorized && attempt == 0 {
			c.logger.WarnContext(ctx, "prestashop api returned 401, refreshing access token and retrying", "method", method, "endpoint", endpoint)
			c.tokens.Invalidate()
			continue
		}

		if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
			return mapHTTPError(method, endpoint, resp.StatusCode, respBytes)
		}

		if respOut != nil && resp.StatusCode != http.StatusNoContent && len(bytes.TrimSpace(respBytes)) > 0 {
			if err := json.Unmarshal(respBytes, respOut); err != nil {
				return fmt.Errorf("decode response for %s %s: %w", method, endpoint, err)
			}
		}

		return nil
	}

	return domain.ErrUnauthorized
}

func (c *Client) withShopContext(ctx context.Context, query url.Values) url.Values {
	if query.Has("shopId") || query.Has("shopGroupId") || query.Has("shopIds") || query.Has("allShops") {
		return query
	}

	var shopID, shopGroupID int
	var allShops bool

	if sc, ok := domain.ShopContextFrom(ctx); ok && !sc.IsZero() {
		shopID = sc.ShopID
		shopGroupID = sc.ShopGroupID
		allShops = sc.AllShops
	} else {
		shopID = c.shopID
		shopGroupID = c.shopGroupID
		allShops = c.allShops
	}

	if shopID <= 0 && shopGroupID <= 0 && !allShops {
		return query
	}

	merged := make(url.Values, len(query)+1)
	for k, vals := range query {
		merged[k] = append([]string(nil), vals...)
	}

	switch {
	case shopID > 0:
		merged.Set("shopId", strconv.Itoa(shopID))
	case shopGroupID > 0:
		merged.Set("shopGroupId", strconv.Itoa(shopGroupID))
	case allShops:
		merged.Set("allShops", "1")
	}

	return merged
}

func buildListQuery(params domain.ListParams) url.Values {
	q := url.Values{}
	if params.Limit != nil {
		q.Set("limit", strconv.Itoa(*params.Limit))
	}
	if params.Offset != nil {
		q.Set("offset", strconv.Itoa(*params.Offset))
	}
	if strings.TrimSpace(params.OrderBy) != "" {
		q.Set("orderBy", strings.TrimSpace(params.OrderBy))
	}
	if strings.TrimSpace(params.SortOrder) != "" {
		q.Set("sortOrder", strings.ToLower(strings.TrimSpace(params.SortOrder)))
	}
	for k, v := range params.Filters {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		q.Set(fmt.Sprintf("filters[%s]", key), v)
	}
	return q
}
