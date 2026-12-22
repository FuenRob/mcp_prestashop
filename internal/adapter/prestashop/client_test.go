package prestashop

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"mcp-prestashop/internal/config"
	"mcp-prestashop/internal/domain"
	"mcp-prestashop/internal/domain/catalog"
	"mcp-prestashop/internal/domain/customer"
	"mcp-prestashop/internal/domain/order"
)

func newTestClient(baseURL string, scopes []string) *Client {
	return NewClient(config.Config{
		BaseURL:      baseURL,
		ClientID:     "test-client",
		ClientSecret: "test-secret",
		Scopes:       scopes,
		Timeout:      5 * time.Second,
	}, nil)
}

func TestAuthTokenFormEncodingAndCaching(t *testing.T) {
	t.Parallel()

	var tokenCalls atomic.Int32
	var apiCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/admin-api/access_token":
			tokenCalls.Add(1)
			if r.Method != http.MethodPost {
				t.Errorf("token method = %s, want POST", r.Method)
			}
			if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/x-www-form-urlencoded") {
				t.Errorf("Content-Type = %q, want application/x-www-form-urlencoded", ct)
			}
			if err := r.ParseForm(); err != nil {
				t.Fatalf("ParseForm: %v", err)
			}
			if got := r.Form.Get("grant_type"); got != "client_credentials" {
				t.Errorf("grant_type = %q, want client_credentials", got)
			}
			if got := r.Form.Get("client_id"); got != "test-client" {
				t.Errorf("client_id = %q, want test-client", got)
			}
			if got := r.Form.Get("client_secret"); got != "test-secret" {
				t.Errorf("client_secret = %q, want test-secret", got)
			}
			wantScopes := []string{"product_read", "customer_read"}
			if got := r.Form["scope[]"]; !reflect.DeepEqual(got, wantScopes) {
				t.Errorf("scope[] = %v, want %v", got, wantScopes)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"token_type":"Bearer","expires_in":3600,"access_token":"tok-1"}`))

		case "/admin-api/products/10":
			apiCalls.Add(1)
			if got := r.Header.Get("Authorization"); got != "Bearer tok-1" {
				t.Errorf("Authorization = %q, want Bearer tok-1", got)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"productId":10,"type":"standard","enabled":true,"priceTaxExcluded":"19.95","priceTaxIncluded":24.14}`))

		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := newTestClient(srv.URL, []string{"product_read", "customer_read"})
	repo := NewCatalogRepository(client)

	p1, err := repo.GetProduct(context.Background(), 10)
	if err != nil {
		t.Fatalf("first GetProduct: %v", err)
	}
	if p1.ProductID != 10 || p1.PriceTaxExcluded.Float64() != 19.95 || p1.PriceTaxIncluded.Float64() != 24.14 {
		t.Fatalf("unexpected product decoded: %+v", p1)
	}

	if _, err := repo.GetProduct(context.Background(), 10); err != nil {
		t.Fatalf("second GetProduct: %v", err)
	}

	if got := tokenCalls.Load(); got != 1 {
		t.Errorf("tokenCalls = %d, want 1 (token should be cached)", got)
	}
	if got := apiCalls.Load(); got != 2 {
		t.Errorf("apiCalls = %d, want 2", got)
	}
}

