package mcpserver

import (
	"context"
	"fmt"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-prestashop/internal/domain"
	"mcp-prestashop/internal/domain/catalog"
)

type searchProductsInput struct {
	Phrase       string `json:"phrase" jsonschema:"Search text to match product names or references"`
	ISOCode      string `json:"isoCode" jsonschema:"Language ISO code for localized search (e.g., en-US or en)"`
	ResultsLimit int    `json:"resultsLimit,omitempty" jsonschema:"Maximum number of search results to return (default: 20)"`
	OrderID      *int   `json:"orderId,omitempty" jsonschema:"Optional order ID context for pricing or currency resolution"`
	ShopContextInput
}

type searchProductsOutput struct {
	Count int                    `json:"count"`
	Items []catalog.FoundProduct `json:"items"`
}

type productIDInput struct {
	ProductID int `json:"productId" jsonschema:"PrestaShop numeric product ID"`
	ShopContextInput
}

type deleteProductInput struct {
	ProductID int `json:"productId" jsonschema:"PrestaShop numeric product ID"`
	ShopContextInput
	DryRunInput
}

type createProductInput struct {
	Type              string            `json:"type,omitempty" jsonschema:"Product type (e.g., standard, pack, virtual, combinations; default: standard)"`
	Names             map[string]string `json:"names" jsonschema:"Localized product names keyed by locale code (e.g., {\"en-US\": \"Classic Mug\"})"`
	Enabled           *bool             `json:"enabled,omitempty" jsonschema:"Whether the product is active in the catalog"`
	PriceTaxExcluded  *float64          `json:"priceTaxExcluded,omitempty" jsonschema:"Product price excluding tax"`
	TaxRulesGroupID   *int              `json:"taxRulesGroupId,omitempty" jsonschema:"Tax rules group ID"`
	Reference         *string           `json:"reference,omitempty" jsonschema:"Product SKU or reference code"`
	Descriptions      map[string]string `json:"descriptions,omitempty" jsonschema:"Localized full product descriptions keyed by locale code"`
	ShortDescriptions map[string]string `json:"shortDescriptions,omitempty" jsonschema:"Localized short product descriptions keyed by locale code"`
	Quantity          *int              `json:"quantity,omitempty" jsonschema:"Initial stock quantity"`
	DefaultCategoryID *int              `json:"defaultCategoryId,omitempty" jsonschema:"Default category ID"`
	Categories        []int             `json:"categories,omitempty" jsonschema:"Associated category IDs"`
	ShopIDs           []int             `json:"shopIds,omitempty" jsonschema:"Target shop IDs for multistore"`
	MetaTitles        map[string]string `json:"metaTitles,omitempty" jsonschema:"Localized SEO meta titles keyed by locale code"`
	MetaDescriptions  map[string]string `json:"metaDescriptions,omitempty" jsonschema:"Localized SEO meta descriptions keyed by locale code"`
	LinkRewrites      map[string]string `json:"linkRewrites,omitempty" jsonschema:"Localized URL slugs keyed by locale code"`
	Visibility        *string           `json:"visibility,omitempty" jsonschema:"Product visibility (both, catalog, search, none)"`
	Condition         *string           `json:"condition,omitempty" jsonschema:"Product condition (new, used, refurbished)"`
	AvailableForOrder *bool             `json:"availableForOrder,omitempty" jsonschema:"Whether customers can order the product"`
	ShowPrice         *bool             `json:"showPrice,omitempty" jsonschema:"Whether to display the product price"`
	ShopContextInput
	DryRunInput
}

