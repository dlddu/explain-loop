// Command explain-loop serves the explain-loop MCP endpoint over HTTP.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dlddu/explain-loop/internal/auth"
	"github.com/dlddu/explain-loop/internal/capture"
	"github.com/dlddu/explain-loop/internal/registry"
	"github.com/dlddu/explain-loop/internal/server"
	"github.com/dlddu/explain-loop/internal/version"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "0.0.0.0:8080"
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	opts, err := buildOptions(ctx)
	if err != nil {
		slog.Error("startup failed", "error", err)
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           server.App(opts),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("listening", "addr", addr, "version", version.Version)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown failed", "error", err)
	}
}

// buildOptions wires the registry, the request store and the bearer gate.
//
// 인증이 설정되지 않은 상태로 데이터 도구를 노출하지 않는다 — /mcp 는 공개
// 주소로 노출되므로 인증 없는 도구는 곧 데이터 노출이다. 인증 설정을 잊은
// 배포는 도구 없는 서버로 뜬다(안전한 쪽).
func buildOptions(ctx context.Context) (server.Options, error) {
	authCfg, err := auth.FromEnv(ctx)
	switch {
	case err != nil:
		slog.Warn("oauth is not configured — data tools stay closed", "error", err)
		return server.Options{}, nil
	case authCfg == nil:
		slog.Warn("oauth is disabled (MCP_AUTH_DISABLED) — data tools are served without a bearer token")
	}

	reg, err := registry.Open(dataDir())
	if err != nil {
		return server.Options{}, err
	}
	store, err := capture.Open(dataDir())
	if err != nil {
		return server.Options{}, err
	}
	return server.Options{Registry: reg, Capture: store, Auth: authCfg}, nil
}

// dataDir is where the pattern registry is kept. The deployment mounts /data.
func dataDir() string {
	if dir := os.Getenv("DATA_DIR"); dir != "" {
		return dir
	}
	return "/data"
}
