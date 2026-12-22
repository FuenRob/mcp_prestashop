package catalog

import (
	"context"
	"fmt"
	"strings"

	"mcp-prestashop/internal/domain"
)

const (
	defaultProductType         = "standard"
	defaultProductSearchLimit  = 20
)

// Service orchestrates catalog (product and category) domain rules and guards read-only mode.
type Service struct {
	products   ProductRepository
	categories CategoryRepository
	readOnly   bool
}

// NewService creates a new catalog domain service.
func NewService(products ProductRepository, categories CategoryRepository, readOnly bool) *Service {
	return &Service{
		products:   products,
		categories: categories,
		readOnly:   readOnly,
	}
}

// ListProducts returns a paginated list of products.
func (s *Service) ListProducts(ctx context.Context, params domain.ListParams) (domain.PaginatedResponse[ProductSummary], error) {
	if err := params.Validate(); err != nil {
		return domain.PaginatedResponse[ProductSummary]{}, err
	}
	return s.products.ListProducts(ctx, params)
}

// SearchProducts searches products by phrase and locale ISO code.
func (s *Service) SearchProducts(ctx context.Context, params ProductSearchParams) ([]FoundProduct, error) {
	params.Phrase = strings.TrimSpace(params.Phrase)
	params.ISOCode = strings.TrimSpace(params.ISOCode)
	if params.Phrase == "" {
		return nil, fmt.Errorf("%w: phrase is required", domain.ErrValidation)
	}
	if params.ISOCode == "" {
		return nil, fmt.Errorf("%w: isoCode is required (e.g., en-US or en)", domain.ErrValidation)
	}
	if params.ResultsLimit <= 0 {
		params.ResultsLimit = defaultProductSearchLimit
	}
	if params.OrderID != nil && *params.OrderID <= 0 {
		return nil, fmt.Errorf("%w: orderId must be greater than zero", domain.ErrValidation)
	}
	return s.products.SearchProducts(ctx, params)
}

// GetProduct fetches a single product by ID.
func (s *Service) GetProduct(ctx context.Context, productID int) (Product, error) {
	if productID <= 0 {
		return Product{}, fmt.Errorf("%w: productId must be greater than zero", domain.ErrValidation)
	}
	return s.products.GetProduct(ctx, productID)
}

// CreateProduct validates input and creates a new product.
func (s *Service) CreateProduct(ctx context.Context, input CreateProductInput) (Product, error) {
	if s.readOnly {
		return Product{}, domain.ErrReadOnlyMode
	}
	if len(input.Names) == 0 {
		return Product{}, fmt.Errorf("%w: names map with at least one locale is required", domain.ErrValidation)
	}
	if strings.TrimSpace(input.Type) == "" {
		input.Type = defaultProductType
	}
	return s.products.CreateProduct(ctx, input)
}

// UpdateProduct partially updates an existing product.
func (s *Service) UpdateProduct(ctx context.Context, productID int, input UpdateProductInput) (Product, error) {
	if s.readOnly {
		return Product{}, domain.ErrReadOnlyMode
	}
	if productID <= 0 {
		return Product{}, fmt.Errorf("%w: productId must be greater than zero", domain.ErrValidation)
	}
	return s.products.UpdateProduct(ctx, productID, input)
}

// UpdateProductStock adjusts stock delta, out-of-stock behavior, or warehouse location.
func (s *Service) UpdateProductStock(ctx context.Context, productID int, input UpdateProductStockInput) (Product, error) {
	if s.readOnly {
		return Product{}, domain.ErrReadOnlyMode
	}
	if productID <= 0 {
		return Product{}, fmt.Errorf("%w: productId must be greater than zero", domain.ErrValidation)
	}
	if input.DeltaQuantity == nil && input.OutOfStockType == nil && input.Location == nil {
		return Product{}, fmt.Errorf("%w: at least one of deltaQuantity, outOfStockType, or location must be provided", domain.ErrValidation)
	}
	return s.products.UpdateProductStock(ctx, productID, input)
}

// DeleteProduct deletes a product by ID.
func (s *Service) DeleteProduct(ctx context.Context, productID int) error {
	if s.readOnly {
		return domain.ErrReadOnlyMode
	}
	if productID <= 0 {
		return fmt.Errorf("%w: productId must be greater than zero", domain.ErrValidation)
	}
	return s.products.DeleteProduct(ctx, productID)
}

// ListCategories returns a paginated list of categories.
func (s *Service) ListCategories(ctx context.Context, params domain.ListParams) (domain.PaginatedResponse[CategorySummary], error) {
	if err := params.Validate(); err != nil {
		return domain.PaginatedResponse[CategorySummary]{}, err
	}
	return s.categories.ListCategories(ctx, params)
}

// GetCategory fetches a single category by ID.
func (s *Service) GetCategory(ctx context.Context, categoryID int) (Category, error) {
	if categoryID <= 0 {
		return Category{}, fmt.Errorf("%w: categoryId must be greater than zero", domain.ErrValidation)
	}
	return s.categories.GetCategory(ctx, categoryID)
}

// CreateCategory validates input and creates a new category.
func (s *Service) CreateCategory(ctx context.Context, input CreateCategoryInput) (Category, error) {
	if s.readOnly {
		return Category{}, domain.ErrReadOnlyMode
	}
	if len(input.Names) == 0 {
		return Category{}, fmt.Errorf("%w: names map with at least one locale is required", domain.ErrValidation)
	}
	if input.ParentCategoryID <= 0 {
		return Category{}, fmt.Errorf("%w: parentCategoryId must be greater than zero", domain.ErrValidation)
	}
	return s.categories.CreateCategory(ctx, input)
}

// UpdateCategory partially updates an existing category.
func (s *Service) UpdateCategory(ctx context.Context, categoryID int, input UpdateCategoryInput) (Category, error) {
	if s.readOnly {
		return Category{}, domain.ErrReadOnlyMode
	}
	if categoryID <= 0 {
		return Category{}, fmt.Errorf("%w: categoryId must be greater than zero", domain.ErrValidation)
	}
	if input.ParentCategoryID != nil && *input.ParentCategoryID <= 0 {
		return Category{}, fmt.Errorf("%w: parentCategoryId must be greater than zero", domain.ErrValidation)
	}
	return s.categories.UpdateCategory(ctx, categoryID, input)
}

// SetCategoryStatus enables or disables a category.
func (s *Service) SetCategoryStatus(ctx context.Context, categoryID int, enabled bool) (Category, error) {
	if s.readOnly {
		return Category{}, domain.ErrReadOnlyMode
	}
	if categoryID <= 0 {
		return Category{}, fmt.Errorf("%w: categoryId must be greater than zero", domain.ErrValidation)
	}
	return s.categories.SetCategoryStatus(ctx, categoryID, enabled)
}

// DeleteCategory deletes a category with the specified deletion mode.
func (s *Service) DeleteCategory(ctx context.Context, categoryID int, mode CategoryDeleteMode) error {
	if s.readOnly {
		return domain.ErrReadOnlyMode
	}
	if categoryID <= 0 {
		return fmt.Errorf("%w: categoryId must be greater than zero", domain.ErrValidation)
	}
	if !mode.IsValid() {
		return fmt.Errorf("%w: mode must be one of associate_and_disable, associate_only, or remove_associated", domain.ErrValidation)
	}
	return s.categories.DeleteCategory(ctx, categoryID, mode)
}