type updateProductInput struct {
	ProductID            int               `json:"productId" jsonschema:"PrestaShop numeric product ID to update"`
	Enabled              *bool             `json:"enabled,omitempty" jsonschema:"Whether the product is active"`
	Names                map[string]string `json:"names,omitempty" jsonschema:"Localized product names keyed by locale code"`
	Descriptions         map[string]string `json:"descriptions,omitempty" jsonschema:"Localized full product descriptions keyed by locale code"`
	ShortDescriptions    map[string]string `json:"shortDescriptions,omitempty" jsonschema:"Localized short product descriptions keyed by locale code"`
	PriceTaxExcluded     *float64          `json:"priceTaxExcluded,omitempty" jsonschema:"Product price excluding tax"`
	TaxRulesGroupID      *int              `json:"taxRulesGroupId,omitempty" jsonschema:"Tax rules group ID"`
	OnSale               *bool             `json:"onSale,omitempty" jsonschema:"Whether the on-sale badge is enabled"`
	WholesalePrice       *float64          `json:"wholesalePrice,omitempty" jsonschema:"Wholesale cost price"`
	Visibility           *string           `json:"visibility,omitempty" jsonschema:"Product visibility (both, catalog, search, none)"`
	AvailableForOrder    *bool             `json:"availableForOrder,omitempty" jsonschema:"Whether customers can order the product"`
	OnlineOnly           *bool             `json:"onlineOnly,omitempty" jsonschema:"Whether the product is sold online only"`
	ShowPrice            *bool             `json:"showPrice,omitempty" jsonschema:"Whether to display the product price"`
	Condition            *string           `json:"condition,omitempty" jsonschema:"Product condition (new, used, refurbished)"`
	ManufacturerID       *int              `json:"manufacturerId,omitempty" jsonschema:"Brand/manufacturer ID"`
	Reference            *string           `json:"reference,omitempty" jsonschema:"Product SKU or reference code"`
	ISBN                 *string           `json:"isbn,omitempty" jsonschema:"ISBN code"`
	UPC                  *string           `json:"upc,omitempty" jsonschema:"UPC barcode"`
	GTIN                 *string           `json:"gtin,omitempty" jsonschema:"GTIN / EAN-13 barcode"`
	MPN                  *string           `json:"mpn,omitempty" jsonschema:"Manufacturer Part Number"`
	Quantity             *int              `json:"quantity,omitempty" jsonschema:"Absolute stock quantity"`
	MinimalQuantity      *int              `json:"minimalQuantity,omitempty" jsonschema:"Minimum order quantity"`
	LowStockThreshold    *int              `json:"lowStockThreshold,omitempty" jsonschema:"Low stock alert threshold"`
	LowStockAlertEnabled *bool             `json:"lowStockAlertEnabled,omitempty" jsonschema:"Whether low stock email alerts are enabled"`
	Location             *string           `json:"location,omitempty" jsonschema:"Warehouse shelf or bin location"`
	DefaultCategoryID    *int              `json:"defaultCategoryId,omitempty" jsonschema:"Default category ID"`
	Categories           []int             `json:"categories,omitempty" jsonschema:"Associated category IDs"`
	ShopIDs              []int             `json:"shopIds,omitempty" jsonschema:"Target shop IDs"`
	MetaTitles           map[string]string `json:"metaTitles,omitempty" jsonschema:"Localized SEO meta titles"`
	MetaDescriptions     map[string]string `json:"metaDescriptions,omitempty" jsonschema:"Localized SEO meta descriptions"`
	LinkRewrites         map[string]string `json:"linkRewrites,omitempty" jsonschema:"Localized URL slugs"`
	ShopContextInput
	DryRunInput
}

type updateProductStockInput struct {
	ProductID      int     `json:"productId" jsonschema:"PrestaShop numeric product ID"`
	DeltaQuantity  *int    `json:"deltaQuantity,omitempty" jsonschema:"Relative stock adjustment (positive to add, negative to subtract)"`
	OutOfStockType *int    `json:"outOfStockType,omitempty" jsonschema:"Out-of-stock behavior (0: deny orders, 1: allow orders, 2: use default)"`
	Location       *string `json:"location,omitempty" jsonschema:"Warehouse location string"`
	ShopContextInput
	DryRunInput
}

type categoryIDInput struct {
	CategoryID int `json:"categoryId" jsonschema:"PrestaShop numeric category ID"`
	ShopContextInput
}

