package customer

import (
	"context"
	"fmt"
	"strings"

	"mcp-prestashop/internal/domain"
)

// Service orchestrates customer domain validation and enforces read-only mode.
type Service struct {
	repo     Repository
	readOnly bool
}

// NewService creates a new customer domain service.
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

// ValidateCreateInput validates and normalizes input for customer creation.
func ValidateCreateInput(input CreateCustomerInput) (CreateCustomerInput, error) {
	input.FirstName = strings.TrimSpace(input.FirstName)
	input.LastName = strings.TrimSpace(input.LastName)
	input.Email = strings.TrimSpace(input.Email)
	if input.FirstName == "" {
		return CreateCustomerInput{}, fmt.Errorf("%w: firstName is required", domain.ErrValidation)
	}
	if input.LastName == "" {
		return CreateCustomerInput{}, fmt.Errorf("%w: lastName is required", domain.ErrValidation)
	}
	if input.Email == "" {
		return CreateCustomerInput{}, fmt.Errorf("%w: email is required", domain.ErrValidation)
	}
	if input.Password == "" {
		return CreateCustomerInput{}, fmt.Errorf("%w: password is required", domain.ErrValidation)
	}
	if input.DefaultGroupID <= 0 {
		return CreateCustomerInput{}, fmt.Errorf("%w: defaultGroupId must be greater than zero", domain.ErrValidation)
	}
	if len(input.GroupIDs) == 0 {
		input.GroupIDs = []int{input.DefaultGroupID}
	}
	return input, nil
}

// ValidateUpdateInput validates inputs for customer partial updates.
func ValidateUpdateInput(customerID int, input UpdateCustomerInput) error {
	if customerID <= 0 {
		return fmt.Errorf("%w: customerId must be greater than zero", domain.ErrValidation)
	}
	if input.DefaultGroupID != nil && *input.DefaultGroupID <= 0 {
		return fmt.Errorf("%w: defaultGroupId must be greater than zero", domain.ErrValidation)
	}
	return nil
}

// ValidateDeleteInput validates inputs for customer deletion.
func ValidateDeleteInput(customerID int, method DeleteMethod) error {
	if customerID <= 0 {
		return fmt.Errorf("%w: customerId must be greater than zero", domain.ErrValidation)
	}
	if !method.IsValid() {
		return fmt.Errorf("%w: deleteMethod must be allow_registration_after or deny_registration_after", domain.ErrValidation)
	}
	return nil
}

// ListCustomers returns a paginated list of customers.
func (s *Service) ListCustomers(ctx context.Context, params domain.ListParams) (domain.PaginatedResponse[CustomerSummary], error) {
	if err := params.Validate(); err != nil {
		return domain.PaginatedResponse[CustomerSummary]{}, err
	}
	return s.repo.ListCustomers(ctx, params)
}

// SearchCustomers searches customers by one or more search phrases.
func (s *Service) SearchCustomers(ctx context.Context, phrases []string) ([]FoundCustomer, error) {
	cleaned := make([]string, 0, len(phrases))
	for _, p := range phrases {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	if len(cleaned) == 0 {
		return nil, fmt.Errorf("%w: at least one non-empty search phrase is required", domain.ErrValidation)
	}
	return s.repo.SearchCustomers(ctx, cleaned)
}

// GetCustomer fetches a customer by ID.
func (s *Service) GetCustomer(ctx context.Context, customerID int) (Customer, error) {
	if customerID <= 0 {
		return Customer{}, fmt.Errorf("%w: customerId must be greater than zero", domain.ErrValidation)
	}
	return s.repo.GetCustomer(ctx, customerID)
}

// GetCustomerDetails fetches extended customer details by ID (PrestaShop >= 9.2.2).
func (s *Service) GetCustomerDetails(ctx context.Context, customerID int) (CustomerDetails, error) {
	if customerID <= 0 {
		return CustomerDetails{}, fmt.Errorf("%w: customerId must be greater than zero", domain.ErrValidation)
	}
	return s.repo.GetCustomerDetails(ctx, customerID)
}

// CreateCustomer validates required fields and creates a new customer.
func (s *Service) CreateCustomer(ctx context.Context, input CreateCustomerInput) (Customer, error) {
	if s.readOnly {
		return Customer{}, domain.ErrReadOnlyMode
	}
	normalized, err := ValidateCreateInput(input)
	if err != nil {
		return Customer{}, err
	}
	return s.repo.CreateCustomer(ctx, normalized)
}

// UpdateCustomer partially updates an existing customer.
func (s *Service) UpdateCustomer(ctx context.Context, customerID int, input UpdateCustomerInput) (Customer, error) {
	if s.readOnly {
		return Customer{}, domain.ErrReadOnlyMode
	}
	if err := ValidateUpdateInput(customerID, input); err != nil {
		return Customer{}, err
	}
	return s.repo.UpdateCustomer(ctx, customerID, input)
}

// DeleteCustomer deletes a customer using the specified deletion method.
func (s *Service) DeleteCustomer(ctx context.Context, customerID int, method DeleteMethod) error {
	if s.readOnly {
		return domain.ErrReadOnlyMode
	}
	if err := ValidateDeleteInput(customerID, method); err != nil {
		return err
	}
	return s.repo.DeleteCustomer(ctx, customerID, method)
}
