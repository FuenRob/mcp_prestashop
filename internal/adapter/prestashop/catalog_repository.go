package prestashop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"mcp-prestashop/internal/domain"
	"mcp-prestashop/internal/domain/catalog"
)

// CatalogRepository implements catalog.ProductRepository and catalog.CategoryRepository
// against the PrestaShop 9 Admin API.
type CatalogRepository struct {
	client *Client
}

// NewCatalogRepository creates a new catalog repository adapter.
func NewCatalogRepository(client *Client) *CatalogRepository {
	return &CatalogRepository{client: client}
}

// isNoRouteFound reports whether err is a Symfony router 404 ("No route found"),
// distinguishing missing route paths on ps_apiresources v0.1.0 from domain 404s.
func isNoRouteFound(err error) bool {
	var apiErr *domain.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
		return false
	}
	return strings.Contains(strings.ToLower(apiErr.Message), "no route found") ||
		strings.Contains(strings.ToLower(apiErr.Body), "no route found")
}

func (r *CatalogRepository) doJSONWithFallback(ctx context.Context, method, primaryPath, fallbackPath string, query url.Values, reqBody any, respOut any) error {
	err := r.client.doJSON(ctx, method, primaryPath, query, reqBody, respOut)
	if err != nil && isNoRouteFound(err) {
		return r.client.doJSON(ctx, method, fallbackPath, query, reqBody, respOut)
	}
	return err
}

// ListProducts executes GET /products.
func (r *CatalogRepository) ListProducts(ctx context.Context, params domain.ListParams) (domain.PaginatedResponse[catalog.ProductSummary], error) {
	var resp domain.PaginatedResponse[catalog.ProductSummary]
	if err := r.client.doJSON(ctx, http.MethodGet, "/products", buildListQuery(params), nil, &resp); err != nil {
		return domain.PaginatedResponse[catalog.ProductSummary]{}, err
	}
	if resp.Items == nil {
		resp.Items = []catalog.ProductSummary{}
	}
	return resp, nil
}

// SearchProducts executes GET /products/search.
func (r *CatalogRepository) SearchProducts(ctx context.Context, params catalog.ProductSearchParams) ([]catalog.FoundProduct, error) {
	q := url.Values{}
	q.Set("phrase", params.Phrase)
	q.Set("resultsLimit", strconv.Itoa(params.ResultsLimit))
	q.Set("isoCode", params.ISOCode)
	if params.OrderID != nil {
		q.Set("orderId", strconv.Itoa(*params.OrderID))
	}

	var raw json.RawMessage
	if err := r.client.doJSON(ctx, http.MethodGet, "/products/search", q, nil, &raw); err != nil {
		return nil, err
	}

	return decodeFoundProducts(raw)
}

func decodeFoundProducts(raw json.RawMessage) ([]catalog.FoundProduct, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return []catalog.FoundProduct{}, nil
	}

	if trimmed[0] == '[' {
		var list []catalog.FoundProduct
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return nil, fmt.Errorf("decode products search array: %w", err)
		}
		if list == nil {
			list = []catalog.FoundProduct{}
		}
		return list, nil
	}

	if trimmed[0] == '{' {
		// Handle wrapped {"items": [...]} or keyed object {"1": {...}}.
		var envelope struct {
			Items []catalog.FoundProduct `json:"items"`
		}
		if err := json.Unmarshal(trimmed, &envelope); err == nil && envelope.Items != nil {
			return envelope.Items, nil
		}

		var keyed map[string]catalog.FoundProduct
		if err := json.Unmarshal(trimmed, &keyed); err != nil {
			return nil, fmt.Errorf("decode products search object: %w", err)
		}
		list := make([]catalog.FoundProduct, 0, len(keyed))
		for k, item := range keyed {
			if item.ProductID == 0 {
				if id, err := strconv.Atoi(k); err == nil {
					item.ProductID = id
				}
			}
			list = append(list, item)
		}
		sort.Slice(list, func(i, j int) bool {
			return list[i].ProductID < list[j].ProductID
		})
		return list, nil
	}

	return nil, fmt.Errorf("unexpected JSON payload for products search")
}

// GetProduct executes GET /products/{productId} (falling back to /product/{productId} on ps_apiresources v0.1.0).
func (r *CatalogRepository) GetProduct(ctx context.Context, productID int) (catalog.Product, error) {
	var resp catalog.Product
	primary := fmt.Sprintf("/products/%d", productID)
	fallback := fmt.Sprintf("/product/%d", productID)
	if err := r.doJSONWithFallback(ctx, http.MethodGet, primary, fallback, nil, nil, &resp); err != nil {
		return catalog.Product{}, err
	}
	return resp, nil
}

// CreateProduct executes POST /products (falling back to /product on ps_apiresources v0.1.0).
func (r *CatalogRepository) CreateProduct(ctx context.Context, input catalog.CreateProductInput) (catalog.Product, error) {
	var resp catalog.Product
	if err := r.doJSONWithFallback(ctx, http.MethodPost, "/products", "/product", nil, input, &resp); err != nil {
		return catalog.Product{}, err
	}
	return resp, nil
}

