package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// jwksServer serves an OIDC discovery document and a JWKS for one RSA key.
func jwksServer(t *testing.T, key *rsa.PrivateKey, kid string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	// srv 는 아래에서 만들어지므로 주소를 담을 공간을 먼저 잡아 둔다.
	var baseURL string
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":   baseURL,
			"jwks_uri": baseURL + "/jwks",
		})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]any{{
				"kid": kid,
				"kty": "RSA",
				"n":   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
				"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
			}},
		})
	})
	srv := httptest.NewServer(mux)
	baseURL = srv.URL
	t.Cleanup(srv.Close)
	return srv
}

func signToken(t *testing.T, key *rsa.PrivateKey, kid, issuer, audience string) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.RegisteredClaims{
		Subject:   "user-1",
		Issuer:    issuer,
		Audience:  jwt.ClaimStrings{audience},
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	})
	token.Header["kid"] = kid
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return signed
}

// 유효한 RS256 토큰은 통과한다.
func TestRequireBearerAcceptsValidToken(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("key: %v", err)
	}
	srv := jwksServer(t, key, "kid-1")
	issuer := srv.URL

	t.Setenv("MCP_OAUTH_ISSUER", issuer)
	t.Setenv("MCP_OAUTH_AUDIENCE", "explain-loop")
	cfg, err := FromEnv(t.Context())
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if cfg == nil {
		t.Fatal("FromEnv returned no config")
	}

	called := false
	handler := cfg.RequireBearer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	req.Header.Set("Authorization", "Bearer "+signToken(t, key, "kid-1", issuer, "explain-loop"))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if !called {
		t.Fatalf("valid token was refused, status %d, body %s", rec.Code, rec.Body.String())
	}
}

// 토큰이 없거나 틀리면 401 이고 뒤쪽 핸들러로 가지 않는다.
func TestRequireBearerRejects(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("key: %v", err)
	}
	srv := jwksServer(t, key, "kid-1")
	issuer := srv.URL

	t.Setenv("MCP_OAUTH_ISSUER", issuer)
	t.Setenv("MCP_OAUTH_AUDIENCE", "explain-loop")
	cfg, err := FromEnv(t.Context())
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}

	called := false
	handler := cfg.RequireBearer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))

	cases := map[string]string{
		"토큰 없음":        "",
		"잘못된 scheme":   "Basic abc",
		"서명이 다른 토큰":    "Bearer " + signToken(t, mustKey(t), "kid-1", issuer, "explain-loop"),
		"audience 불일치": "Bearer " + signToken(t, key, "kid-1", issuer, "other-service"),
	}
	for name, header := range cases {
		t.Run(name, func(t *testing.T) {
			called = false
			req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
			if header != "" {
				req.Header.Set("Authorization", header)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if called {
				t.Error("unauthenticated request reached the handler")
			}
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401", rec.Code)
			}
			if !strings.HasPrefix(rec.Header().Get("WWW-Authenticate"), "Bearer ") {
				t.Errorf("WWW-Authenticate = %q, want a Bearer challenge", rec.Header().Get("WWW-Authenticate"))
			}
		})
	}
}

// 인증 설정이 없으면 FromEnv 가 오류를 낸다 — 조용히 인증 없는 상태로 두지 않는다.
func TestFromEnvRequiresConfiguration(t *testing.T) {
	t.Setenv("MCP_OAUTH_ISSUER", "")
	t.Setenv("MCP_OAUTH_AUDIENCE", "")
	os.Unsetenv("MCP_AUTH_DISABLED")

	if _, err := FromEnv(t.Context()); err == nil {
		t.Fatal("FromEnv accepted a missing configuration")
	}
}

// MCP_AUTH_DISABLED 는 명시적으로만 인증을 끈다.
func TestFromEnvDisabled(t *testing.T) {
	t.Setenv("MCP_AUTH_DISABLED", "1")
	cfg, err := FromEnv(t.Context())
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if cfg != nil {
		t.Fatal("FromEnv returned a config while auth is disabled")
	}
}

func mustKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("key: %v", err)
	}
	return key
}
