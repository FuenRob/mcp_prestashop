package prestashop

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"

	"mcp-prestashop/internal/domain"
	"mcp-prestashop/internal/domain/customer"
)

// CustomerRepository implements customer.Repository against the PrestaShop 9 Admin API.
type CustomerRepository struct {
	client *Client
}

// NewCustomerRepository creates a new customer repository adapter.
func NewCustomerRepository(client *Client) *CustomerRepository {
	return &CustomerRepository{client: client}
}

// ListCustomers executes GET /customers.
func (r *CustomerRepository) ListCustomers(ctx context.Context, params domain.ListParams) (domain.PaginatedResponse[customer.CustomerSummary], error) {
	var resp domain.PaginatedResponse[customer.CustomerSummary]
	if err := r.client.doJSON(ctx, http.MethodGet, "/customers", buildListQuery(params), nil, &resp); err != nil {
		return domain.PaginatedResponse[customer.CustomerSummary]{}, err
	}
	if resp.Items == nil {
		resp.Items = []customer.CustomerSummary{}
	}
	return resp, nil
}

// SearchCustomers executes GET /customers/search?phrases[]=...
// It handles both the array format (PrestaShop >= 9.2.2) and the customerId-keyed object format (< 9.2.2).
func (r *CustomerRepository) SearchCustomers(ctx context.Context, phrases []string) ([]customer.FoundCustomer, error) {
	q := url.Values{}
	for _, phrase := range phrases {
		q.Add("phrases[]", phrase)
	}

	var raw json.RawMessage
	if err := r.client.doJSON(ctx, http.MethodGet, "/customers/search", q, nil, &raw); err != nil {
		return nil, err
	}

	return decodeFoundCustomers(raw)
}

func decodeFoundCustomers(raw json.RawMessage) ([]customer.FoundCustomer, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return []customer.FoundCustomer{}, nil
	}

	if trimmed[0] == '[' {
		var list []customer.FoundCustomer
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return nil, fmt.Errorf("decode customers search array: %w", err)
		}
		if list == nil {
			list = []customer.FoundCustomer{}
		}
		return list, nil
	}

	if trimmed[0] == '{' {
		var keyed map[string]customer.FoundCustomer
		if err := json.Unmarshal(trimmed, &keyed); err != nil {
			return nil, fmt.Errorf("decode customers search map: %w", err)
		}
		list := make([]customer.FoundCustomer, 0, len(keyed))
		for k, item := range keyed {
			if item.CustomerID == 0 {
				if id, err := strconv.Atoi(k); err == nil {
					item.CustomerID = id
				}
			}
			list = append(list, item)
		}
		sort.Slice(list, func(i, j int) bool {
			return list[i].CustomerID < list[j].CustomerID
		})
		return list, nil
	}

	return nil, fmt.Errorf("unexpected JSON payload for customers search")
}

// GetCustomer executes GET /customers/{customerId}.
func (r *CustomerRepository) GetCustomer(ctx context.Context, customerID int) (customer.Customer, error) {
	var resp customer.Customer
	path := fmt.Sprintf("/customers/%d", customerID)
	if err := r.client.doJSON(ctx, http.MethodGet, path, nil, nil, &resp); err != nil {
		return customer.Customer{}, err
	}
	return resp, nil
}

// GetCustomerDetails executes GET /customers/{customerId}/details (PrestaShop >= 9.2.2).
func (r *CustomerRepository) GetCustomerDetails(ctx context.Context, customerID int) (customer.CustomerDetails, error) {
	var resp customer.CustomerDetails
	path := fmt.Sprintf("/customers/%d/details", customerID)
	if err := r.client.doJSON(ctx, http.MethodGet, path, nil, nil, &resp); err != nil {
		return customer.CustomerDetails{}, err
	}
	if resp.CustomerID == 0 {
		resp.CustomerID = customerID
	}
	return resp, nil
}

// CreateCustomer executes POST /customers.
func (r *CustomerRepository) CreateCustomer(ctx context.Context, input customer.CreateCustomerInput) (customer.Customer, error) {
	var resp customer.Customer
	if err := r.client.doJSON(ctx, http.MethodPost, "/customers", nil, input, &resp); err != nil {
		return customer.Customer{}, err
	}
	return resp, nil
}

// UpdateCustomer executes PATCH /customers/{customerId}.
func (r *CustomerRepository) UpdateCustomer(ctx context.Context, customerID int, input customer.UpdateCustomerInput) (customer.Customer, error) {
	var resp customer.Customer
	path := fmt.Sprintf("/customers/%d", customerID)
	if err := r.client.doJSON(ctx, http.MethodPatch, path, nil, input, &resp); err != nil {
		return customer.Customer{}, err
	}
	return resp, nil
}

// DeleteCustomer executes DELETE /customers/{customerId} with the deletion method payload.
func (r *CustomerRepository) DeleteCustomer(ctx context.Context, customerID int, method customer.DeleteMethod) error {
	path := fmt.Sprintf("/customers/%d", customerID)
	body := struct {
		DeleteMethod customer.DeleteMethod `json:"deleteMethod"`
	}{
		DeleteMethod: method,
	}
	return r.client.doJSON(ctx, http.MethodDelete, path, nil, body, nil)
}
