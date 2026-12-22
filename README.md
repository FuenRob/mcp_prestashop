# mcp-prestashop

A Model Context Protocol (MCP) server written in Go for **PrestaShop 9** using the official Go MCP SDK (`github.com/modelcontextprotocol/go-sdk/mcp`) and the PrestaShop 9 **Admin API** (`ps_apiresources` + OAuth2 Client Credentials).

## Architecture

`mcp-prestashop` follows **Hexagonal Architecture (Ports & Adapters)** combined with **Screaming Architecture**, organizing code by PrestaShop business domains (`catalog`, `customer`, `order`) rather than technical layers alone.

```text
                ┌──────────────────────────────────────┐
                │   MCP Client (Antigravity / Claude   │
                │         Desktop / Cursor)            │
                └──────────────────┬───────────────────┘
                                   │ JSON-RPC over stdio (stdout/stdin)
                                   ▼
                ┌──────────────────────────────────────┐
                │  Inbound Adapter: internal/adapter/  │
                │              mcpserver               │
                │  (27 curated tools, schemas, logs)   │
                └──────────────────┬───────────────────┘
                                   │ calls domain services
                                   ▼
      ┌────────────────────────────────────────────────────────────┐
      │              Domain Core: internal/domain/                 │
      │  ┌──────────────┐   ┌──────────────┐   ┌───────────────┐   │
      │  │   catalog    │   │   customer   │   │     order     │   │
      │  │ Product/Cat  │   │  Customers   │   │ Orders/States │   │
      │  │ Service+Port │   │ Service+Port │   │ Returns/Msgs  │   │
      │  └──────┬───────┘   └──────┬───────┘   └───────┬───────┘   │
      │         │   Validation & Read-Only Guard       │           │
      └─────────┼──────────────────┼───────────────────┼───────────┘
                │                  │                   │ outbound ports
                ▼                  ▼                   ▼
                ┌──────────────────────────────────────┐
                │ Outbound Adapter: internal/adapter/  │
                │              prestashop              │
                │  (OAuth2 token cache, 401 retry,     │
                │   HTTP client, pagination, errors)   │
                └──────────────────┬───────────────────┘
                                   │ HTTPS / JSON + OAuth2 Bearer
                                   ▼
                ┌──────────────────────────────────────┐
                │    PrestaShop 9 Admin API            │
                │    (/admin-api/* via ps_apiresources)│
                └──────────────────────────────────────┘
```

### Project Layout

```text
mcp-prestashop/
├── cmd/mcp-prestashop/main.go               # Composition root & stdio server lifecycle
├── internal/
│   ├── config/                              # Environment parsing, URL normalization, defaults
│   ├── domain/
│   │   ├── common.go                        # Shared pagination, Decimal, typed APIError
│   │   ├── catalog/                         # Products & Categories entities, ports, service
│   │   ├── customer/                        # Customers entities, ports, service
│   │   └── order/                           # Customer orders, order states, returns, messages
│   └── adapter/
│       ├── prestashop/                      # OAuth2 token provider & Admin API repositories
│       └── mcpserver/                       # Official Go MCP SDK server & tool registrations
├── .env.example
├── go.mod
└── README.md
```

---

## PrestaShop 9 Admin API Setup

Before running `mcp-prestashop`, configure OAuth2 access in your PrestaShop 9 Back Office:

1. **Enable the Admin API feature**:
   - Go to **Advanced Parameters -> New & Experimental Features** and enable **Admin API** (enabled by default on fresh PrestaShop 9 installations).
2. **Verify `ps_apiresources` is installed**:
   - Go to **Modules -> Module Manager** and confirm that **PrestaShop API Resources (`ps_apiresources`)** is installed and active. This official module exposes the REST resources under `/admin-api`.
3. **Create an OAuth2 API Client**:
   - Go to **Advanced Parameters -> API Client -> Add new API client**.
   - Enter a client name and description, enable the client, and copy the generated **Client ID** and **Client Secret**.
