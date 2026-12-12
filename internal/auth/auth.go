// Package auth protects the MCP endpoint with OAuth 2.0 bearer tokens.
//
// 검증 경로는 homelab-k3s-mcp 와 같다: issuer 의 OIDC discovery 문서가 가리키는
// JWKS 에서 RSA 공개키를 받아 RS256 토큰의 서명을 확인한다(발급자는 Authelia).
//
// MCP_OAUTH_ISSUER 와 MCP_OAUTH_AUDIENCE 가 없으면 /mcp 는 도구를 하나도
// 노출하지 않는다. 배포는 공개 주소로 노출되므로 인증 없는 /mcp 는 패턴 데이터를
// 그대로 내놓는 경로가 된다.
package auth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const httpClientTimeout = 10 * time.Second

// Config holds the OAuth configuration for the /mcp gate.
type Config struct {
	Issuer   string
	Audience string
	Resource string

	jwksURI string
	http    *http.Client

	mu   sync.RWMutex
	keys map[string]*rsa.PublicKey
}

type providerMetadata struct {
	JWKSURI string `json:"jwks_uri"`
}

type jwks struct {
	Keys []jwk `json:"keys"`
}

type jwk struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// FromEnv builds the OAuth configuration from the environment.
//
// nil, nil 은 인증을 끈 상태다(로컬·CI 전용). issuer·audience 가 없으면 오류다 —
// 호출자는 그 오류를 받아 /mcp 를 닫아야 한다(열어 두는 쪽이 위험하다).
func FromEnv(ctx context.Context) (*Config, error) {
	if disabled := os.Getenv("MCP_AUTH_DISABLED"); disabled == "1" || disabled == "true" {
		return nil, nil
	}

	issuer := strings.TrimRight(os.Getenv("MCP_OAUTH_ISSUER"), "/")
	audience := os.Getenv("MCP_OAUTH_AUDIENCE")
	if issuer == "" || audience == "" {
		return nil, fmt.Errorf("oauth is not configured: set MCP_OAUTH_ISSUER and MCP_OAUTH_AUDIENCE, or MCP_AUTH_DISABLED=1")
	}

	resource := os.Getenv("MCP_OAUTH_RESOURCE")
	if resource == "" {
		resource = audience
	}

	httpClient := &http.Client{Timeout: httpClientTimeout}
	metadataURL := issuer + "/.well-known/openid-configuration"
	var metadata providerMetadata
	if err := getJSON(ctx, httpClient, metadataURL, &metadata); err != nil {
		return nil, fmt.Errorf("fetch %s: %w", metadataURL, err)
	}
	if metadata.JWKSURI == "" {
		return nil, fmt.Errorf("%s has no jwks_uri", metadataURL)
	}

	c := &Config{
		Issuer:   issuer,
		Audience: audience,
		Resource: resource,
		jwksURI:  metadata.JWKSURI,
		http:     httpClient,
		keys:     map[string]*rsa.PublicKey{},
	}
	if err := c.refreshKeys(ctx); err != nil {
		// 키를 못 받아도 기동은 한다 — 요청 때 다시 시도한다. 검증이 통과하지 못할 뿐이다.
		slog.Warn("oauth jwks fetch failed, retrying per request", "error", err)
	}
	return c, nil
}

