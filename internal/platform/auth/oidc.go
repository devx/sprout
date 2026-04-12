package auth

import (
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
)

type OIDCVerifier struct {
	verifier *oidc.IDTokenVerifier
}

func NewOIDCVerifier(ctx context.Context, issuerURL, audience string) (*OIDCVerifier, error) {
	provider, err := oidc.NewProvider(ctx, issuerURL)
	if err != nil {
		return nil, fmt.Errorf("discover oidc provider: %w", err)
	}
	return &OIDCVerifier{
		verifier: provider.Verifier(&oidc.Config{ClientID: audience}),
	}, nil
}

func (v *OIDCVerifier) Verify(ctx context.Context, rawToken string) (Claims, error) {
	token, err := v.verifier.Verify(ctx, rawToken)
	if err != nil {
		return Claims{}, fmt.Errorf("verify oidc token: %w", err)
	}

	var claims struct {
		Subject string   `json:"sub"`
		Groups  []string `json:"groups"`
	}
	if err := token.Claims(&claims); err != nil {
		return Claims{}, fmt.Errorf("decode oidc claims: %w", err)
	}
	return Claims{
		Subject: claims.Subject,
		Groups:  claims.Groups,
	}, nil
}
