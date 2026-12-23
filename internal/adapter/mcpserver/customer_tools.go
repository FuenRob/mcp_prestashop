package mcpserver

import (
	"context"
	"fmt"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-prestashop/internal/domain"
	"mcp-prestashop/internal/domain/customer"
)

type searchCustomersInput struct {
	Phrases []string `json:"phrases" jsonschema:"One or more search terms matching customer name, email, or ID"`
	ShopContextInput
}

type searchCustomersOutput struct {
	Count int                      `json:"count"`
	Items []customer.FoundCustomer `json:"items"`
}

type customerIDInput struct {
	CustomerID int `json:"customerId" jsonschema:"PrestaShop numeric customer ID"`
	ShopContextInput
}

type createCustomerInput struct {
	FirstName               string  `json:"firstName" jsonschema:"Customer first name"`
	LastName                string  `json:"lastName" jsonschema:"Customer last name"`
	Email                   string  `json:"email" jsonschema:"Customer email address"`
	Password                string  `json:"password" jsonschema:"Customer account password"`
	DefaultGroupID          int     `json:"defaultGroupId" jsonschema:"Default customer group ID (typically 3 for Customer)"`
	GroupIDs                []int   `json:"groupIds,omitempty" jsonschema:"Customer group IDs (defaults to [defaultGroupId] if omitted)"`
	GenderID                *int    `json:"genderId,omitempty" jsonschema:"Social title / gender ID"`
	Enabled                 *bool   `json:"enabled,omitempty" jsonschema:"Whether the customer account is active"`
	NewsletterSubscribed    *bool   `json:"newsletterSubscribed,omitempty" jsonschema:"Whether subscribed to the store newsletter"`
	PartnerOffersSubscribed *bool   `json:"partnerOffersSubscribed,omitempty" jsonschema:"Whether subscribed to partner offers"`
	Birthday                *string `json:"birthday,omitempty" jsonschema:"Customer birthday in YYYY-MM-DD format"`
	CompanyName             *string `json:"companyName,omitempty" jsonschema:"Company name for B2B accounts"`
	Website                 *string `json:"website,omitempty" jsonschema:"Customer website URL"`
	ShopContextInput
	DryRunInput
}

type updateCustomerInput struct {
	CustomerID               int      `json:"customerId" jsonschema:"PrestaShop numeric customer ID to update"`
	FirstName                *string  `json:"firstName,omitempty" jsonschema:"Customer first name"`
	LastName                 *string  `json:"lastName,omitempty" jsonschema:"Customer last name"`
	Email                    *string  `json:"email,omitempty" jsonschema:"Customer email address"`
	Password                 *string  `json:"password,omitempty" jsonschema:"New customer account password"`
	DefaultGroupID           *int     `json:"defaultGroupId,omitempty" jsonschema:"Default customer group ID"`
	GroupIDs                 []int    `json:"groupIds,omitempty" jsonschema:"Customer group IDs"`
	GenderID                 *int     `json:"genderId,omitempty" jsonschema:"Social title / gender ID"`
	Enabled                  *bool    `json:"enabled,omitempty" jsonschema:"Whether the customer account is active"`
	NewsletterSubscribed     *bool    `json:"newsletterSubscribed,omitempty" jsonschema:"Whether subscribed to the newsletter"`
	PartnerOffersSubscribed  *bool    `json:"partnerOffersSubscribed,omitempty" jsonschema:"Whether subscribed to partner offers"`
	Birthday                 *string  `json:"birthday,omitempty" jsonschema:"Customer birthday in YYYY-MM-DD format"`
	CompanyName              *string  `json:"companyName,omitempty" jsonschema:"Company name"`
	SiretCode                *string  `json:"siretCode,omitempty" jsonschema:"B2B SIRET registration code"`
	ApeCode                  *string  `json:"apeCode,omitempty" jsonschema:"B2B APE business code"`
	Website                  *string  `json:"website,omitempty" jsonschema:"Customer website URL"`
	AllowedOutstandingAmount *float64 `json:"allowedOutstandingAmount,omitempty" jsonschema:"B2B maximum allowed outstanding amount"`
	MaxPaymentDays           *int     `json:"maxPaymentDays,omitempty" jsonschema:"B2B maximum payment days"`
	RiskID                   *int     `json:"riskId,omitempty" jsonschema:"B2B risk rating ID"`
	ShopContextInput
	DryRunInput
}

type deleteCustomerInput struct {
	CustomerID   int    `json:"customerId" jsonschema:"PrestaShop numeric customer ID to delete"`
	DeleteMethod string `json:"deleteMethod" jsonschema:"Deletion policy: allow_registration_after or deny_registration_after"`
	ShopContextInput
	DryRunInput
}