func TestAutoRefreshAndSingleRetryOn401(t *testing.T) {
	t.Parallel()

	var tokenCalls atomic.Int32
	var patchCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/admin-api/access_token":
			n := tokenCalls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			if n == 1 {
				_, _ = w.Write([]byte(`{"token_type":"Bearer","expires_in":3600,"access_token":"expired-token"}`))
			} else {
				_, _ = w.Write([]byte(`{"token_type":"Bearer","expires_in":3600,"access_token":"fresh-token"}`))
			}
		case "/admin-api/products/5":
			patchCalls.Add(1)
			bodyBytes, _ := io.ReadAll(r.Body)
			var payload map[string]any
			if err := json.Unmarshal(bodyBytes, &payload); err != nil {
				t.Fatalf("expected JSON body on retry, got err: %v", err)
			}
			if _, hasEnabled := payload["enabled"]; !hasEnabled || len(payload) != 1 {
				t.Errorf("expected partial PATCH with only enabled field, got %v", payload)
			}
			if r.Header.Get("Authorization") == "Bearer expired-token" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"message":"The resource owner or authorization server denied the request."}`))
				return
			}
			if got := r.Header.Get("Authorization"); got != "Bearer fresh-token" {
				t.Errorf("Authorization on retry = %q, want Bearer fresh-token", got)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"productId":5,"enabled":false}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := newTestClient(srv.URL, []string{"product_write"})
	repo := NewCatalogRepository(client)

	disabled := false
	prod, err := repo.UpdateProduct(context.Background(), 5, catalog.UpdateProductInput{Enabled: &disabled})
	if err != nil {
		t.Fatalf("UpdateProduct: %v", err)
	}
	if prod.ProductID != 5 || prod.Enabled {
		t.Errorf("unexpected updated product: %+v", prod)
	}
	if got := tokenCalls.Load(); got != 2 {
		t.Errorf("tokenCalls = %d, want 2", got)
	}
	if got := patchCalls.Load(); got != 2 {
		t.Errorf("patchCalls = %d, want 2", got)
	}
}

func TestCatalogRepositoryEndpoints(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/admin-api/access_token" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"token_type":"Bearer","expires_in":3600,"access_token":"tok"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/admin-api/products":
			q := r.URL.Query()
			if q.Get("limit") != "10" || q.Get("offset") != "20" || q.Get("orderBy") != "productId" || q.Get("sortOrder") != "desc" || q.Get("filters[name]") != "Mug" {
				t.Errorf("unexpected list query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"totalItems":1,"orderBy":"productId","sortOrder":"desc","limit":10,"filters":{"name":"Mug"},"items":[{"productId":1,"type":"standard","enabled":true,"name":"Ceramic Mug","quantity":15,"priceTaxExcluded":"12.50","priceTaxIncluded":"15.00","category":"Home"}]}`))

		case r.Method == http.MethodGet && r.URL.Path == "/admin-api/products/search":
			q := r.URL.Query()
			if q.Get("phrase") != "mug" || q.Get("resultsLimit") != "5" || q.Get("isoCode") != "en-US" || q.Get("orderId") != "42" {
				t.Errorf("unexpected product search query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`[{"productId":1,"name":"Ceramic Mug","reference":"MUG-01","priceTaxExcluded":"12.50"}]`))

		case r.Method == http.MethodPost && r.URL.Path == "/admin-api/products":
			_, _ = w.Write([]byte(`{"productId":99,"type":"standard","enabled":true,"names":{"en-US":"New Mug"}}`))

		case r.Method == http.MethodPatch && r.URL.Path == "/admin-api/products/99/stock":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode stock body: %v", err)
			}
			if body["deltaQuantity"] != float64(5) || body["location"] != "A1" {
				t.Errorf("unexpected stock payload: %v", body)
			}
			_, _ = w.Write([]byte(`{"productId":99,"quantity":20,"location":"A1"}`))

		case r.Method == http.MethodDelete && r.URL.Path == "/admin-api/products/99":
			w.WriteHeader(http.StatusNoContent)

		case r.Method == http.MethodGet && r.URL.Path == "/admin-api/categories":
			_, _ = w.Write([]byte(`{"totalItems":1,"limit":50,"items":[{"categoryId":2,"enabled":true,"name":"Home"}]}`))

		case r.Method == http.MethodGet && r.URL.Path == "/admin-api/categories/2":
			_, _ = w.Write([]byte(`{"categoryId":2,"enabled":true,"parentCategoryId":1,"names":{"en-US":"Home"}}`))

		case r.Method == http.MethodPost && r.URL.Path == "/admin-api/categories":
			_, _ = w.Write([]byte(`{"categoryId":12,"enabled":true,"parentCategoryId":2,"names":{"en-US":"Mugs"}}`))

		case r.Method == http.MethodPatch && r.URL.Path == "/admin-api/categories/12":
			_, _ = w.Write([]byte(`{"categoryId":12,"enabled":true,"parentCategoryId":2,"names":{"en-US":"Coffee Mugs"}}`))

		case r.Method == http.MethodPatch && r.URL.Path == "/admin-api/categories/12/status":
			var body map[string]bool
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode category status body: %v", err)
			}
			if body["enabled"] != false {
				t.Errorf("expected enabled=false, got %v", body)
			}
			_, _ = w.Write([]byte(`{"categoryId":12,"enabled":false,"parentCategoryId":2}`))

		case r.Method == http.MethodDelete && r.URL.Path == "/admin-api/categories/12/associate_only":
			w.WriteHeader(http.StatusNoContent)

		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.String())
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	repo := NewCatalogRepository(newTestClient(srv.URL, []string{"product_read", "product_write", "category_read", "category_write"}))
	ctx := context.Background()

	limit, offset, orderID := 10, 20, 42
	prods, err := repo.ListProducts(ctx, domain.ListParams{
		Limit:     &limit,
		Offset:    &offset,
		OrderBy:   "productId",
		SortOrder: "DESC",
		Filters:   map[string]string{"name": "Mug"},
	})
	if err != nil || prods.TotalItems != 1 || len(prods.Items) != 1 || prods.Items[0].PriceTaxExcluded != 12.5 {
		t.Fatalf("ListProducts failed: %+v, err=%v", prods, err)
	}

	found, err := repo.SearchProducts(ctx, catalog.ProductSearchParams{
		Phrase:       "mug",
		ResultsLimit: 5,
		ISOCode:      "en-US",
		OrderID:      &orderID,
	})
	if err != nil || len(found) != 1 || found[0].ProductID != 1 {
		t.Fatalf("SearchProducts failed: %+v, err=%v", found, err)
	}

	created, err := repo.CreateProduct(ctx, catalog.CreateProductInput{
		Type:  "standard",
		Names: map[string]string{"en-US": "New Mug"},
	})
	if err != nil || created.ProductID != 99 {
		t.Fatalf("CreateProduct failed: %+v, err=%v", created, err)
	}

	delta, loc := 5, "A1"
	stocked, err := repo.UpdateProductStock(ctx, 99, catalog.UpdateProductStockInput{
		DeltaQuantity: &delta,
		Location:      &loc,
	})
	if err != nil || stocked.Quantity != 20 {
		t.Fatalf("UpdateProductStock failed: %+v, err=%v", stocked, err)
	}

	if err := repo.DeleteProduct(ctx, 99); err != nil {
		t.Fatalf("DeleteProduct failed: %v", err)
	}

	cats, err := repo.ListCategories(ctx, domain.ListParams{})
	if err != nil || len(cats.Items) != 1 {
		t.Fatalf("ListCategories failed: %+v, err=%v", cats, err)
	}
	if _, err := repo.GetCategory(ctx, 2); err != nil {
		t.Fatalf("GetCategory failed: %v", err)
	}
	if _, err := repo.CreateCategory(ctx, catalog.CreateCategoryInput{
		Names:            map[string]string{"en-US": "Mugs"},
		ParentCategoryID: 2,
	}); err != nil {
		t.Fatalf("CreateCategory failed: %v", err)
	}
	if _, err := repo.UpdateCategory(ctx, 12, catalog.UpdateCategoryInput{
		Names: map[string]string{"en-US": "Coffee Mugs"},
	}); err != nil {
		t.Fatalf("UpdateCategory failed: %v", err)
	}
	if cat, err := repo.SetCategoryStatus(ctx, 12, false); err != nil || cat.Enabled {
		t.Fatalf("SetCategoryStatus failed: %+v, err=%v", cat, err)
	}
	if err := repo.DeleteCategory(ctx, 12, catalog.CategoryDeleteAssociateOnly); err != nil {
		t.Fatalf("DeleteCategory failed: %v", err)
	}
}

