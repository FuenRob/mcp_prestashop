package prestashop

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"mcp-prestashop/internal/domain"
)

const (
	tokenEndpointPath = "/admin-api/access_token"
	tokenExpiryBuffer = 30 * time.Second
	maxErrorBodyBytes = 64 * 1024
)

type tokenResponse struct {
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	AccessToken string `json:"access_token"`
}

// TokenProvider manages OAuth2 client_credentials access tokens for the PrestaShop 9 Admin API.
// It is safe for concurrent use by multiple goroutines.
type TokenProvider struct {
	mu           sync.Mutex
	tokenURL     string
	clientID     string
	clientSecret string
	scopes       []string
	httpClient   *http.Client
	now          func() time.Time

	accessToken string
	expiresAt   time.Time
}

// NewTokenProvider constructs a thread-safe OAuth2 token provider.
func NewTokenProvider(baseURL, clientID, clientSecret string, scopes []string, httpClient *http.Client) *TokenProvider {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	return &TokenProvider{
		tokenURL:     strings.TrimRight(baseURL, "/") + tokenEndpointPath,
		clientID:     clientID,
		clientSecret: clientSecret,
		scopes:       append([]string(nil), scopes...),
		httpClient:   httpClient,
		now:          time.Now,
	}
}

// Token returns a valid Bearer access token, requesting a fresh one when absent or near expiration.
func (p *TokenProvider) Token(ctx context.Context) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.accessToken != "" && p.now().Before(p.expiresAt.Add(-tokenExpiryBuffer)) {
		return p.accessToken, nil
	}

	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", p.clientID)
	form.Set("client_secret", p.clientSecret)
	for _, scope := range p.scopes {
		form.Add("scope[]", scope)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("create token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request access token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	if err != nil {
		return "", fmt.Errorf("read access token response: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return "", mapHTTPError(http.MethodPost, tokenEndpointPath, resp.StatusCode, body)
	}

	var parsed tokenResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("decode access token response: %w", err)
	}
	if strings.TrimSpace(parsed.AccessToken) == "" {
		return "", fmt.Errorf("access token response did not contain an access_token")
	}

	ttl := time.Duration(parsed.ExpiresIn) * time.Second
	if ttl <= 0 {
		ttl = time.Hour
	}

	p.accessToken = parsed.AccessToken
	p.expiresAt = p.now().Add(ttl)

	return p.accessToken, nil
}

// Invalidate clears the cached access token so the next request fetches a new one.
func (p *TokenProvider) Invalidate() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.accessToken = ""
	p.expiresAt = time.Time{}
}

func mapHTTPError(method, endpoint string, statusCode int, body []byte) error {
	var sentinel error
	switch statusCode {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		sentinel = domain.ErrValidation
	case http.StatusUnauthorized:
		sentinel = domain.ErrUnauthorized
	case http.StatusForbidden:
		sentinel = domain.ErrForbidden
	case http.StatusNotFound:
		sentinel = domain.ErrNotFound
	case http.StatusConflict:
		sentinel = domain.ErrConflict
	}

	rawBody := strings.TrimSpace(string(body))
	return &domain.APIError{
		StatusCode: statusCode,
		Method:     method,
		Endpoint:   endpoint,
		Message:    extractErrorMessage(body),
		Body:       rawBody,
		Err:        sentinel,
	}
}

func extractErrorMessage(body []byte) string {
	if len(body) == 0 {
		return ""
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return ""
	}

	for _, key := range []string{"error_description", "detail", "message", "title", "error"} {
		if val, ok := payload[key]; ok {
			if s, ok := val.(string); ok && strings.TrimSpace(s) != "" {
				msg := strings.TrimSpace(s)
				if hint, ok := payload["hint"].(string); ok && strings.TrimSpace(hint) != "" {
					return fmt.Sprintf("%s (%s)", msg, strings.TrimSpace(hint))
				}
				return msg
			}
		}
	}

	if violations, ok := payload["violations"].([]any); ok && len(violations) > 0 {
		parts := make([]string, 0, len(violations))
		for _, item := range violations {
			vMap, ok := item.(map[string]any)
			if !ok {
				continue
			}
			prop, _ := vMap["propertyPath"].(string)
			msg, _ := vMap["title"].(string)
			if msg == "" {
				msg, _ = vMap["message"].(string)
			}
			if prop != "" && msg != "" {
				parts = append(parts, fmt.Sprintf("%s: %s", prop, msg))
			} else if msg != "" {
				parts = append(parts, msg)
			}
		}
		if len(parts) > 0 {
			return strings.Join(parts, "; ")
		}
	}

	return ""
}
