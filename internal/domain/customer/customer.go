package customer

import (
	"context"
	"encoding/json"

	"mcp-prestashop/internal/domain"
)

// DeleteMethod defines how PrestaShop handles customer deletion with respect to re-registration.
type DeleteMethod string

const (
	DeleteMethodAllowRegistrationAfter DeleteMethod = "allow_registration_after"
	DeleteMethodDenyRegistrationAfter  DeleteMethod = "deny_registration_after"
)

// IsValid reports whether the delete method matches a supported PrestaShop 9 enum value.
func (m DeleteMethod) IsValid() bool {
	switch m {
	case DeleteMethodAllowRegistrationAfter, DeleteMethodDenyRegistrationAfter:
		return true
	default:
		return false
	}
}

// CustomerSummary represents an item returned by GET /customers.
type CustomerSummary struct {
	CustomerID              int            `json:"customerId"`
	SocialTitle             string         `json:"socialTitle,omitempty"`
	FirstName               string         `json:"firstName"`
	LastName                string         `json:"lastName"`
	Email                   string         `json:"email"`
	CompanyName             string         `json:"companyName,omitempty"`
	TotalSpent              domain.Decimal `json:"totalSpent"`
	Enabled                 bool           `json:"enabled"`
	NewsletterSubscribed    bool           `json:"newsletterSubscribed"`
	PartnerOffersSubscribed bool           `json:"partnerOffersSubscribed"`
	DefaultGroupName        string         `json:"defaultGroupName,omitempty"`
	ShopName                string         `json:"shopName,omitempty"`
	DateAdd                 string         `json:"dateAdd,omitempty"`
	LastVisitDate           string         `json:"lastVisitDate,omitempty"`
}

// FoundCustomer represents an item returned by GET /customers/search.
type FoundCustomer struct {
	CustomerID int    `json:"customerId"`
	FirstName  string `json:"firstName"`
	LastName   string `json:"lastName"`
	Email      string `json:"email"`
	Birthday   string `json:"birthday,omitempty"`
	Enabled    bool   `json:"enabled"`
}

// Customer represents the full PrestaShop 9 customer resource.
type Customer struct {
	CustomerID               int             `json:"customerId"`
	FirstName                string          `json:"firstName"`
	LastName                 string          `json:"lastName"`
	Email                    string          `json:"email"`
	DefaultGroupID           int             `json:"defaultGroupId"`
	GroupIDs                 []int           `json:"groupIds,omitempty"`
	GenderID                 *int            `json:"genderId,omitempty"`
	Enabled                  bool            `json:"enabled"`
	NewsletterSubscribed     bool            `json:"newsletterSubscribed"`
	PartnerOffersSubscribed  bool            `json:"partnerOffersSubscribed"`
	Birthday                 string          `json:"birthday,omitempty"`
	CompanyName              string          `json:"companyName,omitempty"`
	SiretCode                string          `json:"siretCode,omitempty"`
	ApeCode                  string          `json:"apeCode,omitempty"`
	Website                  string          `json:"website,omitempty"`
	AllowedOutstandingAmount *domain.Decimal `json:"allowedOutstandingAmount,omitempty"`
	MaxPaymentDays           *int            `json:"maxPaymentDays,omitempty"`
	RiskID                   *int            `json:"riskId,omitempty"`
	Guest                    bool            `json:"guest"`
}

// CustomerDetails represents the rich overview returned by GET /customers/{customerId}/details
// (PrestaShop >= 9.2.2). Unknown sections are preserved in Extra for forward compatibility.
type CustomerDetails struct {
	CustomerID                 int            `json:"customerId,omitempty"`
	GeneralInformation         map[string]any `json:"generalInformation,omitempty"`
	OrdersInformation          map[string]any `json:"ordersInformation,omitempty"`
	CartsInformation           map[string]any `json:"cartsInformation,omitempty"`
	AddressesInformation       any            `json:"addressesInformation,omitempty"`
	GroupsInformation          any            `json:"groupsInformation,omitempty"`
	MessagesInformation        any            `json:"messagesInformation,omitempty"`
	VouchersInformation        any            `json:"vouchersInformation,omitempty"`
	ViewedProductsInformation  any            `json:"viewedProductsInformation,omitempty"`
	LastConnectionsInformation any            `json:"lastConnectionsInformation,omitempty"`
	Extra                      map[string]any `json:"extra,omitempty"`
}

