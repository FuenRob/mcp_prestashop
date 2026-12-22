package order

import (
	"context"

	"mcp-prestashop/internal/domain"
)

// CustomerOrder represents an order returned by GET /customers/{customerId}/orders.
type CustomerOrder struct {
	CustomerID         int            `json:"customerId"`
	OrderID            int            `json:"orderId"`
	OrderPlacedDate    string         `json:"orderPlacedDate,omitempty"`
	PaymentMethodName  string         `json:"paymentMethodName,omitempty"`
	OrderStatus        string         `json:"orderStatus,omitempty"`
	OrderProductsCount int            `json:"orderProductsCount"`
	TotalPaid          domain.Decimal `json:"totalPaid"`
}

// OrderStateSummary represents an item returned by GET /order-states.
type OrderStateSummary struct {
	OrderStateID int    `json:"orderStateId"`
	Name         string `json:"name"`
	Color        string `json:"color,omitempty"`
	SendEmail    bool   `json:"sendEmail"`
	Delivery     bool   `json:"delivery"`
	Invoice      bool   `json:"invoice"`
	Template     string `json:"template,omitempty"`
	Unremovable  bool   `json:"unremovable"`
}

// OrderState represents the full PrestaShop 9 order state resource.
type OrderState struct {
	OrderStateID int               `json:"orderStateId"`
	Names        map[string]string `json:"names,omitempty"`
	Color        string            `json:"color,omitempty"`
	SendEmail    bool              `json:"sendEmail"`
	Delivery     bool              `json:"delivery"`
	Invoice      bool              `json:"invoice"`
	Hidden       bool              `json:"hidden"`
	Logable      bool              `json:"logable"`
	Shipped      bool              `json:"shipped"`
	Paid         bool              `json:"paid"`
	PdfDelivery  bool              `json:"pdfDelivery"`
	PdfInvoice   bool              `json:"pdfInvoice"`
	Deleted      bool              `json:"deleted"`
	Unremovable  bool              `json:"unremovable"`
	ModuleName   string            `json:"moduleName,omitempty"`
	Templates    map[string]string `json:"templates,omitempty"`
}

// OrderReturn represents a return authorization returned by GET /order-returns/{orderReturnId}.
type OrderReturn struct {
	OrderReturnID      int    `json:"orderReturnId"`
	CustomerID         int    `json:"customerId"`
	CustomerFirstName  string `json:"customerFirstName,omitempty"`
	CustomerLastName   string `json:"customerLastName,omitempty"`
	OrderID            int    `json:"orderId"`
	OrderDate          string `json:"orderDate,omitempty"`
	OrderReturnStateID int    `json:"orderReturnStateId"`
	Question           string `json:"question,omitempty"`
}

// UpdateOrderReturnInput is the payload for PATCH /order-returns/{orderReturnId}.
type UpdateOrderReturnInput struct {
	OrderReturnStateID int `json:"orderReturnStateId"`
}

// OrderMessageSummary represents an item returned by GET /order-messages.
type OrderMessageSummary struct {
	OrderMessageID int    `json:"orderMessageId"`
	Name           string `json:"name"`
	Message        string `json:"message"`
}

// OrderMessage represents the full PrestaShop 9 order message template resource.
type OrderMessage struct {
	OrderMessageID int               `json:"orderMessageId"`
	Names          map[string]string `json:"names,omitempty"`
	Messages       map[string]string `json:"messages,omitempty"`
}

// Repository defines the outbound port for PrestaShop 9 order-related Admin API resources.
type Repository interface {
	ListCustomerOrders(ctx context.Context, customerID int) ([]CustomerOrder, error)
	ListOrderStates(ctx context.Context, params domain.ListParams) (domain.PaginatedResponse[OrderStateSummary], error)
	GetOrderState(ctx context.Context, orderStateID int) (OrderState, error)
	GetOrderReturn(ctx context.Context, orderReturnID int) (OrderReturn, error)
	UpdateOrderReturn(ctx context.Context, orderReturnID int, input UpdateOrderReturnInput) (OrderReturn, error)
	ListOrderMessages(ctx context.Context, params domain.ListParams) (domain.PaginatedResponse[OrderMessageSummary], error)
	GetOrderMessage(ctx context.Context, orderMessageID int) (OrderMessage, error)
}