// UpdateProduct executes PATCH /products/{productId} (falling back to /product/{productId} on ps_apiresources v0.1.0).
func (r *CatalogRepository) UpdateProduct(ctx context.Context, productID int, input catalog.UpdateProductInput) (catalog.Product, error) {
	var resp catalog.Product
	primary := fmt.Sprintf("/products/%d", productID)
	fallback := fmt.Sprintf("/product/%d", productID)
	if err := r.doJSONWithFallback(ctx, http.MethodPatch, primary, fallback, nil, input, &resp); err != nil {
		return catalog.Product{}, err
	}
	return resp, nil
}

// UpdateProductStock executes PATCH /products/{productId}/stock (PrestaShop >= 9.2.0).
func (r *CatalogRepository) UpdateProductStock(ctx context.Context, productID int, input catalog.UpdateProductStockInput) (catalog.Product, error) {
	var resp catalog.Product
	path := fmt.Sprintf("/products/%d/stock", productID)
	if err := r.client.doJSON(ctx, http.MethodPatch, path, nil, input, &resp); err != nil {
		return catalog.Product{}, err
	}
	return resp, nil
}

// DeleteProduct executes DELETE /products/{productId} (falling back to /product/{productId} on ps_apiresources v0.1.0).
func (r *CatalogRepository) DeleteProduct(ctx context.Context, productID int) error {
	primary := fmt.Sprintf("/products/%d", productID)
	fallback := fmt.Sprintf("/product/%d", productID)
	return r.doJSONWithFallback(ctx, http.MethodDelete, primary, fallback, nil, nil, nil)
}

// ListCategories executes GET /categories.
func (r *CatalogRepository) ListCategories(ctx context.Context, params domain.ListParams) (domain.PaginatedResponse[catalog.CategorySummary], error) {
	var resp domain.PaginatedResponse[catalog.CategorySummary]
	if err := r.client.doJSON(ctx, http.MethodGet, "/categories", buildListQuery(params), nil, &resp); err != nil {
		return domain.PaginatedResponse[catalog.CategorySummary]{}, err
	}
	if resp.Items == nil {
		resp.Items = []catalog.CategorySummary{}
	}
	return resp, nil
}

// GetCategory executes GET /categories/{categoryId} (falling back to /category/{categoryId} on ps_apiresources v0.1.0).
func (r *CatalogRepository) GetCategory(ctx context.Context, categoryID int) (catalog.Category, error) {
	var resp catalog.Category
	primary := fmt.Sprintf("/categories/%d", categoryID)
	fallback := fmt.Sprintf("/category/%d", categoryID)
	if err := r.doJSONWithFallback(ctx, http.MethodGet, primary, fallback, nil, nil, &resp); err != nil {
		return catalog.Category{}, err
	}
	return resp, nil
}

// CreateCategory executes POST /categories (falling back to /category on ps_apiresources v0.1.0).
func (r *CatalogRepository) CreateCategory(ctx context.Context, input catalog.CreateCategoryInput) (catalog.Category, error) {
	var resp catalog.Category
	if err := r.doJSONWithFallback(ctx, http.MethodPost, "/categories", "/category", nil, input, &resp); err != nil {
		return catalog.Category{}, err
	}
	return resp, nil
}

// UpdateCategory executes PATCH /categories/{categoryId} (falling back to /category/{categoryId} on ps_apiresources v0.1.0).
func (r *CatalogRepository) UpdateCategory(ctx context.Context, categoryID int, input catalog.UpdateCategoryInput) (catalog.Category, error) {
	var resp catalog.Category
	primary := fmt.Sprintf("/categories/%d", categoryID)
	fallback := fmt.Sprintf("/category/%d", categoryID)
	if err := r.doJSONWithFallback(ctx, http.MethodPatch, primary, fallback, nil, input, &resp); err != nil {
		return catalog.Category{}, err
	}
	return resp, nil
}

// SetCategoryStatus executes PATCH /categories/{categoryId}/status (falling back to /category/{categoryId}/status on ps_apiresources v0.1.0).
func (r *CatalogRepository) SetCategoryStatus(ctx context.Context, categoryID int, enabled bool) (catalog.Category, error) {
	var resp catalog.Category
	primary := fmt.Sprintf("/categories/%d/status", categoryID)
	fallback := fmt.Sprintf("/category/%d/status", categoryID)
	body := struct {
		Enabled bool `json:"enabled"`
	}{
		Enabled: enabled,
	}
	if err := r.doJSONWithFallback(ctx, http.MethodPatch, primary, fallback, nil, body, &resp); err != nil {
		return catalog.Category{}, err
	}
	return resp, nil
}

// DeleteCategory executes DELETE /categories/{categoryId}/{mode} (falling back to /category/{categoryId}/{mode} on ps_apiresources v0.1.0).
func (r *CatalogRepository) DeleteCategory(ctx context.Context, categoryID int, mode catalog.CategoryDeleteMode) error {
	escapedMode := url.PathEscape(string(mode))
	primary := fmt.Sprintf("/categories/%d/%s", categoryID, escapedMode)
	fallback := fmt.Sprintf("/category/%d/%s", categoryID, escapedMode)
	return r.doJSONWithFallback(ctx, http.MethodDelete, primary, fallback, nil, nil, nil)
}
