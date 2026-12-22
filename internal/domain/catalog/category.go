package catalog

import (
	"context"
	"encoding/json"

	"mcp-prestashop/internal/domain"
)

// CategoryDeleteMode defines how associated products are handled when deleting a category.
type CategoryDeleteMode string

const (
	CategoryDeleteAssociateAndDisable CategoryDeleteMode = "associate_and_disable"
	CategoryDeleteAssociateOnly       CategoryDeleteMode = "associate_only"
	CategoryDeleteRemoveAssociated    CategoryDeleteMode = "remove_associated"
)

// IsValid reports whether the delete mode matches a supported PrestaShop 9 enum value.
func (m CategoryDeleteMode) IsValid() bool {
	switch m {
	case CategoryDeleteAssociateAndDisable, CategoryDeleteAssociateOnly, CategoryDeleteRemoveAssociated:
		return true
	default:
		return false
	}
}

// CategorySummary represents an item returned by GET /categories.
type CategorySummary struct {
	CategoryID int    `json:"categoryId"`
	Enabled    bool   `json:"enabled"`
	Name       string `json:"name"`
}

// UnmarshalJSON decodes CategorySummary while supporting both ps_apiresources v0.2.0+ "enabled"
// and v0.1.0 "active" boolean fields.
func (c *CategorySummary) UnmarshalJSON(data []byte) error {
	type alias CategorySummary
	aux := struct {
		*alias
		Enabled *bool `json:"enabled"`
		Active  *bool `json:"active"`
	}{
		alias: (*alias)(c),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.Enabled != nil {
		c.Enabled = *aux.Enabled
	} else if aux.Active != nil {
		c.Enabled = *aux.Active
	}
	return nil
}

// Category represents the full PrestaShop 9 category resource.
type Category struct {
	CategoryID             int               `json:"categoryId"`
	Enabled                bool              `json:"enabled"`
	Names                  map[string]string `json:"names,omitempty"`
	Descriptions           map[string]string `json:"descriptions,omitempty"`
	AdditionalDescriptions map[string]string `json:"additionalDescriptions,omitempty"`
	LinkRewrites           map[string]string `json:"linkRewrites,omitempty"`
	MetaTitles             map[string]string `json:"metaTitles,omitempty"`
	MetaDescriptions       map[string]string `json:"metaDescriptions,omitempty"`
	Position               *int              `json:"position,omitempty"`
	ParentCategoryID       int               `json:"parentCategoryId"`
	RedirectType           string            `json:"redirectType,omitempty"`
	RedirectTarget         *int              `json:"redirectTarget,omitempty"`
	ShopIDs                []int             `json:"shopIds,omitempty"`
}

// UnmarshalJSON decodes Category while supporting both ps_apiresources v0.2.0+ "enabled"
// and v0.1.0 "active" boolean fields.
func (c *Category) UnmarshalJSON(data []byte) error {
	type alias Category
	aux := struct {
		*alias
		Enabled *bool `json:"enabled"`
		Active  *bool `json:"active"`
	}{
		alias: (*alias)(c),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.Enabled != nil {
		c.Enabled = *aux.Enabled
	} else if aux.Active != nil {
		c.Enabled = *aux.Active
	}
	return nil
}

// CreateCategoryInput is the payload for POST /categories.
type CreateCategoryInput struct {
	Names                  map[string]string `json:"names"`
	ParentCategoryID       int               `json:"parentCategoryId"`
	Enabled                *bool             `json:"enabled,omitempty"`
	Descriptions           map[string]string `json:"descriptions,omitempty"`
	AdditionalDescriptions map[string]string `json:"additionalDescriptions,omitempty"`
	LinkRewrites           map[string]string `json:"linkRewrites,omitempty"`
	MetaTitles             map[string]string `json:"metaTitles,omitempty"`
	MetaDescriptions       map[string]string `json:"metaDescriptions,omitempty"`
	ShopIDs                []int             `json:"shopIds,omitempty"`
}

// UpdateCategoryInput is the partial payload for PATCH /categories/{categoryId}.
type UpdateCategoryInput struct {
	Names                  map[string]string `json:"names,omitempty"`
	ParentCategoryID       *int              `json:"parentCategoryId,omitempty"`
	Enabled                *bool             `json:"enabled,omitempty"`
	Descriptions           map[string]string `json:"descriptions,omitempty"`
	AdditionalDescriptions map[string]string `json:"additionalDescriptions,omitempty"`
	LinkRewrites           map[string]string `json:"linkRewrites,omitempty"`
	MetaTitles             map[string]string `json:"metaTitles,omitempty"`
	MetaDescriptions       map[string]string `json:"metaDescriptions,omitempty"`
	RedirectType           *string           `json:"redirectType,omitempty"`
	RedirectTarget         *int              `json:"redirectTarget,omitempty"`
	ShopIDs                []int             `json:"shopIds,omitempty"`
}

// CategoryRepository defines the outbound port for PrestaShop category operations.
type CategoryRepository interface {
	ListCategories(ctx context.Context, params domain.ListParams) (domain.PaginatedResponse[CategorySummary], error)
	GetCategory(ctx context.Context, categoryID int) (Category, error)
	CreateCategory(ctx context.Context, input CreateCategoryInput) (Category, error)
	UpdateCategory(ctx context.Context, categoryID int, input UpdateCategoryInput) (Category, error)
	SetCategoryStatus(ctx context.Context, categoryID int, enabled bool) (Category, error)
	DeleteCategory(ctx context.Context, categoryID int, mode CategoryDeleteMode) error
}
