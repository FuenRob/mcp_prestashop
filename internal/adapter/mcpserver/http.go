package mcpserver

import (
	"crypto/subtle"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const defaultHTTPPath = "/mcp"

// HTTPOptions configures the optional Streamable HTTP transport handler.
type HTTPOptions struct {
	Version        string
	Path           string
	AuthToken      string
	Stateless      bool
	SessionTimeout time.Duration
	Logger         *slog.Logger
}

// NewHTTPHandler constructs an http.Handler serving GET /healthz and the MCP Streamable HTTP endpoint.
func NewHTTPHandler(server *mcp.Server, opts HTTPOptions) http.Handler {
	mux := http.NewServeMux()

	healthPayload, _ := json.Marshal(struct {
		Status  string `json:"status"`
		Version string `json:"version"`
	}{
		Status:  "ok",
		Version: opts.Version,
	})

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(healthPayload)
	})

	path := strings.TrimSpace(opts.Path)
	if path == "" {
		path = defaultHTTPPath
	} else if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	var mcpHandler http.Handler = mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{
		Stateless:      opts.Stateless,
		Logger:         opts.Logger,
		SessionTimeout: opts.SessionTimeout,
	})

	authToken := strings.TrimSpace(opts.AuthToken)
	if authToken != "" {
		mcpHandler = bearerAuthMiddleware(authToken, mcpHandler)
	}

	mux.Handle(path, mcpHandler)
	return mux
}

func bearerAuthMiddleware(expectedToken string, next http.Handler) http.Handler {
	expectedBytes := []byte(expectedToken)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scheme, token, ok := strings.Cut(strings.TrimSpace(r.Header.Get("Authorization")), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") {
			writeUnauthorized(w)
			return
		}
		token = strings.TrimSpace(token)
		if subtle.ConstantTimeCompare([]byte(token), expectedBytes) != 1 {
			writeUnauthorized(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
}