type createCategoryInput struct {
	Names                  map[string]string `json:"names" jsonschema:"Localized category names keyed by locale code (e.g., {\"en-US\": \"Accessories\"})"`
	ParentCategoryID       int               `json:"parentCategoryId" jsonschema:"Numeric ID of the parent category (e.g., 2 for Home)"`
	Enabled                *bool             `json:"enabled,omitempty" jsonschema:"Whether the category is active"`
	Descriptions           map[string]string `json:"descriptions,omitempty" jsonschema:"Localized category descriptions"`
	AdditionalDescriptions map[string]string `json:"additionalDescriptions,omitempty" jsonschema:"Localized additional category descriptions"`
	LinkRewrites           map[string]string `json:"linkRewrites,omitempty" jsonschema:"Localized URL slugs"`
	MetaTitles             map[string]string `json:"metaTitles,omitempty" jsonschema:"Localized SEO meta titles"`
	MetaDescriptions       map[string]string `json:"metaDescriptions,omitempty" jsonschema:"Localized SEO meta descriptions"`
	ShopIDs                []int             `json:"shopIds,omitempty" jsonschema:"Target shop IDs for multistore"`
	ShopContextInput
	DryRunInput
}

type updateCategoryInput struct {
	CategoryID             int               `json:"categoryId" jsonschema:"PrestaShop numeric category ID to update"`
	Names                  map[string]string `json:"names,omitempty" jsonschema:"Localized category names keyed by locale code"`
	ParentCategoryID       *int              `json:"parentCategoryId,omitempty" jsonschema:"Numeric ID of the parent category"`
	Enabled                *bool             `json:"enabled,omitempty" jsonschema:"Whether the category is active"`
	Descriptions           map[string]string `json:"descriptions,omitempty" jsonschema:"Localized category descriptions"`
	AdditionalDescriptions map[string]string `json:"additionalDescriptions,omitempty" jsonschema:"Localized additional category descriptions"`
	LinkRewrites           map[string]string `json:"linkRewrites,omitempty" jsonschema:"Localized URL slugs"`
	MetaTitles             map[string]string `json:"metaTitles,omitempty" jsonschema:"Localized SEO meta titles"`
	MetaDescriptions       map[string]string `json:"metaDescriptions,omitempty" jsonschema:"Localized SEO meta descriptions"`
	RedirectType           *string           `json:"redirectType,omitempty" jsonschema:"Redirect type when category is disabled"`
	RedirectTarget         *int              `json:"redirectTarget,omitempty" jsonschema:"Target ID for redirection"`
	ShopIDs                []int             `json:"shopIds,omitempty" jsonschema:"Target shop IDs"`
	ShopContextInput
	DryRunInput
}

type setCategoryStatusInput struct {
	CategoryID int  `json:"categoryId" jsonschema:"PrestaShop numeric category ID"`
	Enabled    bool `json:"enabled" jsonschema:"Target active status (true to enable, false to disable)"`
	ShopContextInput
	DryRunInput
}

type deleteCategoryInput struct {
	CategoryID int    `json:"categoryId" jsonschema:"PrestaShop numeric category ID to delete"`
	Mode       string `json:"mode" jsonschema:"How to handle associated products: associate_and_disable, associate_only, or remove_associated"`
	ShopContextInput
	DryRunInput
}

