package mcpserver_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-prestashop/internal/adapter/mcpserver"
	"mcp-prestashop/internal/domain"
	"mcp-prestashop/internal/domain/catalog"
	"mcp-prestashop/internal/domain/customer"
	"mcp-prestashop/internal/domain/order"
)

type mockCatalogRepo struct {
	deletedProductID  int
	deletedCategoryID int
	deletedMode       catalog.CategoryDeleteMode
	lastShopCtx       domain.ShopContext
	hasShopCtx        bool
	writeCalls        int
}

func (m *mockCatalogRepo) recordCtx(ctx context.Context) {
	m.lastShopCtx, m.hasShopCtx = domain.ShopContextFrom(ctx)
}

func (m *mockCatalogRepo) ListProducts(ctx context.Context, _ domain.ListParams) (domain.PaginatedResponse[catalog.ProductSummary], error) {
	m.recordCtx(ctx)
	return domain.PaginatedResponse[catalog.ProductSummary]{
		TotalItems: 1,
		Limit:      50,
		Items: []catalog.ProductSummary{
			{ProductID: 1, Type: "standard", Enabled: true, Name: "Classic Mug", Quantity: 12, PriceTaxExcluded: 10.5, PriceTaxIncluded: 12.6},
		},
	}, nil
}

func (m *mockCatalogRepo) SearchProducts(ctx context.Context, _ catalog.ProductSearchParams) ([]catalog.FoundProduct, error) {
	m.recordCtx(ctx)
	return []catalog.FoundProduct{{ProductID: 1, Name: "Classic Mug", Reference: "MUG-1"}}, nil
}

func (m *mockCatalogRepo) GetProduct(ctx context.Context, id int) (catalog.Product, error) {
	m.recordCtx(ctx)
	return catalog.Product{ProductID: id, Type: "standard", Enabled: true, Names: map[string]string{"en-US": "Classic Mug"}}, nil
}

func (m *mockCatalogRepo) CreateProduct(ctx context.Context, in catalog.CreateProductInput) (catalog.Product, error) {
	m.writeCalls++
	m.recordCtx(ctx)
	return catalog.Product{ProductID: 42, Type: in.Type, Enabled: true, Names: in.Names}, nil
}

func (m *mockCatalogRepo) UpdateProduct(ctx context.Context, id int, in catalog.UpdateProductInput) (catalog.Product, error) {
	m.writeCalls++
	m.recordCtx(ctx)
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	return catalog.Product{ProductID: id, Enabled: enabled, Names: in.Names}, nil
}

func (m *mockCatalogRepo) UpdateProductStock(_ context.Context, id int, in catalog.UpdateProductStockInput) (catalog.Product, error) {
	m.writeCalls++
	qty := 10
	if in.DeltaQuantity != nil {
		qty += *in.DeltaQuantity
	}
	return catalog.Product{ProductID: id, Quantity: qty}, nil
}

func (m *mockCatalogRepo) DeleteProduct(_ context.Context, id int) error {
	m.writeCalls++
	m.deletedProductID = id
	return nil
}

func (m *mockCatalogRepo) ListCategories(_ context.Context, _ domain.ListParams) (domain.PaginatedResponse[catalog.CategorySummary], error) {
	return domain.PaginatedResponse[catalog.CategorySummary]{
		TotalItems: 1,
		Limit:      50,
		Items:      []catalog.CategorySummary{{CategoryID: 2, Enabled: true, Name: "Home"}},
	}, nil
}

func (m *mockCatalogRepo) GetCategory(_ context.Context, id int) (catalog.Category, error) {
	return catalog.Category{CategoryID: id, Enabled: true, ParentCategoryID: 1, Names: map[string]string{"en-US": "Home"}}, nil
}

func (m *mockCatalogRepo) CreateCategory(_ context.Context, in catalog.CreateCategoryInput) (catalog.Category, error) {
	m.writeCalls++
	return catalog.Category{CategoryID: 9, Enabled: true, ParentCategoryID: in.ParentCategoryID, Names: in.Names}, nil
}

func (m *mockCatalogRepo) UpdateCategory(_ context.Context, id int, in catalog.UpdateCategoryInput) (catalog.Category, error) {
	m.writeCalls++
	return catalog.Category{CategoryID: id, Enabled: true, Names: in.Names}, nil
}

func (m *mockCatalogRepo) SetCategoryStatus(_ context.Context, id int, enabled bool) (catalog.Category, error) {
	m.writeCalls++
	return catalog.Category{CategoryID: id, Enabled: enabled}, nil
}

func (m *mockCatalogRepo) DeleteCategory(_ context.Context, id int, mode catalog.CategoryDeleteMode) error {
	m.writeCalls++
	m.deletedCategoryID = id
	m.deletedMode = mode
	return nil
}

type mockCustomerRepo struct {
	deletedCustomerID int
	deletedMethod     customer.DeleteMethod
	lastShopCtx       domain.ShopContext
	hasShopCtx        bool
	writeCalls        int
}