func registerCustomerTools(server *mcp.Server, svc *customer.Service, opts Options) {
	readOnly := opts.ReadOnly || svc.ReadOnly()
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_customers",
		Description: "List customers from PrestaShop 9 with optional pagination, sorting, and filters.",
		Annotations: readAnnotations("List Customers"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ListInput) (*mcp.CallToolResult, domain.PaginatedResponse[customer.CustomerSummary], error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, domain.PaginatedResponse[customer.CustomerSummary]{}, err
		}
		res, err := svc.ListCustomers(ctx, in.toDomain())
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "search_customers",
		Description: "Search PrestaShop 9 customers by one or more phrases (name, email, or ID).",
		Annotations: readAnnotations("Search Customers"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in searchCustomersInput) (*mcp.CallToolResult, searchCustomersOutput, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, searchCustomersOutput{}, err
		}
		items, err := svc.SearchCustomers(ctx, in.Phrases)
		if err != nil {
			return nil, searchCustomersOutput{}, err
		}
		return nil, searchCustomersOutput{Count: len(items), Items: items}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_customer",
		Description: "Retrieve a PrestaShop 9 customer profile by customerId.",
		Annotations: readAnnotations("Get Customer"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in customerIDInput) (*mcp.CallToolResult, customer.Customer, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, customer.Customer{}, err
		}
		res, err := svc.GetCustomer(ctx, in.CustomerID)
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_customer_details",
		Description: "Retrieve extended customer overview details (general info, orders summary, carts, addresses, vouchers). Requires PrestaShop >= 9.2.2.",
		Annotations: readAnnotations("Get Customer Details"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in customerIDInput) (*mcp.CallToolResult, customer.CustomerDetails, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, customer.CustomerDetails{}, err
		}
		res, err := svc.GetCustomerDetails(ctx, in.CustomerID)
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_customer",
		Description: "Create a new customer account in PrestaShop 9.",
		Annotations: createAnnotations("Create Customer"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in createCustomerInput) (*mcp.CallToolResult, any, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, nil, err
		}
		if readOnly {
			return nil, nil, domain.ErrReadOnlyMode
		}
		payload, err := customer.ValidateCreateInput(customer.CreateCustomerInput{
			FirstName:               in.FirstName,
			LastName:                in.LastName,
			Email:                   in.Email,
			Password:                in.Password,
			DefaultGroupID:          in.DefaultGroupID,
			GroupIDs:                in.GroupIDs,
			GenderID:                in.GenderID,
			Enabled:                 in.Enabled,
			NewsletterSubscribed:    in.NewsletterSubscribed,
			PartnerOffersSubscribed: in.PartnerOffersSubscribed,
			Birthday:                in.Birthday,
			CompanyName:             in.CompanyName,
			Website:                 in.Website,
		})
		if err != nil {
			return nil, nil, err
		}
		if in.Effective(opts.DefaultDryRun) {
			return nil, newDryRunOutput(ctx, "create_customer", http.MethodPost, "/customers", payload), nil
		}
		res, err := svc.CreateCustomer(ctx, payload)
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "update_customer",
		Description: "Partially update an existing PrestaShop 9 customer account. Only provided fields are modified.",
		Annotations: updateAnnotations("Update Customer", true),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in updateCustomerInput) (*mcp.CallToolResult, any, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, nil, err
		}
		if readOnly {
			return nil, nil, domain.ErrReadOnlyMode
		}
		payload := customer.UpdateCustomerInput{
			FirstName:                in.FirstName,
			LastName:                 in.LastName,
			Email:                    in.Email,
			Password:                 in.Password,
			DefaultGroupID:           in.DefaultGroupID,
			GroupIDs:                 in.GroupIDs,
			GenderID:                 in.GenderID,
			Enabled:                  in.Enabled,
			NewsletterSubscribed:     in.NewsletterSubscribed,
			PartnerOffersSubscribed:  in.PartnerOffersSubscribed,
			Birthday:                 in.Birthday,
			CompanyName:              in.CompanyName,
			SiretCode:                in.SiretCode,
			ApeCode:                  in.ApeCode,
			Website:                  in.Website,
			AllowedOutstandingAmount: in.AllowedOutstandingAmount,
			MaxPaymentDays:           in.MaxPaymentDays,
			RiskID:                   in.RiskID,
		}
		if err := customer.ValidateUpdateInput(in.CustomerID, payload); err != nil {
			return nil, nil, err
		}
		if in.Effective(opts.DefaultDryRun) {
			return nil, newDryRunOutput(ctx, "update_customer", http.MethodPatch, fmt.Sprintf("/customers/%d", in.CustomerID), payload), nil
		}
		res, err := svc.UpdateCustomer(ctx, in.CustomerID, payload)
		return nil, res, err
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_customer",
		Description: "Delete a PrestaShop 9 customer account using allow_registration_after or deny_registration_after.",
		Annotations: deleteAnnotations("Delete Customer"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in deleteCustomerInput) (*mcp.CallToolResult, any, error) {
		ctx, err := in.Apply(ctx)
		if err != nil {
			return nil, nil, err
		}
		if readOnly {
			return nil, nil, domain.ErrReadOnlyMode
		}
		method := customer.DeleteMethod(in.DeleteMethod)
		if err := customer.ValidateDeleteInput(in.CustomerID, method); err != nil {
			return nil, nil, err
		}
		if in.Effective(opts.DefaultDryRun) {
			payload := struct {
				DeleteMethod customer.DeleteMethod `json:"deleteMethod"`
			}{DeleteMethod: method}
			return nil, newDryRunOutput(ctx, "delete_customer", http.MethodDelete, fmt.Sprintf("/customers/%d", in.CustomerID), payload), nil
		}
		if err := svc.DeleteCustomer(ctx, in.CustomerID, method); err != nil {
			return nil, nil, err
		}
		return nil, DeleteOutput{Deleted: true, Resource: "customer", ID: in.CustomerID, Mode: in.DeleteMethod}, nil
	})
}
