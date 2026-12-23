package domain

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Domain sentinel errors returned across ports, services, and adapters.
var (
	ErrNotFound     = errors.New("resource not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrValidation   = errors.New("validation error")
	ErrConflict     = errors.New("resource conflict")
	ErrReadOnlyMode = errors.New("write operation is disabled in read-only mode")
)

// APIError represents an error returned by the PrestaShop 9 Admin API.
type APIError struct {
	StatusCode int
	Method     string
	Endpoint   string
	Message    string
	Body       string
	Err        error
}

// Error returns a structured, human-readable error message.
func (e *APIError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "prestashop api %s %s failed with status %d", e.Method, e.Endpoint, e.StatusCode)
	if e.Message != "" {
		fmt.Fprintf(&b, ": %s", e.Message)
	} else if e.Body != "" {
		fmt.Fprintf(&b, ": %s", e.Body)
	}
	return b.String()
}

// Unwrap exposes the underlying sentinel error for errors.Is matching.
func (e *APIError) Unwrap() error {
	return e.Err
}

// Decimal represents a numeric value that PrestaShop 9 may serialize either as a JSON number
// or as a quoted decimal string (PrestaShop DecimalNumber).
type Decimal float64

// UnmarshalJSON parses a JSON number, numeric string, empty string, or null into a Decimal.
func (d *Decimal) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*d = 0
		return nil
	}

	if trimmed[0] == '"' {
		var raw string
		if err := json.Unmarshal(trimmed, &raw); err != nil {
			return fmt.Errorf("decode decimal string: %w", err)
		}
		raw = strings.TrimSpace(raw)
		if raw == "" {
			*d = 0
			return nil
		}
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return fmt.Errorf("parse decimal string %q: %w", raw, err)
		}
		*d = Decimal(v)
		return nil
	}

	var v float64
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return fmt.Errorf("decode decimal number: %w", err)
	}
	*d = Decimal(v)
	return nil
}

// MarshalJSON encodes Decimal as a standard JSON number.
func (d Decimal) MarshalJSON() ([]byte, error) {
	return json.Marshal(float64(d))
}

// Float64 returns the underlying float64 value.
func (d Decimal) Float64() float64 {
	return float64(d)
}

// ListParams holds pagination, sorting, and filtering options for PrestaShop 9 PaginatedList endpoints.
type ListParams struct {
	Limit     *int
	Offset    *int
	OrderBy   string
	SortOrder string
	Filters   map[string]string
}

// Validate checks pagination and sorting parameters before sending them to an adapter.
func (p ListParams) Validate() error {
	if p.Limit != nil && *p.Limit <= 0 {
		return fmt.Errorf("%w: limit must be greater than zero", ErrValidation)
	}
	if p.Offset != nil && *p.Offset < 0 {
		return fmt.Errorf("%w: offset must be zero or greater", ErrValidation)
	}
	if p.SortOrder != "" {
		lower := strings.ToLower(strings.TrimSpace(p.SortOrder))
		if lower != "asc" && lower != "desc" {
			return fmt.Errorf("%w: sortOrder must be 'asc' or 'desc'", ErrValidation)
		}
	}
	return nil
}

// FlexibleMap decodes a JSON object, an empty JSON array ([]), or null into a map.
// This handles PHP/Symfony serializers that emit empty associative arrays as [].
type FlexibleMap map[string]any

// UnmarshalJSON parses null, an empty JSON array [], or a JSON object into a FlexibleMap.
func (m *FlexibleMap) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*m = nil
		return nil
	}

	if trimmed[0] == '[' {
		var arr []any
		if err := json.Unmarshal(trimmed, &arr); err != nil {
			return fmt.Errorf("decode flexible map array: %w", err)
		}
		if len(arr) != 0 {
			return fmt.Errorf("decode flexible map: expected JSON object or empty array, got array of length %d", len(arr))
		}
		*m = FlexibleMap{}
		return nil
	}

	var obj map[string]any
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return fmt.Errorf("decode flexible map: %w", err)
	}
	*m = FlexibleMap(obj)
	return nil
}

// PaginatedResponse mirrors the PrestaShop 9 PaginatedList response envelope.
type PaginatedResponse[T any] struct {
	TotalItems int         `json:"totalItems"`
	OrderBy    string      `json:"orderBy,omitempty"`
	SortOrder  string      `json:"sortOrder,omitempty"`
	Limit      int         `json:"limit"`
	Filters    FlexibleMap `json:"filters,omitempty"`
	Items      []T         `json:"items"`
}

// ShopContext specifies a PrestaShop 9 multishop context override for an Admin API call.
type ShopContext struct {
	ShopID      int  `json:"shopId,omitempty"`
	ShopGroupID int  `json:"shopGroupId,omitempty"`
	AllShops    bool `json:"allShops,omitempty"`
}

// IsZero reports whether no multishop context override is configured.
func (s ShopContext) IsZero() bool {
	return s.ShopID == 0 && s.ShopGroupID == 0 && !s.AllShops
}

// Validate checks that shop IDs are non-negative and at most one multishop selector is set.
func (s ShopContext) Validate() error {
	if s.ShopID < 0 {
		return fmt.Errorf("%w: shopId must be zero or greater", ErrValidation)
	}
	if s.ShopGroupID < 0 {
		return fmt.Errorf("%w: shopGroupId must be zero or greater", ErrValidation)
	}

	selected := 0
	if s.ShopID > 0 {
		selected++
	}
	if s.ShopGroupID > 0 {
		selected++
	}
	if s.AllShops {
		selected++
	}
	if selected > 1 {
		return fmt.Errorf("%w: shopId, shopGroupId, and allShops are mutually exclusive", ErrValidation)
	}
	return nil
}

type shopContextKey struct{}

// WithShopContext returns a derived context carrying the specified PrestaShop multishop override.
func WithShopContext(ctx context.Context, sc ShopContext) context.Context {
	return context.WithValue(ctx, shopContextKey{}, sc)
}

// ShopContextFrom extracts a PrestaShop multishop override from ctx, if present.
func ShopContextFrom(ctx context.Context) (ShopContext, bool) {
	if ctx == nil {
		return ShopContext{}, false
	}
	sc, ok := ctx.Value(shopContextKey{}).(ShopContext)
	return sc, ok
}