func (m *mockCustomerRepo) recordCtx(ctx context.Context) {
	m.lastShopCtx, m.hasShopCtx = domain.ShopContextFrom(ctx)
}

func (m *mockCustomerRepo) ListCustomers(ctx context.Context, _ domain.ListParams) (domain.PaginatedResponse[customer.CustomerSummary], error) {
	m.recordCtx(ctx)
	return domain.PaginatedResponse[customer.CustomerSummary]{
		TotalItems: 1,
		Limit:      50,
		Items:      []customer.CustomerSummary{{CustomerID: 1, FirstName: "Jane", LastName: "Doe", Email: "jane@example.com", Enabled: true}},
	}, nil
}

func (m *mockCustomerRepo) SearchCustomers(ctx context.Context, _ []string) ([]customer.FoundCustomer, error) {
	m.recordCtx(ctx)
	return []customer.FoundCustomer{{CustomerID: 1, FirstName: "Jane", LastName: "Doe", Email: "jane@example.com", Enabled: true}}, nil
}

func (m *mockCustomerRepo) GetCustomer(ctx context.Context, id int) (customer.Customer, error) {
	m.recordCtx(ctx)
	return customer.Customer{CustomerID: id, FirstName: "Jane", LastName: "Doe", Email: "jane@example.com", DefaultGroupID: 3, GroupIDs: []int{3}, Enabled: true}, nil
}

func (m *mockCustomerRepo) GetCustomerDetails(_ context.Context, id int) (customer.CustomerDetails, error) {
	return customer.CustomerDetails{
		CustomerID:         id,
		GeneralInformation: map[string]any{"email": "jane@example.com"},
		OrdersInformation:  map[string]any{"validOrdersCount": 2},
	}, nil
}

func (m *mockCustomerRepo) CreateCustomer(_ context.Context, in customer.CreateCustomerInput) (customer.Customer, error) {
	m.writeCalls++
	return customer.Customer{
		CustomerID:     15,
		FirstName:      in.FirstName,
		LastName:       in.LastName,
		Email:          in.Email,
		DefaultGroupID: in.DefaultGroupID,
		GroupIDs:       in.GroupIDs,
		Enabled:        true,
	}, nil
}

func (m *mockCustomerRepo) UpdateCustomer(_ context.Context, id int, in customer.UpdateCustomerInput) (customer.Customer, error) {
	m.writeCalls++
	last := "Doe"
	if in.LastName != nil {
		last = *in.LastName
	}
	return customer.Customer{CustomerID: id, FirstName: "Jane", LastName: last, Email: "jane@example.com", DefaultGroupID: 3}, nil
}

func (m *mockCustomerRepo) DeleteCustomer(_ context.Context, id int, method customer.DeleteMethod) error {
	m.writeCalls++
	m.deletedCustomerID = id
	m.deletedMethod = method
	return nil
}

type mockOrderRepo struct {
	writeCalls int
}

func (m *mockOrderRepo) ListCustomerOrders(_ context.Context, customerID int) ([]order.CustomerOrder, error) {
	return []order.CustomerOrder{{CustomerID: customerID, OrderID: 101, OrderStatus: "Payment accepted", OrderProductsCount: 2, TotalPaid: 49.99}}, nil
}

func (m *mockOrderRepo) ListOrderStates(_ context.Context, _ domain.ListParams) (domain.PaginatedResponse[order.OrderStateSummary], error) {
	return domain.PaginatedResponse[order.OrderStateSummary]{
		TotalItems: 1,
		Limit:      50,
		Items:      []order.OrderStateSummary{{OrderStateID: 2, Name: "Payment accepted", Color: "#34209E", SendEmail: true}},
	}, nil
}

func (m *mockOrderRepo) GetOrderState(_ context.Context, id int) (order.OrderState, error) {
	return order.OrderState{OrderStateID: id, Names: map[string]string{"en-US": "Payment accepted"}, Paid: true}, nil
}

func (m *mockOrderRepo) GetOrderReturn(_ context.Context, id int) (order.OrderReturn, error) {
	return order.OrderReturn{OrderReturnID: id, CustomerID: 1, OrderID: 101, OrderReturnStateID: 1, Question: "Wrong size"}, nil
}

func (m *mockOrderRepo) UpdateOrderReturn(_ context.Context, id int, in order.UpdateOrderReturnInput) (order.OrderReturn, error) {
	m.writeCalls++
	return order.OrderReturn{OrderReturnID: id, CustomerID: 1, OrderID: 101, OrderReturnStateID: in.OrderReturnStateID}, nil
}

func (m *mockOrderRepo) ListOrderMessages(_ context.Context, _ domain.ListParams) (domain.PaginatedResponse[order.OrderMessageSummary], error) {
	return domain.PaginatedResponse[order.OrderMessageSummary]{
		TotalItems: 1,
		Limit:      50,
		Items:      []order.OrderMessageSummary{{OrderMessageID: 1, Name: "Delay", Message: "Delayed shipment"}},
	}, nil
}