// UnmarshalJSON decodes known customer detail fields and preserves any additional sections in Extra.
func (d *CustomerDetails) UnmarshalJSON(data []byte) error {
	type alias CustomerDetails
	var decoded alias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err == nil {
		known := map[string]struct{}{
			"customerId":                 {},
			"generalInformation":         {},
			"ordersInformation":          {},
			"cartsInformation":           {},
			"addressesInformation":       {},
			"groupsInformation":          {},
			"messagesInformation":        {},
			"vouchersInformation":        {},
			"viewedProductsInformation":  {},
			"lastConnectionsInformation": {},
			"extra":                      {},
		}
		for k, v := range raw {
			if _, ok := known[k]; !ok {
				if decoded.Extra == nil {
					decoded.Extra = make(map[string]any)
				}
				decoded.Extra[k] = v
			}
		}
	}

	*d = CustomerDetails(decoded)
	return nil
}

// CreateCustomerInput is the payload for POST /customers.
type CreateCustomerInput struct {
	FirstName               string  `json:"firstName"`
	LastName                string  `json:"lastName"`
	Email                   string  `json:"email"`
	Password                string  `json:"password"`
	DefaultGroupID          int     `json:"defaultGroupId"`
	GroupIDs                []int   `json:"groupIds"`
	GenderID                *int    `json:"genderId,omitempty"`
	Enabled                 *bool   `json:"enabled,omitempty"`
	NewsletterSubscribed    *bool   `json:"newsletterSubscribed,omitempty"`
	PartnerOffersSubscribed *bool   `json:"partnerOffersSubscribed,omitempty"`
	Birthday                *string `json:"birthday,omitempty"`
	CompanyName             *string `json:"companyName,omitempty"`
	Website                 *string `json:"website,omitempty"`
}

// UpdateCustomerInput is the partial payload for PATCH /customers/{customerId}.
type UpdateCustomerInput struct {
	FirstName                *string  `json:"firstName,omitempty"`
	LastName                 *string  `json:"lastName,omitempty"`
	Email                    *string  `json:"email,omitempty"`
	Password                 *string  `json:"password,omitempty"`
	DefaultGroupID           *int     `json:"defaultGroupId,omitempty"`
	GroupIDs                 []int    `json:"groupIds,omitempty"`
	GenderID                 *int     `json:"genderId,omitempty"`
	Enabled                  *bool    `json:"enabled,omitempty"`
	NewsletterSubscribed     *bool    `json:"newsletterSubscribed,omitempty"`
	PartnerOffersSubscribed  *bool    `json:"partnerOffersSubscribed,omitempty"`
	Birthday                 *string  `json:"birthday,omitempty"`
	CompanyName              *string  `json:"companyName,omitempty"`
	SiretCode                *string  `json:"siretCode,omitempty"`
	ApeCode                  *string  `json:"apeCode,omitempty"`
	Website                  *string  `json:"website,omitempty"`
	AllowedOutstandingAmount *float64 `json:"allowedOutstandingAmount,omitempty"`
	MaxPaymentDays           *int     `json:"maxPaymentDays,omitempty"`
	RiskID                   *int     `json:"riskId,omitempty"`
}

// Repository defines the outbound port for PrestaShop customer operations.
type Repository interface {
	ListCustomers(ctx context.Context, params domain.ListParams) (domain.PaginatedResponse[CustomerSummary], error)
	SearchCustomers(ctx context.Context, phrases []string) ([]FoundCustomer, error)
	GetCustomer(ctx context.Context, customerID int) (Customer, error)
	GetCustomerDetails(ctx context.Context, customerID int) (CustomerDetails, error)
	CreateCustomer(ctx context.Context, input CreateCustomerInput) (Customer, error)
	UpdateCustomer(ctx context.Context, customerID int, input UpdateCustomerInput) (Customer, error)
	DeleteCustomer(ctx context.Context, customerID int, method DeleteMethod) error
}