func registerCatalogTools(server *mcp.Server, svc *catalog.Service, opts Options) {
	readOnly := opts.ReadOnly || svc.ReadOnly()
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_products",
		Description: "List products from the PrestaShop 9 catalog with optional pagination, sorting, and filters.",
		Annotations: readAnnotations("List Products"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ListInput) (*mcp.CallToolResult, domain.PaginatedResponse[catalog.ProductSummary], error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, domain.PaginatedResponse[catalog.ProductSummary]{}, err
		}
		res, err := svc.ListProducts(ctx, in.toDomain())
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "search_products",
		Description: "Search PrestaShop 9 products by phrase and language ISO code.",
		Annotations: readAnnotations("Search Products"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in searchProductsInput) (*mcp.CallToolResult, searchProductsOutput, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, searchProductsOutput{}, err
		}
		items, err := svc.SearchProducts(ctx, catalog.ProductSearchParams{
			Phrase:       in.Phrase,
			ISOCode:      in.ISOCode,
			ResultsLimit: in.ResultsLimit,
			OrderID:      in.OrderID,
		})
		if err != nil {
			return nil, searchProductsOutput{}, err
		}
		return nil, searchProductsOutput{Count: len(items), Items: items}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_product",
		Description: "Retrieve full details for a single PrestaShop 9 product by its productId.",
		Annotations: readAnnotations("Get Product"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in productIDInput) (*mcp.CallToolResult, catalog.Product, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, catalog.Product{}, err
		}
		res, err := svc.GetProduct(ctx, in.ProductID)
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_product",
		Description: "Create a new product in the PrestaShop 9 catalog.",
		Annotations: createAnnotations("Create Product"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in createProductInput) (*mcp.CallToolResult, any, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, nil, err
		}
		if readOnly {
			return nil, nil, domain.ErrReadOnlyMode
		}
		payload, err := catalog.ValidateCreateProductInput(catalog.CreateProductInput{
			Type:              in.Type,
			Names:             in.Names,
			Enabled:           in.Enabled,
			PriceTaxExcluded:  in.PriceTaxExcluded,
			TaxRulesGroupID:   in.TaxRulesGroupID,
			Reference:         in.Reference,
			Descriptions:      in.Descriptions,
			ShortDescriptions: in.ShortDescriptions,
			Quantity:          in.Quantity,
			DefaultCategoryID: in.DefaultCategoryID,
			Categories:        in.Categories,
			ShopIDs:           in.ShopIDs,
			MetaTitles:        in.MetaTitles,
			MetaDescriptions:  in.MetaDescriptions,
			LinkRewrites:      in.LinkRewrites,
			Visibility:        in.Visibility,
			Condition:         in.Condition,
			AvailableForOrder: in.AvailableForOrder,
			ShowPrice:         in.ShowPrice,
		})
		if err != nil {
			return nil, nil, err
		}
		if in.Effective(opts.DefaultDryRun) {
			return nil, newDryRunOutput(ctx, "create_product", http.MethodPost, "/products", payload), nil
		}
		res, err := svc.CreateProduct(ctx, payload)
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "update_product",
		Description: "Partially update an existing PrestaShop 9 product. Only provided fields are modified.",
		Annotations: updateAnnotations("Update Product", true),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in updateProductInput) (*mcp.CallToolResult, any, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, nil, err
		}
		if readOnly {
			return nil, nil, domain.ErrReadOnlyMode
		}
		payload := catalog.UpdateProductInput{
			Enabled:              in.Enabled,
			Names:                in.Names,
			Descriptions:         in.Descriptions,
			ShortDescriptions:    in.ShortDescriptions,
			PriceTaxExcluded:     in.PriceTaxExcluded,
			TaxRulesGroupID:      in.TaxRulesGroupID,
			OnSale:               in.OnSale,
			WholesalePrice:       in.WholesalePrice,
			Visibility:           in.Visibility,
			AvailableForOrder:    in.AvailableForOrder,
			OnlineOnly:           in.OnlineOnly,
			ShowPrice:            in.ShowPrice,
			Condition:            in.Condition,
			ManufacturerID:       in.ManufacturerID,
			Reference:            in.Reference,
			ISBN:                 in.ISBN,
			UPC:                  in.UPC,
			GTIN:                 in.GTIN,
			MPN:                  in.MPN,
			Quantity:             in.Quantity,
			MinimalQuantity:      in.MinimalQuantity,
			LowStockThreshold:    in.LowStockThreshold,
			LowStockAlertEnabled: in.LowStockAlertEnabled,
			Location:             in.Location,
			DefaultCategoryID:    in.DefaultCategoryID,
			Categories:           in.Categories,
			ShopIDs:              in.ShopIDs,
			MetaTitles:           in.MetaTitles,
			MetaDescriptions:     in.MetaDescriptions,
			LinkRewrites:         in.LinkRewrites,
		}
		if err := catalog.ValidateUpdateProductInput(in.ProductID, payload); err != nil {
			return nil, nil, err
		}
		if in.Effective(opts.DefaultDryRun) {
			return nil, newDryRunOutput(ctx, "update_product", http.MethodPatch, fmt.Sprintf("/products/%d", in.ProductID), payload), nil
		}
		res, err := svc.UpdateProduct(ctx, in.ProductID, payload)
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "update_product_stock",
		Description: "Apply a relative stock quantity delta, out-of-stock rule, or warehouse location update for a product. Requires PrestaShop >= 9.2.0.",
		Annotations: updateAnnotations("Update Product Stock", false),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in updateProductStockInput) (*mcp.CallToolResult, any, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, nil, err
		}
		if readOnly {
			return nil, nil, domain.ErrReadOnlyMode
		}
		payload := catalog.UpdateProductStockInput{
			DeltaQuantity:  in.DeltaQuantity,
			OutOfStockType: in.OutOfStockType,
			Location:       in.Location,
		}
		if err := catalog.ValidateUpdateProductStockInput(in.ProductID, payload); err != nil {
			return nil, nil, err
		}
		if in.Effective(opts.DefaultDryRun) {
			return nil, newDryRunOutput(ctx, "update_product_stock", http.MethodPatch, fmt.Sprintf("/products/%d/stock", in.ProductID), payload), nil
		}
		res, err := svc.UpdateProductStock(ctx, in.ProductID, payload)
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_product",
		Description: "Permanently delete a product from PrestaShop 9 by its productId.",
		Annotations: deleteAnnotations("Delete Product"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in deleteProductInput) (*mcp.CallToolResult, any, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, nil, err
		}
		if readOnly {
			return nil, nil, domain.ErrReadOnlyMode
		}
		if err := catalog.ValidateDeleteProductInput(in.ProductID); err != nil {
			return nil, nil, err
		}
		if in.Effective(opts.DefaultDryRun) {
			return nil, newDryRunOutput(ctx, "delete_product", http.MethodDelete, fmt.Sprintf("/products/%d", in.ProductID), nil), nil
		}
		if err := svc.DeleteProduct(ctx, in.ProductID); err != nil {
			return nil, nil, err
		}
		return nil, DeleteOutput{Deleted: true, Resource: "product", ID: in.ProductID}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_categories",
		Description: "List categories from PrestaShop 9 with optional pagination, sorting, and filters.",
		Annotations: readAnnotations("List Categories"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ListInput) (*mcp.CallToolResult, domain.PaginatedResponse[catalog.CategorySummary], error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, domain.PaginatedResponse[catalog.CategorySummary]{}, err
		}
		res, err := svc.ListCategories(ctx, in.toDomain())
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_category",
		Description: "Retrieve full details for a single PrestaShop 9 category by its categoryId.",
		Annotations: readAnnotations("Get Category"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in categoryIDInput) (*mcp.CallToolResult, catalog.Category, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, catalog.Category{}, err
		}
		res, err := svc.GetCategory(ctx, in.CategoryID)
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_category",
		Description: "Create a new category in PrestaShop 9 under a specified parent category.",
		Annotations: createAnnotations("Create Category"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in createCategoryInput) (*mcp.CallToolResult, any, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, nil, err
		}
		if readOnly {
			return nil, nil, domain.ErrReadOnlyMode
		}
		payload := catalog.CreateCategoryInput{
			Names:                  in.Names,
			ParentCategoryID:       in.ParentCategoryID,
			Enabled:                in.Enabled,
			Descriptions:           in.Descriptions,
			AdditionalDescriptions: in.AdditionalDescriptions,
			LinkRewrites:           in.LinkRewrites,
			MetaTitles:             in.MetaTitles,
			MetaDescriptions:       in.MetaDescriptions,
			ShopIDs:                in.ShopIDs,
		}
		if err := catalog.ValidateCreateCategoryInput(payload); err != nil {
			return nil, nil, err
		}
		if in.Effective(opts.DefaultDryRun) {
			return nil, newDryRunOutput(ctx, "create_category", http.MethodPost, "/categories", payload), nil
		}
		res, err := svc.CreateCategory(ctx, payload)
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "update_category",
		Description: "Partially update an existing PrestaShop 9 category. Only provided fields are modified.",
		Annotations: updateAnnotations("Update Category", true),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in updateCategoryInput) (*mcp.CallToolResult, any, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, nil, err
		}
		if readOnly {
			return nil, nil, domain.ErrReadOnlyMode
		}
		payload := catalog.UpdateCategoryInput{
			Names:                  in.Names,
			ParentCategoryID:       in.ParentCategoryID,
			Enabled:                in.Enabled,
			Descriptions:           in.Descriptions,
			AdditionalDescriptions: in.AdditionalDescriptions,
			LinkRewrites:           in.LinkRewrites,
			MetaTitles:             in.MetaTitles,
			MetaDescriptions:       in.MetaDescriptions,
			RedirectType:           in.RedirectType,
			RedirectTarget:         in.RedirectTarget,
			ShopIDs:                in.ShopIDs,
		}
		if err := catalog.ValidateUpdateCategoryInput(in.CategoryID, payload); err != nil {
			return nil, nil, err
		}
		if in.Effective(opts.DefaultDryRun) {
			return nil, newDryRunOutput(ctx, "update_category", http.MethodPatch, fmt.Sprintf("/categories/%d", in.CategoryID), payload), nil
		}
		res, err := svc.UpdateCategory(ctx, in.CategoryID, payload)
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "set_category_status",
		Description: "Enable or disable a PrestaShop 9 category by its categoryId.",
		Annotations: updateAnnotations("Set Category Status", true),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in setCategoryStatusInput) (*mcp.CallToolResult, any, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, nil, err
		}
		if readOnly {
			return nil, nil, domain.ErrReadOnlyMode
		}
		if err := catalog.ValidateSetCategoryStatusInput(in.CategoryID); err != nil {
			return nil, nil, err
		}
		if in.Effective(opts.DefaultDryRun) {
			payload := struct {
				Enabled bool `json:"enabled"`
			}{Enabled: in.Enabled}
			return nil, newDryRunOutput(ctx, "set_category_status", http.MethodPatch, fmt.Sprintf("/categories/%d/status", in.CategoryID), payload), nil
		}
		res, err := svc.SetCategoryStatus(ctx, in.CategoryID, in.Enabled)
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_category",
		Description: "Delete a PrestaShop 9 category using one of the supported deletion modes: associate_and_disable, associate_only, or remove_associated.",
		Annotations: deleteAnnotations("Delete Category"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in deleteCategoryInput) (*mcp.CallToolResult, any, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, nil, err
		}
		if readOnly {
			return nil, nil, domain.ErrReadOnlyMode
		}
		mode := catalog.CategoryDeleteMode(in.Mode)
		if err := catalog.ValidateDeleteCategoryInput(in.CategoryID, mode); err != nil {
			return nil, nil, err
		}
		if in.Effective(opts.DefaultDryRun) {
			return nil, newDryRunOutput(ctx, "delete_category", http.MethodDelete, fmt.Sprintf("/categories/%d/%s", in.CategoryID, mode), nil), nil
		}
		if err := svc.DeleteCategory(ctx, in.CategoryID, mode); err != nil {
			return nil, nil, err
		}
		return nil, DeleteOutput{Deleted: true, Resource: "category", ID: in.CategoryID, Mode: in.Mode}, nil
	})
}