func (m *mockOrderRepo) GetOrderMessage(_ context.Context, id int) (order.OrderMessage, error) {
	return order.OrderMessage{OrderMessageID: id, Names: map[string]string{"en-US": "Delay"}, Messages: map[string]string{"en-US": "Delayed shipment"}}, nil
}

func setupInMemorySession(t *testing.T, readOnly bool) (*mcp.ClientSession, *mockCatalogRepo, *mockCustomerRepo) {
	t.Helper()
	session, catRepo, custRepo, _ := setupInMemorySessionWithOptions(t, mcpserver.Options{ReadOnly: readOnly})
	return session, catRepo, custRepo
}

func setupInMemorySessionWithOptions(t *testing.T, opts mcpserver.Options) (*mcp.ClientSession, *mockCatalogRepo, *mockCustomerRepo, *mockOrderRepo) {
	t.Helper()

	catRepo := &mockCatalogRepo{}
	custRepo := &mockCustomerRepo{}
	ordRepo := &mockOrderRepo{}

	server := mcpserver.NewWithOptions("test", mcpserver.Services{
		Catalog:  catalog.NewService(catRepo, catRepo, opts.ReadOnly),
		Customer: customer.NewService(custRepo, opts.ReadOnly),
		Order:    order.NewService(ordRepo, opts.ReadOnly),
	}, opts, nil)

	serverTransport, clientTransport := mcp.NewInMemoryTransports()

	ctx := context.Background()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server.Connect: %v", err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, nil)
	clientSession, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client.Connect: %v", err)
	}
	t.Cleanup(func() { _ = clientSession.Close() })

	return clientSession, catRepo, custRepo, ordRepo
}

func firstTextContent(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if len(res.Content) == 0 {
		return ""
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("expected TextContent, got %T", res.Content[0])
	}
	return tc.Text
}

func TestListToolsAndAnnotations(t *testing.T) {
	t.Parallel()

	session, _, _ := setupInMemorySession(t, false)
	listRes, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}

	expectedTools := map[string]struct {
		readOnly    bool
		idempotent  bool
		destructive bool
	}{
		// Catalog - Products
		"list_products":        {true, true, false},
		"search_products":      {true, true, false},
		"get_product":          {true, true, false},
		"create_product":       {false, false, false},
		"update_product":       {false, true, false},
		"update_product_stock": {false, false, false},
		"delete_product":       {false, false, true},
		// Catalog - Categories
		"list_categories":     {true, true, false},
		"get_category":        {true, true, false},
		"create_category":     {false, false, false},
		"update_category":     {false, true, false},
		"set_category_status": {false, true, false},
		"delete_category":     {false, false, true},
		// Customers
		"list_customers":       {true, true, false},
		"search_customers":     {true, true, false},
		"get_customer":         {true, true, false},
		"get_customer_details": {true, true, false},
		"create_customer":      {false, false, false},
		"update_customer":      {false, true, false},
		"delete_customer":      {false, false, true},
		// Orders
		"list_customer_orders": {true, true, false},
		"list_order_states":    {true, true, false},
		"get_order_state":      {true, true, false},
		"get_order_return":     {true, true, false},
		"update_order_return":  {false, true, false},
		"list_order_messages":  {true, true, false},
		"get_order_message":    {true, true, false},
	}

	if len(listRes.Tools) != len(expectedTools) {
		t.Fatalf("tool count = %d, want %d", len(listRes.Tools), len(expectedTools))
	}

	for _, tool := range listRes.Tools {
		want, ok := expectedTools[tool.Name]
		if !ok {
			t.Errorf("unexpected tool registered: %s", tool.Name)
			continue
		}
		if tool.Annotations == nil {
			t.Errorf("tool %s missing annotations", tool.Name)
			continue
		}
		if tool.Annotations.ReadOnlyHint != want.readOnly {
			t.Errorf("tool %s ReadOnlyHint = %v, want %v", tool.Name, tool.Annotations.ReadOnlyHint, want.readOnly)
		}
		if tool.Annotations.IdempotentHint != want.idempotent {
			t.Errorf("tool %s IdempotentHint = %v, want %v", tool.Name, tool.Annotations.IdempotentHint, want.idempotent)
		}
		if tool.Annotations.DestructiveHint == nil || *tool.Annotations.DestructiveHint != want.destructive {
			t.Errorf("tool %s DestructiveHint = %v, want %v", tool.Name, tool.Annotations.DestructiveHint, want.destructive)
		}
		if tool.Annotations.OpenWorldHint == nil || !*tool.Annotations.OpenWorldHint {
			t.Errorf("tool %s OpenWorldHint should be true", tool.Name)
		}
	}
}