4. **Assign Required Scopes**:
   - **Full read/write mode (default)**:
     - `product_read`, `product_write`
     - `category_read`, `category_write`
     - `customer_read`, `customer_write`
     - `order_state_read`
     - `order_return_read`, `order_return_write`
     - `order_message_read`
   - **Read-only mode (`PRESTASHOP_READ_ONLY=true`)**:
     - `product_read`, `category_read`, `customer_read`, `order_state_read`, `order_return_read`, `order_message_read`

> **Note:** PrestaShop 9 returns `400`/`401` on `/admin-api/access_token` if you request a scope that is not enabled on the API Client. Make sure `PRESTASHOP_SCOPES` (or the defaults above) only includes scopes granted to your API Client.

---

## Building from Source

Requires **Go 1.24+**.

```bash
# Run tests with race detector
go test -v -race ./...

# Build binary (macOS / Linux)
go build -o bin/mcp-prestashop ./cmd/mcp-prestashop

# Build binary (Windows PowerShell)
go build -o bin/mcp-prestashop.exe ./cmd/mcp-prestashop
```

---

## Environment Variables

Copy `.env.example` for reference. All configuration is passed through environment variables (typically in your MCP client's `env` block):

| Variable | Required | Default | Description |
|---|---|---|---|
| `PRESTASHOP_BASE_URL` | Yes | — | Store root URL (e.g. `https://shop.example.com`). Trailing slashes and `/admin-api` suffixes are normalized automatically. |
| `PRESTASHOP_CLIENT_ID` | Yes | — | OAuth2 Client ID from PrestaShop 9 Back Office. |
| `PRESTASHOP_CLIENT_SECRET` | Yes | — | OAuth2 Client Secret from PrestaShop 9 Back Office. |
| `PRESTASHOP_SCOPES` | No | Full or Read-Only defaults | Space- or comma-separated OAuth2 scopes requested from `/admin-api/access_token`. |
| `PRESTASHOP_TIMEOUT` | No | `30s` | HTTP timeout in Go duration format (e.g. `15s`, `1m`). |
| `PRESTASHOP_READ_ONLY` | No | `false` | When `true`, blocks all write/delete operations in domain services and defaults `PRESTASHOP_SCOPES` to read-only scopes. |
| `PRESTASHOP_INSECURE_TLS` | No | `false` | Skip TLS certificate verification (useful for local development stores with self-signed certificates). |
| `PRESTASHOP_SHOP_ID` | No | — | Multishop context: positive shop ID injected as `shopId=<id>` on Admin API requests. Mutually exclusive with `PRESTASHOP_SHOP_GROUP_ID` and `PRESTASHOP_ALL_SHOPS`. |
| `PRESTASHOP_SHOP_GROUP_ID` | No | — | Multishop context: positive shop group ID injected as `shopGroupId=<id>` on Admin API requests. Mutually exclusive with `PRESTASHOP_SHOP_ID` and `PRESTASHOP_ALL_SHOPS`. |
| `PRESTASHOP_ALL_SHOPS` | No | `false` | Multishop context: when `true`, injects `allShops=1` on Admin API requests. Mutually exclusive with `PRESTASHOP_SHOP_ID` and `PRESTASHOP_SHOP_GROUP_ID`. |
| `LOG_LEVEL` | No | `info` | Structured JSON log level written strictly to `stderr` (`debug`, `info`, `warn`, `error`). |

### Multishop Context

Startup environment variables (`PRESTASHOP_SHOP_ID`, `PRESTASHOP_SHOP_GROUP_ID`, or `PRESTASHOP_ALL_SHOPS`) configure the default multishop context applied to every PrestaShop 9 Admin API request.

In addition, every MCP tool accepts optional `shopId`, `shopGroupId`, or `allShops` arguments (mutually exclusive) to override the multishop context for a single call without restarting the server. When omitted, the tool falls back to the configured startup default.

---

## MCP Client Configuration

### Antigravity

Add `prestashop` to your Antigravity `mcp_config.json`:

- **Windows path**: `%USERPROFILE%\.gemini\antigravity\mcp_config.json` (use double backslashes `\\` or forward slashes `/` in the binary path)
- **macOS / Linux path**: `~/.gemini/antigravity/mcp_config.json`

```json
{
  "mcpServers": {
    "prestashop": {
      "command": "C:/path/to/mcp-prestashop/bin/mcp-prestashop.exe",
      "env": {
        "PRESTASHOP_BASE_URL": "https://shop.example.com",
        "PRESTASHOP_CLIENT_ID": "your_client_id",
        "PRESTASHOP_CLIENT_SECRET": "your_client_secret",
        "PRESTASHOP_READ_ONLY": "false",
        "LOG_LEVEL": "info"
      }
    }
  }
}
```

### Claude Desktop

Add `prestashop` to your Claude Desktop configuration file:

- **Windows**: `%APPDATA%\Claude\claude_desktop_config.json`
- **macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`

```json
{
  "mcpServers": {
    "prestashop": {
      "command": "/usr/local/bin/mcp-prestashop",
      "env": {
        "PRESTASHOP_BASE_URL": "https://shop.example.com",
        "PRESTASHOP_CLIENT_ID": "your_client_id",
        "PRESTASHOP_CLIENT_SECRET": "your_client_secret",
        "PRESTASHOP_READ_ONLY": "false"
      }
    }
  }
}
```

*(On Windows, set `"command"` to `"C:\\path\\to\\mcp-prestashop\\bin\\mcp-prestashop.exe"`.)*

### Cursor

Add `prestashop` to `.cursor/mcp.json` (project-level) or `~/.cursor/mcp.json` (global):

```json
{
  "mcpServers": {
    "prestashop": {
      "command": "/usr/local/bin/mcp-prestashop",
      "env": {
        "PRESTASHOP_BASE_URL": "https://shop.example.com",
        "PRESTASHOP_CLIENT_ID": "your_client_id",
        "PRESTASHOP_CLIENT_SECRET": "your_client_secret",
        "PRESTASHOP_READ_ONLY": "false"
      }
    }
  }
}
```

### OpenCode

Add `prestashop` under `"mcp"` in `~/.config/opencode/opencode.json` (global) or `opencode.json` (project-level):

```json
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "prestashop": {
      "type": "local",
      "enabled": true,
      "command": [
        "C:\\path\\to\\mcp-prestashop\\bin\\mcp-prestashop.exe"
      ],
      "environment": {
        "PRESTASHOP_BASE_URL": "https://shop.example.com",
        "PRESTASHOP_CLIENT_ID": "your_client_id",
        "PRESTASHOP_CLIENT_SECRET": "your_client_secret",
        "PRESTASHOP_SHOP_ID": "1",
        "PRESTASHOP_READ_ONLY": "false"
      }
    }
  }
}
```

Verify the connection with `opencode mcp list`.

---

## PrestaShop 9 `ps_apiresources` Order Coverage

The official PrestaShop 9 `ps_apiresources` module exposes customer-scoped order listings (`GET /customers/{customerId}/orders`), order states (`/order-states`), order returns (`/order-returns`), and order message templates (`/order-messages`), rather than a global `/orders` CRUD endpoint.

Because `mcp-prestashop` isolates the order bounded context behind `internal/domain/order.Repository` and `internal/adapter/prestashop.OrderRepository`, adding global `/orders` endpoints when PrestaShop ships them in a future `ps_apiresources` release requires only:

1. Adding the new methods to `internal/domain/order.Repository` and `order.Service`.
2. Implementing the HTTP calls in `internal/adapter/prestashop/order_repository.go`.
3. Registering the corresponding tools in `internal/adapter/mcpserver/order_tools.go`.

No changes to authentication, transport, or other domain modules are needed.

### Troubleshooting `ps_apiresources` Versions

PrestaShop 9.0 ships with an early release of `ps_apiresources` (`v0.1.0`) whose catalog endpoints use singular single-resource paths (e.g. `/product/{id}`, `/category/{id}`) and `"active"` status fields, and which does not yet include Customer or Order Admin API scopes/endpoints.

- `mcp-prestashop` automatically handles `ps_apiresources` `v0.1.0`–`v0.10.x` catalog differences (singular route fallback on Symfony `"No route found"` 404s, `"active"`/`"enabled"` field decoding, and empty `"filters": []` arrays).
- If OAuth2 token requests fail with `invalid_scope` for `customer_*` or `order_*` scopes on a PrestaShop 9.0 store, either upgrade the **PrestaShop API Resources (`ps_apiresources`)** module in **Modules -> Module Manager** to unlock Customer and Order Admin API scopes/endpoints, or restrict `PRESTASHOP_SCOPES` to the scopes supported by your installed module version (e.g. `product_read product_write category_read category_write`).

---

## Registered MCP Tools

### Catalog — Products

| Tool | Admin API Endpoint | Access | Notes |
|---|---|---|---|
| `list_products` | `GET /products` | Read-only | Supports `limit`, `offset`, `orderBy`, `sortOrder`, `filters` |
| `search_products` | `GET /products/search` | Read-only | Search by `phrase`, `isoCode`, optional `resultsLimit` & `orderId` |
| `get_product` | `GET /products/{productId}` | Read-only | Full localized product resource |
| `create_product` | `POST /products` | Write | Defaults `type` to `standard` |
| `update_product` | `PATCH /products/{productId}` | Write (idempotent) | Partial update — only provided fields are sent |
| `update_product_stock` | `PATCH /products/{productId}/stock` | Write | Stock delta, out-of-stock rule, location (**PrestaShop >= 9.2.0**) |
| `delete_product` | `DELETE /products/{productId}` | Destructive | Permanently deletes a product |

### Catalog — Categories

| Tool | Admin API Endpoint | Access | Notes |
|---|---|---|---|
| `list_categories` | `GET /categories` | Read-only | Paginated category list |
| `get_category` | `GET /categories/{categoryId}` | Read-only | Full localized category resource |
| `create_category` | `POST /categories` | Write | Requires localized `names` and `parentCategoryId` |
| `update_category` | `PATCH /categories/{categoryId}` | Write (idempotent) | Partial update |
| `set_category_status` | `PATCH /categories/{categoryId}/status` | Write (idempotent) | Enable or disable a category |
| `delete_category` | `DELETE /categories/{categoryId}/{mode}` | Destructive | `mode`: `associate_and_disable`, `associate_only`, or `remove_associated` |

### Customers

| Tool | Admin API Endpoint | Access | Notes |
|---|---|---|---|
| `list_customers` | `GET /customers` | Read-only | Paginated customer list |
| `search_customers` | `GET /customers/search` | Read-only | Supports both `< 9.2.2` object map and `>= 9.2.2` array responses |
| `get_customer` | `GET /customers/{customerId}` | Read-only | Full customer profile |
| `get_customer_details` | `GET /customers/{customerId}/details` | Read-only | Extended customer overview (**PrestaShop >= 9.2.2**) |
| `create_customer` | `POST /customers` | Write | Defaults `groupIds` to `[defaultGroupId]` if omitted |
| `update_customer` | `PATCH /customers/{customerId}` | Write (idempotent) | Partial update |
| `delete_customer` | `DELETE /customers/{customerId}` | Destructive | `deleteMethod`: `allow_registration_after` or `deny_registration_after` |

### Orders

| Tool | Admin API Endpoint | Access | Notes |
|---|---|---|---|
| `list_customer_orders` | `GET /customers/{customerId}/orders` | Read-only | Orders placed by a specific customer |
| `list_order_states` | `GET /order-states` | Read-only | Paginated order state definitions |
| `get_order_state` | `GET /order-states/{orderStateId}` | Read-only | Full localized order state configuration |
| `get_order_return` | `GET /order-returns/{orderReturnId}` | Read-only | Order return (RMA) record |
| `update_order_return` | `PATCH /order-returns/{orderReturnId}` | Write (idempotent) | Updates `orderReturnStateId` |
| `list_order_messages` | `GET /order-messages` | Read-only | Paginated predefined order message templates |
| `get_order_message` | `GET /order-messages/{orderMessageId}` | Read-only | Full localized order message template |