func TestCustomerRepositorySearchFormatsAndCRUD(t *testing.T) {
	t.Parallel()

	var searchMode atomic.Int32 // 0 = map (<9.2.2), 1 = array (>=9.2.2)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/admin-api/access_token" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"token_type":"Bearer","expires_in":3600,"access_token":"tok"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/admin-api/customers":
			_, _ = w.Write([]byte(`{"totalItems":1,"limit":50,"items":[{"customerId":1,"firstName":"Jane","lastName":"Doe","email":"jane@example.com","totalSpent":"120.50","enabled":true}]}`))

		case r.Method == http.MethodGet && r.URL.Path == "/admin-api/customers/search":
			phrases := r.URL.Query()["phrases[]"]
			if !reflect.DeepEqual(phrases, []string{"jane", "doe"}) {
				t.Errorf("phrases[] = %v, want [jane doe]", phrases)
			}
			if searchMode.Load() == 0 {
				// PrestaShop < 9.2.2 object keyed by customerId
				_, _ = w.Write([]byte(`{"2":{"firstName":"John","lastName":"Doe","email":"john@example.com","enabled":true},"1":{"customerId":1,"firstName":"Jane","lastName":"Doe","email":"jane@example.com","enabled":true}}`))
			} else {
				// PrestaShop >= 9.2.2 JSON array
				_, _ = w.Write([]byte(`[{"customerId":1,"firstName":"Jane","lastName":"Doe","email":"jane@example.com","enabled":true}]`))
			}

		case r.Method == http.MethodGet && r.URL.Path == "/admin-api/customers/1":
			_, _ = w.Write([]byte(`{"customerId":1,"firstName":"Jane","lastName":"Doe","email":"jane@example.com","defaultGroupId":3,"groupIds":[3],"enabled":true}`))

		case r.Method == http.MethodGet && r.URL.Path == "/admin-api/customers/1/details":
			_, _ = w.Write([]byte(`{"generalInformation":{"email":"jane@example.com"},"ordersInformation":{"validOrdersCount":3},"customSection":{"vip":true}}`))

		case r.Method == http.MethodPost && r.URL.Path == "/admin-api/customers":
			_, _ = w.Write([]byte(`{"customerId":7,"firstName":"Alice","lastName":"Smith","email":"alice@example.com","defaultGroupId":3,"groupIds":[3],"enabled":true}`))

		case r.Method == http.MethodPatch && r.URL.Path == "/admin-api/customers/7":
			_, _ = w.Write([]byte(`{"customerId":7,"firstName":"Alice","lastName":"Updated","email":"alice@example.com","defaultGroupId":3,"groupIds":[3],"enabled":true}`))

		case r.Method == http.MethodDelete && r.URL.Path == "/admin-api/customers/7":
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode customer delete body: %v", err)
			}
			if body["deleteMethod"] != "allow_registration_after" {
				t.Errorf("deleteMethod = %q, want allow_registration_after", body["deleteMethod"])
			}
			w.WriteHeader(http.StatusNoContent)

		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.String())
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	repo := NewCustomerRepository(newTestClient(srv.URL, []string{"customer_read", "customer_write"}))
	ctx := context.Background()

	list, err := repo.ListCustomers(ctx, domain.ListParams{})
	if err != nil || len(list.Items) != 1 || list.Items[0].TotalSpent != 120.5 {
		t.Fatalf("ListCustomers failed: %+v, err=%v", list, err)
	}

	// Map format (< 9.2.2)
	searchMode.Store(0)
	foundMap, err := repo.SearchCustomers(ctx, []string{"jane", "doe"})
	if err != nil || len(foundMap) != 2 || foundMap[0].CustomerID != 1 || foundMap[1].CustomerID != 2 {
		t.Fatalf("SearchCustomers (map) failed: %+v, err=%v", foundMap, err)
	}

	// Array format (>= 9.2.2)
	searchMode.Store(1)
	foundArr, err := repo.SearchCustomers(ctx, []string{"jane", "doe"})
	if err != nil || len(foundArr) != 1 || foundArr[0].CustomerID != 1 {
		t.Fatalf("SearchCustomers (array) failed: %+v, err=%v", foundArr, err)
	}

	if _, err := repo.GetCustomer(ctx, 1); err != nil {
		t.Fatalf("GetCustomer failed: %v", err)
	}
	details, err := repo.GetCustomerDetails(ctx, 1)
	if err != nil || details.CustomerID != 1 || details.OrdersInformation["validOrdersCount"] != float64(3) || details.Extra["customSection"] == nil {
		t.Fatalf("GetCustomerDetails failed: %+v, err=%v", details, err)
	}
	if _, err := repo.CreateCustomer(ctx, customer.CreateCustomerInput{
		FirstName: "Alice", LastName: "Smith", Email: "alice@example.com", Password: "secret", DefaultGroupID: 3, GroupIDs: []int{3},
	}); err != nil {
		t.Fatalf("CreateCustomer failed: %v", err)
	}
	lastName := "Updated"
	if _, err := repo.UpdateCustomer(ctx, 7, customer.UpdateCustomerInput{LastName: &lastName}); err != nil {
		t.Fatalf("UpdateCustomer failed: %v", err)
	}
	if err := repo.DeleteCustomer(ctx, 7, customer.DeleteMethodAllowRegistrationAfter); err != nil {
		t.Fatalf("DeleteCustomer failed: %v", err)
	}
}