func TestEndToEndToolCalls(t *testing.T) {
	t.Parallel()

	session, catRepo, custRepo := setupInMemorySession(t, false)
	ctx := context.Background()

	// Read: list_products
	res, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "list_products",
		Arguments: map[string]any{"limit": 10},
	})
	if err != nil {
		t.Fatalf("list_products protocol error: %v", err)
	}
	if res.IsError {
		t.Fatalf("list_products tool error: %s", firstTextContent(t, res))
	}
	if !strings.Contains(firstTextContent(t, res), "Classic Mug") {
		t.Errorf("list_products unexpected output: %s", firstTextContent(t, res))
	}

	// Write: create_product (verifying default type "standard")
	res, err = session.CallTool(ctx, &mcp.CallToolParams{
		Name: "create_product",
		Arguments: map[string]any{
			"names": map[string]string{"en-US": "Travel Tumbler"},
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("create_product failed: err=%v, isError=%v, text=%s", err, res.IsError, firstTextContent(t, res))
	}
	if !strings.Contains(firstTextContent(t, res), `"type":"standard"`) {
		t.Errorf("expected default product type standard, got: %s", firstTextContent(t, res))
	}

	// Write: update_product_stock
	res, err = session.CallTool(ctx, &mcp.CallToolParams{
		Name: "update_product_stock",
		Arguments: map[string]any{
			"productId":     42,
			"deltaQuantity": 5,
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("update_product_stock failed: err=%v, text=%s", err, firstTextContent(t, res))
	}
	if !strings.Contains(firstTextContent(t, res), `"quantity":15`) {
		t.Errorf("unexpected stock output: %s", firstTextContent(t, res))
	}

	// Write: delete_category with valid mode
	res, err = session.CallTool(ctx, &mcp.CallToolParams{
		Name: "delete_category",
		Arguments: map[string]any{
			"categoryId": 9,
			"mode":       "associate_and_disable",
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("delete_category failed: err=%v, text=%s", err, firstTextContent(t, res))
	}
	if catRepo.deletedCategoryID != 9 || catRepo.deletedMode != catalog.CategoryDeleteAssociateAndDisable {
		t.Errorf("unexpected deleted category state: id=%d mode=%s", catRepo.deletedCategoryID, catRepo.deletedMode)
	}

	// Write: delete_customer with valid deleteMethod
	res, err = session.CallTool(ctx, &mcp.CallToolParams{
		Name: "delete_customer",
		Arguments: map[string]any{
			"customerId":   15,
			"deleteMethod": "deny_registration_after",
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("delete_customer failed: err=%v, text=%s", err, firstTextContent(t, res))
	}
	if custRepo.deletedCustomerID != 15 || custRepo.deletedMethod != customer.DeleteMethodDenyRegistrationAfter {
		t.Errorf("unexpected deleted customer state: id=%d method=%s", custRepo.deletedCustomerID, custRepo.deletedMethod)
	}

	// Read: list_customer_orders & update_order_return
	res, err = session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "list_customer_orders",
		Arguments: map[string]any{"customerId": 1},
	})
	if err != nil || res.IsError || !strings.Contains(firstTextContent(t, res), `"orderId":101`) {
		t.Fatalf("list_customer_orders failed: err=%v text=%s", err, firstTextContent(t, res))
	}

	res, err = session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "update_order_return",
		Arguments: map[string]any{"orderReturnId": 8, "orderReturnStateId": 3},
	})
	if err != nil || res.IsError || !strings.Contains(firstTextContent(t, res), `"orderReturnStateId":3`) {
		t.Fatalf("update_order_return failed: err=%v text=%s", err, firstTextContent(t, res))
	}

	// Validation error returns IsError=true cleanly for LLM self-correction
	res, err = session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "delete_category",
		Arguments: map[string]any{"categoryId": 9, "mode": "invalid_mode"},
	})
	if err != nil {
		t.Fatalf("expected tool error, got protocol error: %v", err)
	}
	if !res.IsError {
		t.Fatalf("expected IsError=true for invalid delete_category mode")
	}
}

func TestReadOnlyModeBlocksAllWrites(t *testing.T) {
	t.Parallel()

	session, _, _ := setupInMemorySession(t, true)
	ctx := context.Background()

	// Read tool must still succeed.
	readRes, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "get_product",
		Arguments: map[string]any{"productId": 1},
	})
	if err != nil || readRes.IsError {
		t.Fatalf("read tool should succeed in read-only mode: err=%v text=%s", err, firstTextContent(t, readRes))
	}

	writeCalls := []mcp.CallToolParams{
		{Name: "create_product", Arguments: map[string]any{"names": map[string]string{"en-US": "Blocked"}}},
		{Name: "update_product", Arguments: map[string]any{"productId": 1, "enabled": false}},
		{Name: "update_product_stock", Arguments: map[string]any{"productId": 1, "deltaQuantity": 2}},
		{Name: "delete_product", Arguments: map[string]any{"productId": 1}},
		{Name: "create_category", Arguments: map[string]any{"names": map[string]string{"en-US": "Blocked"}, "parentCategoryId": 2}},
		{Name: "update_category", Arguments: map[string]any{"categoryId": 2, "enabled": false}},
		{Name: "set_category_status", Arguments: map[string]any{"categoryId": 2, "enabled": false}},
		{Name: "delete_category", Arguments: map[string]any{"categoryId": 2, "mode": "associate_only"}},
		{Name: "create_customer", Arguments: map[string]any{"firstName": "A", "lastName": "B", "email": "a@b.com", "password": "pw", "defaultGroupId": 3}},
		{Name: "update_customer", Arguments: map[string]any{"customerId": 1, "lastName": "X"}},
		{Name: "delete_customer", Arguments: map[string]any{"customerId": 1, "deleteMethod": "allow_registration_after"}},
		{Name: "update_order_return", Arguments: map[string]any{"orderReturnId": 1, "orderReturnStateId": 2}},
	}

	for _, call := range writeCalls {
		res, err := session.CallTool(ctx, &call)
		if err != nil {
			t.Fatalf("%s returned protocol error %v, want IsError tool result", call.Name, err)
		}
		if !res.IsError {
			t.Errorf("%s succeeded in read-only mode, want IsError=true", call.Name)
			continue
		}
		text := firstTextContent(t, res)
		if !strings.Contains(strings.ToLower(text), "read-only") {
			t.Errorf("%s error text = %q, want mention of read-only mode", call.Name, text)
		}
	}
}

