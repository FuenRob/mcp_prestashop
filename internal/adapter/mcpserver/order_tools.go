package mcpserver

import (
	"context"
	"fmt"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-prestashop/internal/domain"
	"mcp-prestashop/internal/domain/order"
)

type listCustomerOrdersOutput struct {
	CustomerID int                   `json:"customerId"`
	Count      int                   `json:"count"`
	Items      []order.CustomerOrder `json:"items"`
}

type orderStateIDInput struct {
	OrderStateID int `json:"orderStateId" jsonschema:"PrestaShop numeric order state ID"`
	ShopContextInput
}

type orderReturnIDInput struct {
	OrderReturnID int `json:"orderReturnId" jsonschema:"PrestaShop numeric order return (RMA) ID"`
	ShopContextInput
}

type updateOrderReturnInput struct {
	OrderReturnID      int `json:"orderReturnId" jsonschema:"PrestaShop numeric order return (RMA) ID to update"`
	OrderReturnStateID int `json:"orderReturnStateId" jsonschema:"Target order return state ID"`
	ShopContextInput
	DryRunInput
}

type orderMessageIDInput struct {
	OrderMessageID int `json:"orderMessageId" jsonschema:"PrestaShop numeric order message template ID"`
	ShopContextInput
}

func registerOrderTools(server *mcp.Server, svc *order.Service, opts Options) {
	readOnly := opts.ReadOnly || svc.ReadOnly()
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_customer_orders",
		Description: "List orders placed by a specific PrestaShop 9 customer (GET /customers/{customerId}/orders).",
		Annotations: readAnnotations("List Customer Orders"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in customerIDInput) (*mcp.CallToolResult, listCustomerOrdersOutput, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, listCustomerOrdersOutput{}, err
		}
		items, err := svc.ListCustomerOrders(ctx, in.CustomerID)
		if err != nil {
			return nil, listCustomerOrdersOutput{}, err
		}
		return nil, listCustomerOrdersOutput{
			CustomerID: in.CustomerID,
			Count:      len(items),
			Items:      items,
		}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_order_states",
		Description: "List configured PrestaShop 9 order states with optional pagination, sorting, and filters.",
		Annotations: readAnnotations("List Order States"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ListInput) (*mcp.CallToolResult, domain.PaginatedResponse[order.OrderStateSummary], error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, domain.PaginatedResponse[order.OrderStateSummary]{}, err
		}
		res, err := svc.ListOrderStates(ctx, in.toDomain())
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_order_state",
		Description: "Retrieve full configuration for a single PrestaShop 9 order state by orderStateId.",
		Annotations: readAnnotations("Get Order State"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in orderStateIDInput) (*mcp.CallToolResult, order.OrderState, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, order.OrderState{}, err
		}
		res, err := svc.GetOrderState(ctx, in.OrderStateID)
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_order_return",
		Description: "Retrieve a PrestaShop 9 order return (RMA) by orderReturnId.",
		Annotations: readAnnotations("Get Order Return"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in orderReturnIDInput) (*mcp.CallToolResult, order.OrderReturn, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, order.OrderReturn{}, err
		}
		res, err := svc.GetOrderReturn(ctx, in.OrderReturnID)
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "update_order_return",
		Description: "Update the state of a PrestaShop 9 order return (RMA) by orderReturnId.",
		Annotations: updateAnnotations("Update Order Return", true),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in updateOrderReturnInput) (*mcp.CallToolResult, any, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, nil, err
		}
		if readOnly {
			return nil, nil, domain.ErrReadOnlyMode
		}
		payload := order.UpdateOrderReturnInput{
			OrderReturnStateID: in.OrderReturnStateID,
		}
		if err := order.ValidateUpdateOrderReturnInput(in.OrderReturnID, payload); err != nil {
			return nil, nil, err
		}
		if in.Effective(opts.DefaultDryRun) {
			return nil, newDryRunOutput(ctx, "update_order_return", http.MethodPatch, fmt.Sprintf("/order-returns/%d", in.OrderReturnID), payload), nil
		}
		res, err := svc.UpdateOrderReturn(ctx, in.OrderReturnID, payload)
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_order_messages",
		Description: "List PrestaShop 9 predefined order message templates with optional pagination, sorting, and filters.",
		Annotations: readAnnotations("List Order Messages"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ListInput) (*mcp.CallToolResult, domain.PaginatedResponse[order.OrderMessageSummary], error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, domain.PaginatedResponse[order.OrderMessageSummary]{}, err
		}
		res, err := svc.ListOrderMessages(ctx, in.toDomain())
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_order_message",
		Description: "Retrieve a single PrestaShop 9 predefined order message template by orderMessageId.",
		Annotations: readAnnotations("Get Order Message"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in orderMessageIDInput) (*mcp.CallToolResult, order.OrderMessage, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, order.OrderMessage{}, err
		}
		res, err := svc.GetOrderMessage(ctx, in.OrderMessageID)
		return nil, res, err
	})
}
