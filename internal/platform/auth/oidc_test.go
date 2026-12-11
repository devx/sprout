package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestOIDCVerifierFallsBackToUserInfoForOpaqueTokens(t *testing.T) {
	var userInfoCalls atomic.Int32
	var serverURL string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issuer":            serverURL,
				"jwks_uri":          serverURL + "/jwks",
				"userinfo_endpoint": serverURL + "/userinfo",
			})
		case "/jwks":
			_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{}})
		case "/userinfo":
			userInfoCalls.Add(1)
			if r.Header.Get("Authorization") != "Bearer opaque-kanidm-token" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sub":    "user-uuid-123",
				"groups": []string{"idm_admins@palmahq.com", "idm_all_persons@palmahq.com"},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	serverURL = srv.URL

	verifier, err := NewOIDCVerifier(context.Background(), srv.URL, "sprout")
	if err != nil {
		t.Fatalf("NewOIDCVerifier failed: %v", err)
	}

	claims, err := verifier.Verify(context.Background(), "opaque-kanidm-token")
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if claims.Subject != "user-uuid-123" {
		t.Fatalf("unexpected subject %q", claims.Subject)
	}
	if len(claims.Groups) != 2 {
		t.Fatalf("unexpected groups %v", claims.Groups)
	}

	// Second call should hit the in-memory cache.
	if _, err := verifier.Verify(context.Background(), "opaque-kanidm-token"); err != nil {
		t.Fatalf("cached Verify failed: %v", err)
	}
	if got := userInfoCalls.Load(); got != 1 {
		t.Fatalf("expected 1 userinfo request, got %d", got)
	}
}