func TestOrderRepositoryEndpoints(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/admin-api/access_token" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"token_type":"Bearer","expires_in":3600,"access_token":"tok"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/admin-api/customers/1/orders":
			_, _ = w.Write([]byte(`[{"customerId":1,"orderId":101,"orderPlacedDate":"2026-01-15 10:00:00","paymentMethodName":"Bank wire","orderStatus":"Payment accepted","orderProductsCount":2,"totalPaid":"55.90"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/admin-api/order-states":
			_, _ = w.Write([]byte(`{"totalItems":1,"limit":50,"items":[{"orderStateId":2,"name":"Payment accepted","color":"#34209E","sendEmail":true,"delivery":false,"invoice":true,"template":"payment","unremovable":true}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/admin-api/order-states/2":
			_, _ = w.Write([]byte(`{"orderStateId":2,"names":{"en-US":"Payment accepted"},"paid":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/admin-api/order-returns/8":
			_, _ = w.Write([]byte(`{"orderReturnId":8,"customerId":1,"customerFirstName":"Jane","customerLastName":"Doe","orderId":101,"orderReturnStateId":1,"question":"Damaged box"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/admin-api/order-returns/8":
			_, _ = w.Write([]byte(`{"orderReturnId":8,"customerId":1,"orderId":101,"orderReturnStateId":2,"question":"Damaged box"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/admin-api/order-messages":
			_, _ = w.Write([]byte(`{"totalItems":1,"limit":50,"items":[{"orderMessageId":1,"name":"Delay","message":"Your order is delayed."}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/admin-api/order-messages/1":
			_, _ = w.Write([]byte(`{"orderMessageId":1,"names":{"en-US":"Delay"},"messages":{"en-US":"Your order is delayed."}}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.String())
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	repo := NewOrderRepository(newTestClient(srv.URL, []string{"order_state_read", "order_return_read", "order_return_write", "order_message_read"}))
	ctx := context.Background()

	orders, err := repo.ListCustomerOrders(ctx, 1)
	if err != nil || len(orders) != 1 || orders[0].OrderID != 101 || orders[0].TotalPaid != 55.9 {
		t.Fatalf("ListCustomerOrders failed: %+v, err=%v", orders, err)
	}
	states, err := repo.ListOrderStates(ctx, domain.ListParams{})
	if err != nil || len(states.Items) != 1 {
		t.Fatalf("ListOrderStates failed: %+v, err=%v", states, err)
	}
	if _, err := repo.GetOrderState(ctx, 2); err != nil {
		t.Fatalf("GetOrderState failed: %v", err)
	}
	ret, err := repo.GetOrderReturn(ctx, 8)
	if err != nil || ret.OrderReturnID != 8 {
		t.Fatalf("GetOrderReturn failed: %+v, err=%v", ret, err)
	}
	updatedRet, err := repo.UpdateOrderReturn(ctx, 8, order.UpdateOrderReturnInput{OrderReturnStateID: 2})
	if err != nil || updatedRet.OrderReturnStateID != 2 {
		t.Fatalf("UpdateOrderReturn failed: %+v, err=%v", updatedRet, err)
	}
	msgs, err := repo.ListOrderMessages(ctx, domain.ListParams{})
	if err != nil || len(msgs.Items) != 1 {
		t.Fatalf("ListOrderMessages failed: %+v, err=%v", msgs, err)
	}
	if _, err := repo.GetOrderMessage(ctx, 1); err != nil {
		t.Fatalf("GetOrderMessage failed: %v", err)
	}
}

func TestHTTPErrorStatusMapping(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		status      int
		body        string
		wantErr     error
		wantMessage string
	}{
		{
			name:        "404 not found",
			status:      http.StatusNotFound,
			body:        `{"detail":"Product not found"}`,
			wantErr:     domain.ErrNotFound,
			wantMessage: "Product not found",
		},
		{
			name:        "403 forbidden",
			status:      http.StatusForbidden,
			body:        `{"message":"Insufficient scope"}`,
			wantErr:     domain.ErrForbidden,
			wantMessage: "Insufficient scope",
		},
		{
			name:        "422 validation violations",
			status:      http.StatusUnprocessableEntity,
			body:        `{"violations":[{"propertyPath":"email","title":"Invalid email"}]}`,
			wantErr:     domain.ErrValidation,
			wantMessage: "email: Invalid email",
		},
		{
			name:        "401 unauthorized after retry",
			status:      http.StatusUnauthorized,
			body:        `{"error_description":"Token revoked"}`,
			wantErr:     domain.ErrUnauthorized,
			wantMessage: "Token revoked",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/admin-api/access_token" {
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"token_type":"Bearer","expires_in":3600,"access_token":"tok"}`))
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			repo := NewCatalogRepository(newTestClient(srv.URL, []string{"product_read"}))
			_, err := repo.GetProduct(context.Background(), 404)
			if err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("errors.Is(%v, %v) = false", err, tc.wantErr)
			}
			var apiErr *domain.APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *domain.APIError, got %T", err)
			}
			if apiErr.StatusCode != tc.status {
				t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, tc.status)
			}
			if !strings.Contains(apiErr.Error(), tc.wantMessage) {
				t.Errorf("error message = %q, want substring %q", apiErr.Error(), tc.wantMessage)
			}
		})
	}
}

func TestMultishopQueryInjection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		cfg       config.Config
		wantKey   string
		wantValue string
	}{
		{
			name:      "shopId injected",
			cfg:       config.Config{ShopID: 2},
			wantKey:   "shopId",
			wantValue: "2",
		},
		{
			name:      "shopGroupId injected",
			cfg:       config.Config{ShopGroupID: 4},
			wantKey:   "shopGroupId",
			wantValue: "4",
		},
		{
			name:      "allShops injected",
			cfg:       config.Config{AllShops: true},
			wantKey:   "allShops",
			wantValue: "1",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var capturedQueries []url.Values
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Path == "/admin-api/access_token" {
					if r.URL.RawQuery != "" {
						t.Errorf("token endpoint should not receive multishop query params, got %q", r.URL.RawQuery)
					}
					_, _ = w.Write([]byte(`{"token_type":"Bearer","expires_in":3600,"access_token":"tok"}`))
					return
				}
				capturedQueries = append(capturedQueries, r.URL.Query())
				switch r.URL.Path {
				case "/admin-api/products":
					_, _ = w.Write([]byte(`{"totalItems":0,"limit":10,"filters":[],"items":[]}`))
				case "/admin-api/products/1":
					_, _ = w.Write([]byte(`{"productId":1,"enabled":true}`))
				default:
					http.NotFound(w, r)
				}
			}))
			defer srv.Close()

			cfg := tc.cfg
			cfg.BaseURL = srv.URL
			cfg.ClientID = "test-client"
			cfg.ClientSecret = "test-secret"
			cfg.Scopes = []string{"product_read"}
			cfg.Timeout = 5 * time.Second

			client := NewClient(cfg, nil)
			repo := NewCatalogRepository(client)

			limit := 10
			if _, err := repo.ListProducts(context.Background(), domain.ListParams{Limit: &limit}); err != nil {
				t.Fatalf("ListProducts: %v", err)
			}
			if _, err := repo.GetProduct(context.Background(), 1); err != nil {
				t.Fatalf("GetProduct: %v", err)
			}

			// Verify explicit query parameter is not overwritten.
			explicit := url.Values{}
			explicit.Set(tc.wantKey, "99")
			var out catalog.Product
			if err := client.doJSON(context.Background(), http.MethodGet, "/products/1", explicit, nil, &out); err != nil {
				t.Fatalf("doJSON with explicit query: %v", err)
			}

			if len(capturedQueries) != 3 {
				t.Fatalf("capturedQueries = %d, want 3", len(capturedQueries))
			}
			if got := capturedQueries[0].Get(tc.wantKey); got != tc.wantValue {
				t.Errorf("list request %s = %q, want %q", tc.wantKey, got, tc.wantValue)
			}
			if got := capturedQueries[0].Get("limit"); got != "10" {
				t.Errorf("list request limit = %q, want 10", got)
			}
			if got := capturedQueries[1].Get(tc.wantKey); got != tc.wantValue {
				t.Errorf("get request %s = %q, want %q", tc.wantKey, got, tc.wantValue)
			}
			if got := capturedQueries[2].Get(tc.wantKey); got != "99" {
				t.Errorf("explicit request %s = %q, want 99 (must not overwrite)", tc.wantKey, got)
			}
		})
	}
}

