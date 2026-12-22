package catalog

import (
	"context"
	"encoding/json"

	"mcp-prestashop/internal/domain"
)

// ProductSummary represents an item returned by GET /products.
type ProductSummary struct {
	ProductID        int            `json:"productId"`
	Type             string         `json:"type,omitempty"`
	Enabled          bool           `json:"enabled"`
	Name             string         `json:"name"`
	Quantity         int            `json:"quantity"`
	PriceTaxExcluded domain.Decimal `json:"priceTaxExcluded"`
	PriceTaxIncluded domain.Decimal `json:"priceTaxIncluded"`
	Category         string         `json:"category,omitempty"`
}

// UnmarshalJSON decodes ProductSummary while supporting both ps_apiresources v0.2.0+ "enabled"
// and v0.1.0 "active" boolean fields.
func (p *ProductSummary) UnmarshalJSON(data []byte) error {
	type alias ProductSummary
	aux := struct {
		*alias
		Enabled *bool `json:"enabled"`
		Active  *bool `json:"active"`
	}{
		alias: (*alias)(p),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.Enabled != nil {
		p.Enabled = *aux.Enabled
	} else if aux.Active != nil {
		p.Enabled = *aux.Active
	}
	return nil
}

// FoundProduct represents a product returned by GET /products/search.
type FoundProduct struct {
	ProductID           int             `json:"productId"`
	Name                string          `json:"name"`
	Reference           string          `json:"reference,omitempty"`
	Type                string          `json:"type,omitempty"`
	FormattedPrice      string          `json:"formattedPrice,omitempty"`
	PriceTaxExcluded    *domain.Decimal `json:"priceTaxExcluded,omitempty"`
	PriceTaxIncluded    *domain.Decimal `json:"priceTaxIncluded,omitempty"`
	Quantity            *int            `json:"quantity,omitempty"`
	AvailableOutOfStock *bool           `json:"availableOutOfStock,omitempty"`
	Combinations        any             `json:"combinations,omitempty"`
}

// Product represents the full PrestaShop 9 product resource.
type Product struct {
	ProductID            int               `json:"productId"`
	Type                 string            `json:"type,omitempty"`
	Enabled              bool              `json:"enabled"`
	Names                map[string]string `json:"names,omitempty"`
	Descriptions         map[string]string `json:"descriptions,omitempty"`
	ShortDescriptions    map[string]string `json:"shortDescriptions,omitempty"`
	PriceTaxExcluded     domain.Decimal    `json:"priceTaxExcluded"`
	PriceTaxIncluded     domain.Decimal    `json:"priceTaxIncluded"`
	TaxRulesGroupID      *int              `json:"taxRulesGroupId,omitempty"`
	OnSale               bool              `json:"onSale"`
	WholesalePrice       *domain.Decimal   `json:"wholesalePrice,omitempty"`
	Visibility           string            `json:"visibility,omitempty"`
	AvailableForOrder    bool              `json:"availableForOrder"`
	OnlineOnly           bool              `json:"onlineOnly"`
	ShowPrice            bool              `json:"showPrice"`
	Condition            string            `json:"condition,omitempty"`
	ManufacturerID       *int              `json:"manufacturerId,omitempty"`
	Reference            string            `json:"reference,omitempty"`
	ISBN                 string            `json:"isbn,omitempty"`
	UPC                  string            `json:"upc,omitempty"`
	GTIN                 string            `json:"gtin,omitempty"`
	MPN                  string            `json:"mpn,omitempty"`
	Quantity             int               `json:"quantity"`
	MinimalQuantity      *int              `json:"minimalQuantity,omitempty"`
	LowStockThreshold    *int              `json:"lowStockThreshold,omitempty"`
	LowStockAlertEnabled bool              `json:"lowStockAlertEnabled"`
	Location             string            `json:"location,omitempty"`
	DefaultCategoryID    *int              `json:"defaultCategoryId,omitempty"`
	Categories           []int             `json:"categories,omitempty"`
	ShopIDs              []int             `json:"shopIds,omitempty"`
	MetaTitles           map[string]string `json:"metaTitles,omitempty"`
	MetaDescriptions     map[string]string `json:"metaDescriptions,omitempty"`
	LinkRewrites         map[string]string `json:"linkRewrites,omitempty"`
	CoverThumbnailURL    string            `json:"coverThumbnailUrl,omitempty"`
}

// UnmarshalJSON decodes Product while supporting both ps_apiresources v0.2.0+ "enabled"
// and v0.1.0 "active" boolean fields.
func (p *Product) UnmarshalJSON(data []byte) error {
	type alias Product
	aux := struct {
		*alias
		Enabled *bool `json:"enabled"`
		Active  *bool `json:"active"`
	}{
		alias: (*alias)(p),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.Enabled != nil {
		p.Enabled = *aux.Enabled
	} else if aux.Active != nil {
		p.Enabled = *aux.Active
	}
	return nil
}

// ProductSearchParams configures GET /products/search.
type ProductSearchParams struct {
	Phrase       string
	ResultsLimit int
	ISOCode      string
	OrderID      *int
}

// CreateProductInput is the payload for POST /products.
type CreateProductInput struct {
	Type              string            `json:"type"`
	Names             map[string]string `json:"names"`
	Enabled           *bool             `json:"enabled,omitempty"`
	PriceTaxExcluded  *float64          `json:"priceTaxExcluded,omitempty"`
	TaxRulesGroupID   *int              `json:"taxRulesGroupId,omitempty"`
	Reference         *string           `json:"reference,omitempty"`
	Descriptions      map[string]string `json:"descriptions,omitempty"`
	ShortDescriptions map[string]string `json:"shortDescriptions,omitempty"`
	Quantity          *int              `json:"quantity,omitempty"`
	DefaultCategoryID *int              `json:"defaultCategoryId,omitempty"`
	Categories        []int             `json:"categories,omitempty"`
	ShopIDs           []int             `json:"shopIds,omitempty"`
	MetaTitles        map[string]string `json:"metaTitles,omitempty"`
	MetaDescriptions  map[string]string `json:"metaDescriptions,omitempty"`
	LinkRewrites      map[string]string `json:"linkRewrites,omitempty"`
	Visibility        *string           `json:"visibility,omitempty"`
	Condition         *string           `json:"condition,omitempty"`
	AvailableForOrder *bool             `json:"availableForOrder,omitempty"`
	ShowPrice         *bool             `json:"showPrice,omitempty"`
}

// UpdateProductInput is the partial payload for PATCH /products/{productId}.
// Only non-nil fields are serialized so PrestaShop leaves omitted fields untouched.
type UpdateProductInput struct {
	Enabled              *bool             `json:"enabled,omitempty"`
	Names                map[string]string `json:"names,omitempty"`
	Descriptions         map[string]string `json:"descriptions,omitempty"`
	ShortDescriptions    map[string]string `json:"shortDescriptions,omitempty"`
	PriceTaxExcluded     *float64          `json:"priceTaxExcluded,omitempty"`
	TaxRulesGroupID      *int              `json:"taxRulesGroupId,omitempty"`
	OnSale               *bool             `json:"onSale,omitempty"`
	WholesalePrice       *float64          `json:"wholesalePrice,omitempty"`
	Visibility           *string           `json:"visibility,omitempty"`
	AvailableForOrder    *bool             `json:"availableForOrder,omitempty"`
	OnlineOnly           *bool             `json:"onlineOnly,omitempty"`
	ShowPrice            *bool             `json:"showPrice,omitempty"`
	Condition            *string           `json:"condition,omitempty"`
	ManufacturerID       *int              `json:"manufacturerId,omitempty"`
	Reference            *string           `json:"reference,omitempty"`
	ISBN                 *string           `json:"isbn,omitempty"`
	UPC                  *string           `json:"upc,omitempty"`
	GTIN                 *string           `json:"gtin,omitempty"`
	MPN                  *string           `json:"mpn,omitempty"`
	Quantity             *int              `json:"quantity,omitempty"`
	MinimalQuantity      *int              `json:"minimalQuantity,omitempty"`
	LowStockThreshold    *int              `json:"lowStockThreshold,omitempty"`
	LowStockAlertEnabled *bool             `json:"lowStockAlertEnabled,omitempty"`
	Location             *string           `json:"location,omitempty"`
	DefaultCategoryID    *int              `json:"defaultCategoryId,omitempty"`
	Categories           []int             `json:"categories,omitempty"`
	ShopIDs              []int             `json:"shopIds,omitempty"`
	MetaTitles           map[string]string `json:"metaTitles,omitempty"`
	MetaDescriptions     map[string]string `json:"metaDescriptions,omitempty"`
	LinkRewrites         map[string]string `json:"linkRewrites,omitempty"`
}

// UpdateProductStockInput is the payload for PATCH /products/{productId}/stock (PrestaShop >= 9.2.0).
type UpdateProductStockInput struct {
	DeltaQuantity  *int    `json:"deltaQuantity,omitempty"`
	OutOfStockType *int    `json:"outOfStockType,omitempty"`
	Location       *string `json:"location,omitempty"`
}

// ProductRepository defines the outbound port for PrestaShop product operations.
type ProductRepository interface {
	ListProducts(ctx context.Context, params domain.ListParams) (domain.PaginatedResponse[ProductSummary], error)
	SearchProducts(ctx context.Context, params ProductSearchParams) ([]FoundProduct, error)
	GetProduct(ctx context.Context, productID int) (Product, error)
	CreateProduct(ctx context.Context, input CreateProductInput) (Product, error)
	UpdateProduct(ctx context.Context, productID int, input UpdateProductInput) (Product, error)
	UpdateProductStock(ctx context.Context, productID int, input UpdateProductStockInput) (Product, error)
	DeleteProduct(ctx context.Context, productID int) error
}
