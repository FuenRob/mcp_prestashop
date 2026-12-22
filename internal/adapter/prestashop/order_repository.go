package prestashop

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"mcp-prestashop/internal/domain"
	"mcp-prestashop/internal/domain/order"
)

// OrderRepository implements order.Repository against the PrestaShop 9 Admin API.
type OrderRepository struct {
	client *Client
}

// NewOrderRepository creates a new order repository adapter.
func NewOrderRepository(client *Client) *OrderRepository {
	return &OrderRepository{client: client}
}

// ListCustomerOrders executes GET /customers/{customerId}/orders.
func (r *OrderRepository) ListCustomerOrders(ctx context.Context, customerID int) ([]order.CustomerOrder, error) {
	path := fmt.Sprintf("/customers/%d/orders", customerID)
	var raw json.RawMessage
	if err := r.client.doJSON(ctx, http.MethodGet, path, nil, nil, &raw); err != nil {
		return nil, err
	}

	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return []order.CustomerOrder{}, nil
	}

	if trimmed[0] == '[' {
		var orders []order.CustomerOrder
		if err := json.Unmarshal(trimmed, &orders); err != nil {
			return nil, fmt.Errorf("decode customer orders array: %w", err)
		}
		if orders == nil {
			orders = []order.CustomerOrder{}
		}
		return orders, nil
	}

	var envelope struct {
		Items []order.CustomerOrder `json:"items"`
	}
	if err := json.Unmarshal(trimmed, &envelope); err != nil {
		return nil, fmt.Errorf("decode customer orders response: %w", err)
	}
	if envelope.Items == nil {
		return []order.CustomerOrder{}, nil
	}
	return envelope.Items, nil
}

// ListOrderStates executes GET /order-states.
func (r *OrderRepository) ListOrderStates(ctx context.Context, params domain.ListParams) (domain.PaginatedResponse[order.OrderStateSummary], error) {
	var resp domain.PaginatedResponse[order.OrderStateSummary]
	if err := r.client.doJSON(ctx, http.MethodGet, "/order-states", buildListQuery(params), nil, &resp); err != nil {
		return domain.PaginatedResponse[order.OrderStateSummary]{}, err
	}
	if resp.Items == nil {
		resp.Items = []order.OrderStateSummary{}
	}
	return resp, nil
}

// GetOrderState executes GET /order-states/{orderStateId}.
func (r *OrderRepository) GetOrderState(ctx context.Context, orderStateID int) (order.OrderState, error) {
	var resp order.OrderState
	path := fmt.Sprintf("/order-states/%d", orderStateID)
	if err := r.client.doJSON(ctx, http.MethodGet, path, nil, nil, &resp); err != nil {
		return order.OrderState{}, err
	}
	return resp, nil
}

// GetOrderReturn executes GET /order-returns/{orderReturnId}.
func (r *OrderRepository) GetOrderReturn(ctx context.Context, orderReturnID int) (order.OrderReturn, error) {
	var resp order.OrderReturn
	path := fmt.Sprintf("/order-returns/%d", orderReturnID)
	if err := r.client.doJSON(ctx, http.MethodGet, path, nil, nil, &resp); err != nil {
		return order.OrderReturn{}, err
	}
	return resp, nil
}

// UpdateOrderReturn executes PATCH /order-returns/{orderReturnId}.
func (r *OrderRepository) UpdateOrderReturn(ctx context.Context, orderReturnID int, input order.UpdateOrderReturnInput) (order.OrderReturn, error) {
	var resp order.OrderReturn
	path := fmt.Sprintf("/order-returns/%d", orderReturnID)
	if err := r.client.doJSON(ctx, http.MethodPatch, path, nil, input, &resp); err != nil {
		return order.OrderReturn{}, err
	}
	return resp, nil
}

// ListOrderMessages executes GET /order-messages.
func (r *OrderRepository) ListOrderMessages(ctx context.Context, params domain.ListParams) (domain.PaginatedResponse[order.OrderMessageSummary], error) {
	var resp domain.PaginatedResponse[order.OrderMessageSummary]
	if err := r.client.doJSON(ctx, http.MethodGet, "/order-messages", buildListQuery(params), nil, &resp); err != nil {
		return domain.PaginatedResponse[order.OrderMessageSummary]{}, err
	}
	if resp.Items == nil {
		resp.Items = []order.OrderMessageSummary{}
	}
	return resp, nil
}

// GetOrderMessage executes GET /order-messages/{orderMessageId}.
func (r *OrderRepository) GetOrderMessage(ctx context.Context, orderMessageID int) (order.OrderMessage, error) {
	var resp order.OrderMessage
	path := fmt.Sprintf("/order-messages/%d", orderMessageID)
	if err := r.client.doJSON(ctx, http.MethodGet, path, nil, nil, &resp); err != nil {
		return order.OrderMessage{}, err
	}
	return resp, nil
}