func TestMultishopContextOverride(t *testing.T) {
	t.Parallel()

	var lastQuery url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/admin-api/access_token" {
			_, _ = w.Write([]byte(`{"token_type":"Bearer","expires_in":3600,"access_token":"tok"}`))
			return
		}
		lastQuery = r.URL.Query()
		_, _ = w.Write([]byte(`{"productId":1,"enabled":true}`))
	}))
	defer srv.Close()

	client := NewClient(config.Config{
		BaseURL:      srv.URL,
		ClientID:     "test-client",
		ClientSecret: "test-secret",
		Scopes:       []string{"product_read"},
		Timeout:      5 * time.Second,
		ShopID:       1,
	}, nil)
	repo := NewCatalogRepository(client)

	tests := []struct {
		name            string
		ctx             context.Context
		wantShopID      string
		wantShopGroupID string
		wantAllShops    string
	}{
		{
			name:       "context shopId overrides client default",
			ctx:        domain.WithShopContext(context.Background(), domain.ShopContext{ShopID: 2}),
			wantShopID: "2",
		},
		{
			name:            "context shopGroupId overrides client default",
			ctx:             domain.WithShopContext(context.Background(), domain.ShopContext{ShopGroupID: 3}),
			wantShopGroupID: "3",
		},
		{
			name:         "context allShops overrides client default",
			ctx:          domain.WithShopContext(context.Background(), domain.ShopContext{AllShops: true}),
			wantAllShops: "1",
		},
		{
			name:       "absent context uses client default",
			ctx:        context.Background(),
			wantShopID: "1",
		},
		{
			name:       "zero shop context uses client default",
			ctx:        domain.WithShopContext(context.Background(), domain.ShopContext{}),
			wantShopID: "1",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lastQuery = nil
			if _, err := repo.GetProduct(tc.ctx, 1); err != nil {
				t.Fatalf("GetProduct: %v", err)
			}
			if got := lastQuery.Get("shopId"); got != tc.wantShopID {
				t.Errorf("shopId = %q, want %q (query=%s)", got, tc.wantShopID, lastQuery.Encode())
			}
			if got := lastQuery.Get("shopGroupId"); got != tc.wantShopGroupID {
				t.Errorf("shopGroupId = %q, want %q (query=%s)", got, tc.wantShopGroupID, lastQuery.Encode())
			}
			if got := lastQuery.Get("allShops"); got != tc.wantAllShops {
				t.Errorf("allShops = %q, want %q (query=%s)", got, tc.wantAllShops, lastQuery.Encode())
			}
		})
	}

	// Verify explicit shopIds query parameter is preserved without injecting shopId.
	lastQuery = nil
	explicit := url.Values{}
	explicit.Add("shopIds", "1")
	explicit.Add("shopIds", "2")
	var out catalog.Product
	overrideCtx := domain.WithShopContext(context.Background(), domain.ShopContext{ShopID: 2})
	if err := client.doJSON(overrideCtx, http.MethodGet, "/products/1", explicit, nil, &out); err != nil {
		t.Fatalf("doJSON with explicit shopIds: %v", err)
	}
	if lastQuery.Has("shopId") {
		t.Errorf("expected explicit shopIds query to skip shopId injection, got %s", lastQuery.Encode())
	}
	if !reflect.DeepEqual(lastQuery["shopIds"], []string{"1", "2"}) {
		t.Errorf("shopIds = %v, want [1 2]", lastQuery["shopIds"])
	}
}