func TestMultishopSchemasAndContextPropagation(t *testing.T) {
	t.Parallel()

	session, catRepo, custRepo := setupInMemorySession(t, false)
	ctx := context.Background()

	// 1. Verify all 27 registered tools expose top-level optional shopId, shopGroupId, and allShops properties.
	listRes, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(listRes.Tools) != 27 {
		t.Fatalf("tool count = %d, want 27", len(listRes.Tools))
	}

	requiredProps := []string{"shopId", "shopGroupId", "allShops"}
	for _, tool := range listRes.Tools {
		raw, err := json.Marshal(tool.InputSchema)
		if err != nil {
			t.Fatalf("marshal InputSchema for %s: %v", tool.Name, err)
		}
		var schema struct {
			Properties map[string]any `json:"properties"`
			Required   []string       `json:"required"`
		}
		if err := json.Unmarshal(raw, &schema); err != nil {
			t.Fatalf("unmarshal InputSchema for %s: %v", tool.Name, err)
		}
		for _, prop := range requiredProps {
			if _, ok := schema.Properties[prop]; !ok {
				t.Errorf("tool %s InputSchema missing top-level property %q (schema=%s)", tool.Name, prop, string(raw))
			}
			if slices.Contains(schema.Required, prop) {
				t.Errorf("tool %s InputSchema marks %q as required, want optional", tool.Name, prop)
			}
		}
	}

	// 2. Verify valid shop context overrides propagate into repository ctx.
	res, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "list_products",
		Arguments: map[string]any{"shopId": 2},
	})
	if err != nil || res.IsError {
		t.Fatalf("list_products with shopId failed: err=%v, isError=%v, text=%s", err, res.IsError, firstTextContent(t, res))
	}
	if !catRepo.hasShopCtx || catRepo.lastShopCtx != (domain.ShopContext{ShopID: 2}) {
		t.Errorf("list_products repo shopCtx = (%+v, %v), want ({ShopID:2}, true)", catRepo.lastShopCtx, catRepo.hasShopCtx)
	}

	res, err = session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "get_product",
		Arguments: map[string]any{"productId": 1, "allShops": true},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_product with allShops failed: err=%v, isError=%v, text=%s", err, res.IsError, firstTextContent(t, res))
	}
	if !catRepo.hasShopCtx || catRepo.lastShopCtx != (domain.ShopContext{AllShops: true}) {
		t.Errorf("get_product repo shopCtx = (%+v, %v), want ({AllShops:true}, true)", catRepo.lastShopCtx, catRepo.hasShopCtx)
	}

	res, err = session.CallTool(ctx, &mcp.CallToolParams{
		Name: "create_product",
		Arguments: map[string]any{
			"names":       map[string]string{"en-US": "Group Mug"},
			"shopGroupId": 3,
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("create_product with shopGroupId failed: err=%v, isError=%v, text=%s", err, res.IsError, firstTextContent(t, res))
	}
	if !catRepo.hasShopCtx || catRepo.lastShopCtx != (domain.ShopContext{ShopGroupID: 3}) {
		t.Errorf("create_product repo shopCtx = (%+v, %v), want ({ShopGroupID:3}, true)", catRepo.lastShopCtx, catRepo.hasShopCtx)
	}

	res, err = session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "get_customer",
		Arguments: map[string]any{"customerId": 1, "shopId": 4},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_customer with shopId failed: err=%v, isError=%v, text=%s", err, res.IsError, firstTextContent(t, res))
	}
	if !custRepo.hasShopCtx || custRepo.lastShopCtx != (domain.ShopContext{ShopID: 4}) {
		t.Errorf("get_customer repo shopCtx = (%+v, %v), want ({ShopID:4}, true)", custRepo.lastShopCtx, custRepo.hasShopCtx)
	}

	// Absent override leaves shop context unset in ctx.
	res, err = session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "get_product",
		Arguments: map[string]any{"productId": 1},
	})
	if err != nil || res.IsError {
		t.Fatalf("get_product without override failed: err=%v, isError=%v, text=%s", err, res.IsError, firstTextContent(t, res))
	}
	if catRepo.hasShopCtx {
		t.Errorf("expected no shop context when override omitted, got %+v", catRepo.lastShopCtx)
	}

	// 3. Verify conflicting or non-positive multishop options return IsError=true.
	invalidCalls := []struct {
		name string
		tool string
		args map[string]any
	}{
		{
			name: "conflicting shopId and allShops",
			tool: "get_product",
			args: map[string]any{"productId": 1, "shopId": 2, "allShops": true},
		},
		{
			name: "conflicting shopId and shopGroupId",
			tool: "list_products",
			args: map[string]any{"shopId": 2, "shopGroupId": 3},
		},
		{
			name: "zero shopId",
			tool: "get_product",
			args: map[string]any{"productId": 1, "shopId": 0},
		},
		{
			name: "negative shopGroupId",
			tool: "list_products",
			args: map[string]any{"shopGroupId": -1},
		},
	}

	for _, tc := range invalidCalls {
		t.Run(tc.name, func(t *testing.T) {
			res, err := session.CallTool(ctx, &mcp.CallToolParams{
				Name:      tc.tool,
				Arguments: tc.args,
			})
			if err != nil {
				t.Fatalf("%s returned protocol error %v, want IsError tool result", tc.tool, err)
			}
			if !res.IsError {
				t.Errorf("%s succeeded for %s, want IsError=true", tc.tool, tc.name)
			}
		})
	}
}

