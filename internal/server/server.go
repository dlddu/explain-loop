// Package server wires the HTTP routes.
package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/dlddu/explain-loop/internal/auth"
	"github.com/dlddu/explain-loop/internal/capture"
	"github.com/dlddu/explain-loop/internal/mcp"
	"github.com/dlddu/explain-loop/internal/registry"
	"github.com/dlddu/explain-loop/internal/version"
)

type health struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// Options configures App.
type Options struct {
	// Registry 가 nil 이면 데이터 읽고 쓰는 도구를 노출하지 않는다.
	Registry *registry.Registry

	// Capture 가 nil 이면 요청 수집 도구를 노출하지 않는다.
	Capture *capture.Store

	// Auth 가 nil 이면 인증 없이 /mcp 를 연다 (MCP_AUTH_DISABLED=1 — 로컬·kind e2e 전용).
	Auth *auth.Config
}

// App builds the HTTP handler.
//
// /mcp 는 공개 주소로 노출되므로 데이터를 읽고 쓰는 도구는 OAuth Bearer 검증을
// 통과한 요청에만 닿는다. 인증이 설정되지 않은 상태에서는 데이터 도구 자체를
// 등록하지 않는다 — 인증 없는 도구는 노출하지 않는 편이 낫다.
func App(opts Options) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", root)
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("GET /readyz", readyz)

	mcpHandler := mcp.NewHandler(opts.Registry, opts.Capture)
	if opts.Auth != nil {
		mux.Handle("POST /mcp", opts.Auth.RequireBearer(mcpHandler))
		mux.Handle("GET /.well-known/oauth-protected-resource", opts.Auth.MetadataHandler())
	} else {
		mux.Handle("POST /mcp", mcpHandler)
	}
	return logging(mux)
}

func root(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(version.Name))
}

func healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, health{Status: "ok", Version: version.Version})
}

func readyz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, health{Status: "ready", Version: version.Version})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			return
		}
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "status", rec.status, "duration", time.Since(start))
	})
}