func TestPaginatedEmptyFiltersArrayAndActiveFieldCompatibility(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/admin-api/access_token":
			_, _ = w.Write([]byte(`{"token_type":"Bearer","expires_in":3600,"access_token":"tok"}`))
		case "/admin-api/products":
			_, _ = w.Write([]byte(`{
				"totalItems": 3,
				"limit": 50,
				"filters": [],
				"items": [
					{"productId": 1, "active": true, "name": "Legacy Active Product", "quantity": 5, "priceTaxExcluded": "10.00", "priceTaxIncluded": "12.10"},
					{"productId": 2, "active": false, "name": "Legacy Inactive Product", "quantity": 0, "priceTaxExcluded": "5.00", "priceTaxIncluded": "6.05"},
					{"productId": 3, "enabled": false, "active": true, "name": "Enabled Takes Precedence", "quantity": 1, "priceTaxExcluded": "1.00", "priceTaxIncluded": "1.21"}
				]
			}`))
		case "/admin-api/categories":
			_, _ = w.Write([]byte(`{
				"totalItems": 1,
				"limit": 50,
				"filters": [],
				"items": [
					{"categoryId": 2, "active": true, "name": "Home"}
				]
			}`))
		case "/admin-api/products/1":
			_, _ = w.Write([]byte(`{"productId": 1, "active": true, "names": {"en-US": "Legacy Active Product"}}`))
		case "/admin-api/categories/2":
			_, _ = w.Write([]byte(`{"categoryId": 2, "active": true, "parentCategoryId": 1, "names": {"en-US": "Home"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	repo := NewCatalogRepository(newTestClient(srv.URL, []string{"product_read", "category_read"}))
	ctx := context.Background()

	prods, err := repo.ListProducts(ctx, domain.ListParams{})
	if err != nil {
		t.Fatalf("ListProducts with filters=[] failed: %v", err)
	}
	if prods.Filters == nil || len(prods.Filters) != 0 {
		t.Errorf("prods.Filters = %#v, want empty FlexibleMap", prods.Filters)
	}
	if len(prods.Items) != 3 {
		t.Fatalf("len(prods.Items) = %d, want 3", len(prods.Items))
	}
	if !prods.Items[0].Enabled {
		t.Errorf("item 0 Enabled = false, want true (from active:true)")
	}
	if prods.Items[1].Enabled {
		t.Errorf("item 1 Enabled = true, want false (from active:false)")
	}
	if prods.Items[2].Enabled {
		t.Errorf("item 2 Enabled = true, want false (enabled:false should take precedence over active:true)")
	}

	marshaled, err := json.Marshal(prods.Items[0])
	if err != nil {
		t.Fatalf("marshal ProductSummary: %v", err)
	}
	if !strings.Contains(string(marshaled), `"enabled":true`) || strings.Contains(string(marshaled), `"active"`) {
		t.Errorf("marshaled ProductSummary = %s, want enabled field and no active field", string(marshaled))
	}

	cats, err := repo.ListCategories(ctx, domain.ListParams{})
	if err != nil {
		t.Fatalf("ListCategories with filters=[] failed: %v", err)
	}
	if len(cats.Items) != 1 || !cats.Items[0].Enabled {
		t.Fatalf("ListCategories items = %+v, want single enabled category", cats.Items)
	}

	prod, err := repo.GetProduct(ctx, 1)
	if err != nil || !prod.Enabled {
		t.Fatalf("GetProduct with active=true failed: %+v, err=%v", prod, err)
	}
	cat, err := repo.GetCategory(ctx, 2)
	if err != nil || !cat.Enabled {
		t.Fatalf("GetCategory with active=true failed: %+v, err=%v", cat, err)
	}
}

func TestCatalogSingularRouteFallbackOnNoRouteFound(t *testing.T) {
	t.Parallel()

	var requests []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/admin-api/access_token" {
			_, _ = w.Write([]byte(`{"token_type":"Bearer","expires_in":3600,"access_token":"tok"}`))
			return
		}

		requests = append(requests, r.Method+" "+r.URL.Path)

		// Simulate ps_apiresources v0.1.0 where single-resource routes are singular
		// and plural single-resource paths return Symfony router 404 "No route found".
		switch {
		case r.URL.Path == "/admin-api/products/10",
			r.Method == http.MethodPost && r.URL.Path == "/admin-api/products",
			r.URL.Path == "/admin-api/categories/2",
			r.Method == http.MethodPost && r.URL.Path == "/admin-api/categories",
			r.URL.Path == "/admin-api/categories/2/status",
			r.URL.Path == "/admin-api/categories/2/associate_only":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"detail":"No route found for \"` + r.Method + ` ` + r.URL.Path + `\""}`))

		case r.Method == http.MethodGet && r.URL.Path == "/admin-api/product/10":
			_, _ = w.Write([]byte(`{"productId":10,"active":true}`))
		case r.Method == http.MethodPost && r.URL.Path == "/admin-api/product":
			_, _ = w.Write([]byte(`{"productId":10,"enabled":true}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/admin-api/product/10":
			_, _ = w.Write([]byte(`{"productId":10,"enabled":false}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/admin-api/product/10":
			w.WriteHeader(http.StatusNoContent)

		case r.Method == http.MethodGet && r.URL.Path == "/admin-api/category/2":
			_, _ = w.Write([]byte(`{"categoryId":2,"active":true,"parentCategoryId":1}`))
		case r.Method == http.MethodPost && r.URL.Path == "/admin-api/category":
			_, _ = w.Write([]byte(`{"categoryId":2,"enabled":true,"parentCategoryId":1}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/admin-api/category/2":
			_, _ = w.Write([]byte(`{"categoryId":2,"enabled":true,"parentCategoryId":1}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/admin-api/category/2/status":
			_, _ = w.Write([]byte(`{"categoryId":2,"enabled":false,"parentCategoryId":1}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/admin-api/category/2/associate_only":
			w.WriteHeader(http.StatusNoContent)

		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	repo := NewCatalogRepository(newTestClient(srv.URL, []string{"product_read", "product_write", "category_read", "category_write"}))
	ctx := context.Background()

	if p, err := repo.GetProduct(ctx, 10); err != nil || p.ProductID != 10 || !p.Enabled {
		t.Fatalf("GetProduct fallback failed: %+v, err=%v", p, err)
	}
	if p, err := repo.CreateProduct(ctx, catalog.CreateProductInput{Type: "standard", Names: map[string]string{"en-US": "Mug"}}); err != nil || p.ProductID != 10 {
		t.Fatalf("CreateProduct fallback failed: %+v, err=%v", p, err)
	}
	disabled := false
	if p, err := repo.UpdateProduct(ctx, 10, catalog.UpdateProductInput{Enabled: &disabled}); err != nil || p.Enabled {
		t.Fatalf("UpdateProduct fallback failed: %+v, err=%v", p, err)
	}
	if err := repo.DeleteProduct(ctx, 10); err != nil {
		t.Fatalf("DeleteProduct fallback failed: %v", err)
	}
	if c, err := repo.GetCategory(ctx, 2); err != nil || c.CategoryID != 2 || !c.Enabled {
		t.Fatalf("GetCategory fallback failed: %+v, err=%v", c, err)
	}
	if c, err := repo.CreateCategory(ctx, catalog.CreateCategoryInput{Names: map[string]string{"en-US": "Home"}, ParentCategoryID: 1}); err != nil || c.CategoryID != 2 {
		t.Fatalf("CreateCategory fallback failed: %+v, err=%v", c, err)
	}
	if c, err := repo.UpdateCategory(ctx, 2, catalog.UpdateCategoryInput{Names: map[string]string{"en-US": "Home"}}); err != nil || c.CategoryID != 2 {
		t.Fatalf("UpdateCategory fallback failed: %+v, err=%v", c, err)
	}
	if c, err := repo.SetCategoryStatus(ctx, 2, false); err != nil || c.Enabled {
		t.Fatalf("SetCategoryStatus fallback failed: %+v, err=%v", c, err)
	}
	if err := repo.DeleteCategory(ctx, 2, catalog.CategoryDeleteAssociateOnly); err != nil {
		t.Fatalf("DeleteCategory fallback failed: %v", err)
	}

	if len(requests) != 18 {
		t.Errorf("expected 18 requests (9 plural + 9 singular fallbacks), got %d: %v", len(requests), requests)
	}
}

func TestCatalogDoesNotFallbackOnDomain404(t *testing.T) {
	t.Parallel()

	var productCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/admin-api/access_token" {
			_, _ = w.Write([]byte(`{"token_type":"Bearer","expires_in":3600,"access_token":"tok"}`))
			return
		}
		productCalls.Add(1)
		if r.URL.Path == "/admin-api/product/99" {
			t.Errorf("unexpected fallback to singular route on domain 404")
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"detail":"Product #99 was not found"}`))
	}))
	defer srv.Close()

	repo := NewCatalogRepository(newTestClient(srv.URL, []string{"product_read"}))
	_, err := repo.GetProduct(context.Background(), 99)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("errors.Is(err, domain.ErrNotFound) = false, got %v", err)
	}
	if got := productCalls.Load(); got != 1 {
		t.Errorf("productCalls = %d, want 1 (must not fallback on domain 404)", got)
	}
}

func TestExtractErrorMessageWithOAuthHint(t *testing.T) {
	t.Parallel()

	body := []byte(`{"error":"invalid_scope","error_description":"The requested scope is invalid, unknown, or malformed","hint":"Check the ` + "`customer_read`" + ` scope"}`)
	got := extractErrorMessage(body)
	want := "The requested scope is invalid, unknown, or malformed (Check the `customer_read` scope)"
	if got != want {
		t.Errorf("extractErrorMessage() = %q, want %q", got, want)
	}

	// Verify hint is also included when mapped through TokenProvider HTTP error.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	tp := NewTokenProvider(srv.URL, "cid", "csecret", []string{"customer_read"}, srv.Client())
	_, err := tp.Token(context.Background())
	if err == nil {
		t.Fatalf("expected token error, got nil")
	}
	if !strings.Contains(err.Error(), want) {
		t.Errorf("token error = %q, want substring %q", err.Error(), want)
	}
}
