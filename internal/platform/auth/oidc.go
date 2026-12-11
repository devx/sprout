package auth

import (
	"context"
	"crypto/sha256"
	"fmt"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const userInfoCacheTTL = 30 * time.Second

type cachedClaims struct {
	claims    Claims
	expiresAt time.Time
}

type OIDCVerifier struct {
	provider *oidc.Provider
	verifier *oidc.IDTokenVerifier

	mu    sync.RWMutex
	cache map[[32]byte]cachedClaims
}

func NewOIDCVerifier(ctx context.Context, issuerURL, audience string) (*OIDCVerifier, error) {
	provider, err := oidc.NewProvider(ctx, issuerURL)
	if err != nil {
		return nil, fmt.Errorf("discover oidc provider: %w", err)
	}
	return &OIDCVerifier{
		provider: provider,
		verifier: provider.Verifier(&oidc.Config{ClientID: audience}),
		cache:    make(map[[32]byte]cachedClaims),
	}, nil
}

func (v *OIDCVerifier) Verify(ctx context.Context, rawToken string) (Claims, error) {
	token, jwtErr := v.verifier.Verify(ctx, rawToken)
	if jwtErr == nil {
		var claims struct {
			Subject string   `json:"sub"`
			Groups  []string `json:"groups"`
		}
		if err := token.Claims(&claims); err != nil {
			return Claims{}, fmt.Errorf("decode oidc claims: %w", err)
		}
		resolved := Claims{
			Subject: claims.Subject,
			Groups:  claims.Groups,
		}
		// Providers like Kanidm issue JWT access tokens without the groups claim,
		// exposing group memberships via the OIDC UserInfo endpoint instead.
		if len(resolved.Groups) == 0 {
			if uiClaims, err := v.fetchUserInfoClaims(ctx, rawToken); err == nil && len(uiClaims.Groups) > 0 {
				resolved.Groups = uiClaims.Groups
			}
		}
		return resolved, nil
	}

	// Fallback to OIDC UserInfo for providers that issue encrypted or opaque
	// access tokens instead of client-verifiable JWTs.
	resolved, uiErr := v.fetchUserInfoClaims(ctx, rawToken)
	if uiErr != nil {
		return Claims{}, fmt.Errorf("verify oidc token: %w (userinfo fallback: %v)", jwtErr, uiErr)
	}
	return resolved, nil
}

func (v *OIDCVerifier) fetchUserInfoClaims(ctx context.Context, rawToken string) (Claims, error) {
	cacheKey := sha256.Sum256([]byte(rawToken))
	now := time.Now()
	v.mu.RLock()
	if entry, ok := v.cache[cacheKey]; ok && now.Before(entry.expiresAt) {
		v.mu.RUnlock()
		return entry.claims, nil
	}
	v.mu.RUnlock()

	userInfo, err := v.provider.UserInfo(ctx, oauth2.StaticTokenSource(&oauth2.Token{
		AccessToken: rawToken,
	}))
	if err != nil {
		return Claims{}, err
	}

	var claims struct {
		Subject string   `json:"sub"`
		Groups  []string `json:"groups"`
	}
	if err := userInfo.Claims(&claims); err != nil {
		return Claims{}, fmt.Errorf("decode userinfo claims: %w", err)
	}
	if claims.Subject == "" {
		claims.Subject = userInfo.Subject
	}
	resolved := Claims{
		Subject: claims.Subject,
		Groups:  claims.Groups,
	}

	v.mu.Lock()
	v.cache[cacheKey] = cachedClaims{
		claims:    resolved,
		expiresAt: now.Add(userInfoCacheTTL),
	}
	v.mu.Unlock()

	return resolved, nil
}