func getJSON(ctx context.Context, client *http.Client, url string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("status %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Config) refreshKeys(ctx context.Context) error {
	newKeys, err := fetchRSAKeys(ctx, c.http, c.jwksURI)
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.keys = newKeys
	c.mu.Unlock()
	return nil
}

func fetchRSAKeys(ctx context.Context, client *http.Client, jwksURI string) (map[string]*rsa.PublicKey, error) {
	var set jwks
	if err := getJSON(ctx, client, jwksURI, &set); err != nil {
		return nil, fmt.Errorf("fetch %s: %w", jwksURI, err)
	}

	newKeys := map[string]*rsa.PublicKey{}
	for _, k := range set.Keys {
		if k.Kty != "RSA" || k.N == "" || k.E == "" {
			continue
		}
		key, err := rsaPublicKey(k.N, k.E)
		if err != nil {
			continue
		}
		newKeys[k.Kid] = key
	}
	if len(newKeys) == 0 {
		return nil, fmt.Errorf("jwks contains no usable RSA keys")
	}
	return newKeys, nil
}

func rsaPublicKey(nStr, eStr string) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(nStr)
	if err != nil {
		return nil, err
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(eStr)
	if err != nil {
		return nil, err
	}

	padded := make([]byte, 8)
	copy(padded[8-len(eBytes):], eBytes)

	return &rsa.PublicKey{
		N: new(big.Int).SetBytes(nBytes),
		E: int(binary.BigEndian.Uint64(padded)),
	}, nil
}

func (c *Config) keyForKid(ctx context.Context, kid string) *rsa.PublicKey {
	c.mu.RLock()
	key := c.keys[kid]
	c.mu.RUnlock()
	if key != nil {
		return key
	}
	if err := c.refreshKeys(ctx); err != nil {
		return nil
	}
	c.mu.RLock()
	key = c.keys[kid]
	c.mu.RUnlock()
	return key
}

func (c *Config) verify(ctx context.Context, raw string) (string, error) {
	keyFunc := func(token *jwt.Token) (any, error) {
		kid, _ := token.Header["kid"].(string)
		if kid == "" {
			return nil, fmt.Errorf("missing kid")
		}
		key := c.keyForKid(ctx, kid)
		if key == nil {
			return nil, fmt.Errorf("unknown kid")
		}
		return key, nil
	}

	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(raw, &claims, keyFunc,
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithAudience(c.Audience),
		jwt.WithIssuer(c.Issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return "", err
	}
	return claims.Subject, nil
}

// ProtectedResourceMetadata is the OAuth 2.0 protected-resource document.
type ProtectedResourceMetadata struct {
	Resource               string   `json:"resource"`
	AuthorizationServers   []string `json:"authorization_servers"`
	BearerMethodsSupported []string `json:"bearer_methods_supported"`
}

// MetadataHandler serves /.well-known/oauth-protected-resource.
func (c *Config) MetadataHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, ProtectedResourceMetadata{
			Resource:               c.Resource,
			AuthorizationServers:   []string{c.Issuer},
			BearerMethodsSupported: []string{"header"},
		})
	})
}

// RequireBearer wraps next and refuses a request that presents no valid bearer token.
func (c *Config) RequireBearer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, authErr := extractBearer(r)
		if authErr != "" {
			c.unauthorized(w, authErr)
			return
		}
		if _, err := c.verify(r.Context(), token); err != nil {
			c.unauthorized(w, "invalid_token")
			return
		}
		slog.Debug("mcp authenticated", "method", "jwt")
		next.ServeHTTP(w, r)
	})
}

func extractBearer(r *http.Request) (string, string) {
	header := r.Header.Get("Authorization")
	if header == "" {
		return "", "missing_token"
	}
	rest, ok := strings.CutPrefix(header, "Bearer ")
	if !ok {
		rest, ok = strings.CutPrefix(header, "bearer ")
	}
	if !ok || rest == "" {
		return "", "invalid_request"
	}
	return rest, ""
}

func (c *Config) unauthorized(w http.ResponseWriter, authErr string) {
	challenge := fmt.Sprintf(`Bearer realm=%q, error=%q"`, c.Resource, authErr)
	// resource_metadata 는 클라이언트가 어디서 토큰을 받아야 하는지 알 수 있는 길이다.
	// Resource 가 URL 이 아닐 때(기본값은 audience) 붙이면 깨진 링크가 된다.
	if strings.HasPrefix(c.Resource, "http://") || strings.HasPrefix(c.Resource, "https://") {
		challenge += fmt.Sprintf(`, resource_metadata=%q"`, c.Resource+"/.well-known/oauth-protected-resource")
	}
	w.Header().Set("WWW-Authenticate", challenge)
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(authErr))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
