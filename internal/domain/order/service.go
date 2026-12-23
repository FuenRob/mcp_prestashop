package order

import (
	"context"
	"fmt"

	"mcp-prestashop/internal/domain"
)

// Service orchestrates order-related domain validation and enforces read-only mode.
type Service struct {
	repo     Repository
	readOnly bool
}

// NewService creates a new order domain service.
func NewService(repo Repository, readOnly bool) *Service {
	return &Service{
		repo:     repo,
		readOnly: readOnly,
	}
}

// ReadOnly reports whether write operations are disabled for this service.
func (s *Service) ReadOnly() bool {
	return s.readOnly
}

// ValidateUpdateOrderReturnInput validates inputs for updating an order return state.
func ValidateUpdateOrderReturnInput(orderReturnID int, input UpdateOrderReturnInput) error {
	if orderReturnID <= 0 {
		return fmt.Errorf("%w: orderReturnId must be greater than zero", domain.ErrValidation)
	}
	if input.OrderReturnStateID <= 0 {
		return fmt.Errorf("%w: orderReturnStateId must be greater than zero", domain.ErrValidation)
	}
	return nil
}

// ListCustomerOrders lists orders placed by a specific customer.
func (s *Service) ListCustomerOrders(ctx context.Context, customerID int) ([]CustomerOrder, error) {
	if customerID <= 0 {
		return nil, fmt.Errorf("%w: customerId must be greater than zero", domain.ErrValidation)
	}
	return s.repo.ListCustomerOrders(ctx, customerID)
}

// ListOrderStates returns a paginated list of configured order states.
func (s *Service) ListOrderStates(ctx context.Context, params domain.ListParams) (domain.PaginatedResponse[OrderStateSummary], error) {
	if err := params.Validate(); err != nil {
		return domain.PaginatedResponse[OrderStateSummary]{}, err
	}
	return s.repo.ListOrderStates(ctx, params)
}

// GetOrderState fetches a single order state by ID.
func (s *Service) GetOrderState(ctx context.Context, orderStateID int) (OrderState, error) {
	if orderStateID <= 0 {
		return OrderState{}, fmt.Errorf("%w: orderStateId must be greater than zero", domain.ErrValidation)
	}
	return s.repo.GetOrderState(ctx, orderStateID)
}

// GetOrderReturn fetches a single order return by ID.
func (s *Service) GetOrderReturn(ctx context.Context, orderReturnID int) (OrderReturn, error) {
	if orderReturnID <= 0 {
		return OrderReturn{}, fmt.Errorf("%w: orderReturnId must be greater than zero", domain.ErrValidation)
	}
	return s.repo.GetOrderReturn(ctx, orderReturnID)
}

// UpdateOrderReturn updates the status of an order return.
func (s *Service) UpdateOrderReturn(ctx context.Context, orderReturnID int, input UpdateOrderReturnInput) (OrderReturn, error) {
	if s.readOnly {
		return OrderReturn{}, domain.ErrReadOnlyMode
	}
	if err := ValidateUpdateOrderReturnInput(orderReturnID, input); err != nil {
		return OrderReturn{}, err
	}
	return s.repo.UpdateOrderReturn(ctx, orderReturnID, input)
}

// ListOrderMessages returns a paginated list of order message templates.
func (s *Service) ListOrderMessages(ctx context.Context, params domain.ListParams) (domain.PaginatedResponse[OrderMessageSummary], error) {
	if err := params.Validate(); err != nil {
		return domain.PaginatedResponse[OrderMessageSummary]{}, err
	}
	return s.repo.ListOrderMessages(ctx, params)
}

// GetOrderMessage fetches a single order message template by ID.
func (s *Service) GetOrderMessage(ctx context.Context, orderMessageID int) (OrderMessage, error) {
	if orderMessageID <= 0 {
		return OrderMessage{}, fmt.Errorf("%w: orderMessageId must be greater than zero", domain.ErrValidation)
	}
	return s.repo.GetOrderMessage(ctx, orderMessageID)
}