func TestDryRunSafetyGuards(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("per-call dryRun=true returns preview and performs zero repository writes", func(t *testing.T) {
		t.Parallel()
		session, catRepo, custRepo, ordRepo := setupInMemorySessionWithOptions(t, mcpserver.Options{})

		cases := []struct {
			name       string
			tool       string
			args       map[string]any
			wantMethod string
			wantPath   string
			wantShopID int
		}{
			{
				name: "create_product",
				tool: "create_product",
				args: map[string]any{
					"names":  map[string]string{"en-US": "Preview Mug"},
					"shopId": 2,
					"dryRun": true,
				},
				wantMethod: "POST",
				wantPath:   "/products",
				wantShopID: 2,
			},
			{
				name: "update_product",
				tool: "update_product",
				args: map[string]any{
					"productId": 42,
					"enabled":   false,
					"dryRun":    true,
				},
				wantMethod: "PATCH",
				wantPath:   "/products/42",
			},
			{
				name: "delete_category",
				tool: "delete_category",
				args: map[string]any{
					"categoryId": 9,
					"mode":       "associate_only",
					"dryRun":     true,
				},
				wantMethod: "DELETE",
				wantPath:   "/categories/9/associate_only",
			},
			{
				name: "delete_customer",
				tool: "delete_customer",
				args: map[string]any{
					"customerId":   15,
					"deleteMethod": "allow_registration_after",
					"dryRun":       true,
				},
				wantMethod: "DELETE",
				wantPath:   "/customers/15",
			},
			{
				name: "update_order_return",
				tool: "update_order_return",
				args: map[string]any{
					"orderReturnId":      8,
					"orderReturnStateId": 3,
					"dryRun":             true,
				},
				wantMethod: "PATCH",
				wantPath:   "/order-returns/8",
			},
		}

		for _, tc := range cases {
			res, err := session.CallTool(ctx, &mcp.CallToolParams{
				Name:      tc.tool,
				Arguments: tc.args,
			})
			if err != nil {
				t.Fatalf("%s protocol error: %v", tc.name, err)
			}
			if res.IsError {
				t.Fatalf("%s returned error: %s", tc.name, firstTextContent(t, res))
			}

			var out mcpserver.DryRunOutput
			if err := json.Unmarshal([]byte(firstTextContent(t, res)), &out); err != nil {
				t.Fatalf("%s unmarshal DryRunOutput: %v (raw=%s)", tc.name, err, firstTextContent(t, res))
			}
			if !out.DryRun {
				t.Errorf("%s DryRun = false, want true", tc.name)
			}
			if out.Tool != tc.tool {
				t.Errorf("%s Tool = %q, want %q", tc.name, out.Tool, tc.tool)
			}
			if out.Method != tc.wantMethod {
				t.Errorf("%s Method = %q, want %q", tc.name, out.Method, tc.wantMethod)
			}
			if out.Path != tc.wantPath {
				t.Errorf("%s Path = %q, want %q", tc.name, out.Path, tc.wantPath)
			}
			if !strings.Contains(out.Message, "Dry-run enabled") {
				t.Errorf("%s Message = %q, want dry-run notice", tc.name, out.Message)
			}
			if tc.wantShopID > 0 {
				if out.ShopContext == nil || out.ShopContext.ShopID != tc.wantShopID {
					t.Errorf("%s ShopContext = %+v, want ShopID=%d", tc.name, out.ShopContext, tc.wantShopID)
				}
			}
		}

		if catRepo.writeCalls != 0 || custRepo.writeCalls != 0 || ordRepo.writeCalls != 0 {
			t.Errorf("expected 0 repository write calls, got catalog=%d customer=%d order=%d",
				catRepo.writeCalls, custRepo.writeCalls, ordRepo.writeCalls)
		}
	})

	t.Run("default dry-run triggers automatically and dryRun=false overrides it", func(t *testing.T) {
		t.Parallel()
		session, catRepo, _, _ := setupInMemorySessionWithOptions(t, mcpserver.Options{DefaultDryRun: true})

		// Omitted dryRun uses server default (true).
		res, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "delete_product",
			Arguments: map[string]any{"productId": 7},
		})
		if err != nil || res.IsError {
			t.Fatalf("delete_product default dry-run failed: err=%v text=%s", err, firstTextContent(t, res))
		}
		var preview mcpserver.DryRunOutput
		if err := json.Unmarshal([]byte(firstTextContent(t, res)), &preview); err != nil {
			t.Fatalf("unmarshal DryRunOutput: %v", err)
		}
		if !preview.DryRun || preview.Path != "/products/7" {
			t.Fatalf("unexpected dry-run preview: %+v", preview)
		}
		if catRepo.writeCalls != 0 {
			t.Fatalf("expected 0 write calls under default dry-run, got %d", catRepo.writeCalls)
		}

		// Explicit dryRun=false overrides default and performs the write.
		res, err = session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "delete_product",
			Arguments: map[string]any{"productId": 7, "dryRun": false},
		})
		if err != nil || res.IsError {
			t.Fatalf("delete_product dryRun=false failed: err=%v text=%s", err, firstTextContent(t, res))
		}
		var deleted mcpserver.DeleteOutput
		if err := json.Unmarshal([]byte(firstTextContent(t, res)), &deleted); err != nil {
			t.Fatalf("unmarshal DeleteOutput: %v", err)
		}
		if !deleted.Deleted || deleted.ID != 7 {
			t.Errorf("unexpected DeleteOutput: %+v", deleted)
		}
		if catRepo.writeCalls != 1 || catRepo.deletedProductID != 7 {
			t.Errorf("expected 1 write call deleting product 7, got calls=%d id=%d", catRepo.writeCalls, catRepo.deletedProductID)
		}
	})

	t.Run("validation runs before dry-run preview", func(t *testing.T) {
		t.Parallel()
		session, catRepo, custRepo, ordRepo := setupInMemorySessionWithOptions(t, mcpserver.Options{DefaultDryRun: true})

		invalidCalls := []mcp.CallToolParams{
			{Name: "create_product", Arguments: map[string]any{"names": map[string]string{}, "dryRun": true}},
			{Name: "update_product", Arguments: map[string]any{"productId": 0, "dryRun": true}},
			{Name: "update_product_stock", Arguments: map[string]any{"productId": 1, "dryRun": true}},
			{Name: "delete_category", Arguments: map[string]any{"categoryId": 5, "mode": "bad_mode", "dryRun": true}},
			{Name: "delete_customer", Arguments: map[string]any{"customerId": 1, "deleteMethod": "bad", "dryRun": true}},
			{Name: "update_order_return", Arguments: map[string]any{"orderReturnId": 1, "orderReturnStateId": 0, "dryRun": true}},
		}

		for _, call := range invalidCalls {
			res, err := session.CallTool(ctx, &call)
			if err != nil {
				t.Fatalf("%s returned protocol error: %v", call.Name, err)
			}
			if !res.IsError {
				t.Errorf("%s succeeded with invalid input under dryRun=true, want IsError=true", call.Name)
			}
		}

		if catRepo.writeCalls != 0 || custRepo.writeCalls != 0 || ordRepo.writeCalls != 0 {
			t.Errorf("expected 0 writes on invalid dry-run calls")
		}
	})

	t.Run("read-only mode blocks even when dryRun=true", func(t *testing.T) {
		t.Parallel()
		session, catRepo, _, _ := setupInMemorySessionWithOptions(t, mcpserver.Options{
			ReadOnly:      true,
			DefaultDryRun: true,
		})

		res, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "delete_product",
			Arguments: map[string]any{"productId": 1, "dryRun": true},
		})
		if err != nil {
			t.Fatalf("protocol error: %v", err)
		}
		if !res.IsError {
			t.Fatalf("expected IsError=true when read-only and dryRun=true")
		}
		if !strings.Contains(strings.ToLower(firstTextContent(t, res)), "read-only") {
			t.Errorf("expected read-only error message, got: %s", firstTextContent(t, res))
		}
		if catRepo.writeCalls != 0 {
			t.Errorf("expected 0 writes in read-only mode, got %d", catRepo.writeCalls)
		}
	})

	t.Run("dryRun schema exposed only on the 12 mutating tools", func(t *testing.T) {
		t.Parallel()
		session, _, _, _ := setupInMemorySessionWithOptions(t, mcpserver.Options{})
		listRes, err := session.ListTools(ctx, nil)
		if err != nil {
			t.Fatalf("ListTools: %v", err)
		}

		mutating := map[string]bool{
			"create_product":       true,
			"update_product":       true,
			"update_product_stock": true,
			"delete_product":       true,
			"create_category":      true,
			"update_category":      true,
			"set_category_status":  true,
			"delete_category":      true,
			"create_customer":      true,
			"update_customer":      true,
			"delete_customer":      true,
			"update_order_return":  true,
		}

		for _, tool := range listRes.Tools {
			raw, err := json.Marshal(tool.InputSchema)
			if err != nil {
				t.Fatalf("marshal InputSchema for %s: %v", tool.Name, err)
			}
			var schema struct {
				Properties map[string]any `json:"properties"`
				Required   []string       `json:"required"`
			}
			if err := json.Unmarshal(raw, &schema); err != nil {
				t.Fatalf("unmarshal InputSchema for %s: %v", tool.Name, err)
			}
			_, hasDryRun := schema.Properties["dryRun"]
			if mutating[tool.Name] {
				if !hasDryRun {
					t.Errorf("mutating tool %s missing dryRun property", tool.Name)
				}
				if slices.Contains(schema.Required, "dryRun") {
					t.Errorf("mutating tool %s marks dryRun as required, want optional", tool.Name)
				}
			} else if hasDryRun {
				t.Errorf("read-only tool %s unexpectedly exposes dryRun property", tool.Name)
			}
		}
	})
}

