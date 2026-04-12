package secrets

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type Secret map[string]string

type Resolver interface {
	Resolve(ctx context.Context, ref string) (Secret, error)
}

type DevResolver struct {
	EnvPrefix string
}

type VaultResolver struct {
	Address string
	Token   string
	Client  *http.Client
}

type CompositeResolver struct {
	Dev   DevResolver
	Vault VaultResolver
}

func NewCompositeResolver(devPrefix, vaultAddress, vaultToken string, client *http.Client) CompositeResolver {
	if client == nil {
		client = http.DefaultClient
	}
	return CompositeResolver{
		Dev: DevResolver{EnvPrefix: devPrefix},
		Vault: VaultResolver{
			Address: vaultAddress,
			Token:   vaultToken,
			Client:  client,
		},
	}
}

func (r CompositeResolver) Resolve(ctx context.Context, ref string) (Secret, error) {
	switch scheme, target, _, ok := splitRef(ref); {
	case !ok || scheme == "", scheme == "dev":
		if !ok {
			target = ref
		}
		return r.Dev.Resolve(ctx, "dev://"+target)
	case scheme == "vault":
		return r.Vault.Resolve(ctx, ref)
	default:
		return nil, fmt.Errorf("unsupported secret scheme %q", scheme)
	}
}

func (r DevResolver) Resolve(_ context.Context, ref string) (Secret, error) {
	_, target, _, ok := splitRef(ref)
	if !ok {
		return nil, fmt.Errorf("invalid dev secret ref %q", ref)
	}
	key := r.EnvPrefix + normalizeEnvKey(target)
	raw := os.Getenv(key)
	if raw == "" {
		return nil, fmt.Errorf("missing dev secret env %s", key)
	}
	if strings.HasPrefix(strings.TrimSpace(raw), "{") {
		var secret Secret
		if err := json.Unmarshal([]byte(raw), &secret); err != nil {
			return nil, fmt.Errorf("decode dev secret JSON: %w", err)
		}
		return secret, nil
	}
	parts := strings.SplitN(raw, ":", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("expected username:password or JSON in %s", key)
	}
	return Secret{
		"username": parts[0],
		"password": parts[1],
	}, nil
}

func (r VaultResolver) Resolve(ctx context.Context, ref string) (Secret, error) {
	_, target, _, ok := splitRef(ref)
	if !ok {
		return nil, fmt.Errorf("invalid vault secret ref %q", ref)
	}
	if r.Address == "" || r.Token == "" {
		return nil, fmt.Errorf("vault resolver requires address and token")
	}
	client := r.Client
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(r.Address, "/")+"/v1/"+target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Vault-Token", r.Token)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("vault returned %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	var payload struct {
		Data struct {
			Data map[string]string `json:"data"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode vault secret: %w", err)
	}
	return Secret(payload.Data.Data), nil
}

func splitRef(ref string) (scheme, target, fragment string, ok bool) {
	if ref == "" {
		return "", "", "", false
	}
	parts := strings.SplitN(ref, "://", 2)
	if len(parts) != 2 {
		return "", ref, "", false
	}
	scheme = parts[0]
	target = parts[1]
	if before, after, found := strings.Cut(target, "#"); found {
		target = before
		fragment = after
	}
	return scheme, target, fragment, true
}

func normalizeEnvKey(value string) string {
	replacer := strings.NewReplacer("-", "_", ".", "_", "/", "_", ":", "_")
	return strings.ToUpper(replacer.Replace(value))
}