func TestToolsetConditionalRegistration(t *testing.T) {
	t.Parallel()

	catalogTools := []string{
		"list_products",
		"search_products",
		"get_product",
		"create_product",
		"update_product",
		"update_product_stock",
		"delete_product",
		"list_categories",
		"get_category",
		"create_category",
		"update_category",
		"set_category_status",
		"delete_category",
	}
	customerTools := []string{
		"list_customers",
		"search_customers",
		"get_customer",
		"get_customer_details",
		"create_customer",
		"update_customer",
		"delete_customer",
	}
	orderTools := []string{
		"list_customer_orders",
		"list_order_states",
		"get_order_state",
		"get_order_return",
		"update_order_return",
		"list_order_messages",
		"get_order_message",
	}

	allTools := make([]string, 0, len(catalogTools)+len(customerTools)+len(orderTools))
	allTools = append(allTools, catalogTools...)
	allTools = append(allTools, customerTools...)
	allTools = append(allTools, orderTools...)

	customersAndOrders := make([]string, 0, len(customerTools)+len(orderTools))
	customersAndOrders = append(customersAndOrders, customerTools...)
	customersAndOrders = append(customersAndOrders, orderTools...)

	tests := []struct {
		name      string
		opts      mcpserver.Options
		wantTools []string
	}{
		{
			name:      "catalog only registers 13 catalog tools",
			opts:      mcpserver.Options{Toolsets: []string{"catalog"}},
			wantTools: catalogTools,
		},
		{
			name:      "customers only registers 7 customer tools",
			opts:      mcpserver.Options{Toolsets: []string{"customers"}},
			wantTools: customerTools,
		},
		{
			name:      "orders only registers 7 order tools",
			opts:      mcpserver.Options{Toolsets: []string{"orders"}},
			wantTools: orderTools,
		},
		{
			name:      "customers and orders registers 14 tools with no catalog tools",
			opts:      mcpserver.Options{Toolsets: []string{"customers", "orders"}},
			wantTools: customersAndOrders,
		},
		{
			name:      "empty options registers all 27 tools",
			opts:      mcpserver.Options{},
			wantTools: allTools,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			session, _, _, _ := setupInMemorySessionWithOptions(t, tc.opts)
			listRes, err := session.ListTools(context.Background(), nil)
			if err != nil {
				t.Fatalf("ListTools: %v", err)
			}

			got := make([]string, 0, len(listRes.Tools))
			for _, tool := range listRes.Tools {
				got = append(got, tool.Name)
			}
			slices.Sort(got)

			want := slices.Clone(tc.wantTools)
			slices.Sort(want)

			if !slices.Equal(got, want) {
				t.Errorf("registered tools (%d) = %v, want (%d) = %v", len(got), got, len(want), want)
			}
		})
	}

	t.Run("nil services are skipped safely", func(t *testing.T) {
		t.Parallel()
		catRepo := &mockCatalogRepo{}
		server := mcpserver.NewWithOptions("test", mcpserver.Services{
			Catalog: catalog.NewService(catRepo, catRepo, false),
		}, mcpserver.Options{}, nil)

		serverTransport, clientTransport := mcp.NewInMemoryTransports()
		ctx := context.Background()
		serverSession, err := server.Connect(ctx, serverTransport, nil)
		if err != nil {
			t.Fatalf("server.Connect: %v", err)
		}
		t.Cleanup(func() { _ = serverSession.Close() })

		client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, nil)
		clientSession, err := client.Connect(ctx, clientTransport, nil)
		if err != nil {
			t.Fatalf("client.Connect: %v", err)
		}
		t.Cleanup(func() { _ = clientSession.Close() })

		listRes, err := clientSession.ListTools(ctx, nil)
		if err != nil {
			t.Fatalf("ListTools: %v", err)
		}
		if len(listRes.Tools) != len(catalogTools) {
			t.Fatalf("tool count = %d, want %d", len(listRes.Tools), len(catalogTools))
		}
	})
}
