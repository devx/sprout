package secrets

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestDevResolverReadsEnvironmentSecret(t *testing.T) {
	t.Setenv("SPROUT_SECRET_DEV_LAB_BMC", "admin:secret")

	secret, err := DevResolver{EnvPrefix: "SPROUT_SECRET_DEV_"}.Resolve(context.Background(), "dev://lab-bmc")
	if err != nil {
		t.Fatalf("resolve dev secret: %v", err)
	}
	if secret["username"] != "admin" || secret["password"] != "secret" {
		t.Fatalf("unexpected secret payload %#v", secret)
	}
}

func TestVaultResolverReadsKVv2Secret(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Vault-Token") != "vault-token" {
			t.Fatalf("expected vault token header")
		}
		_, _ = w.Write([]byte(`{"data":{"data":{"username":"admin","password":"secret"}}}`))
	}))
	defer server.Close()

	secret, err := VaultResolver{
		Address: server.URL,
		Token:   "vault-token",
		Client:  server.Client(),
	}.Resolve(context.Background(), "vault://kv/data/lab-bmc")
	if err != nil {
		t.Fatalf("resolve vault secret: %v", err)
	}
	if secret["username"] != "admin" || secret["password"] != "secret" {
		t.Fatalf("unexpected secret payload %#v", secret)
	}
}

func TestCompositeResolverFallsBackToDevScheme(t *testing.T) {
	t.Setenv("SPROUT_SECRET_DEV_NODE", "admin:secret")

	secret, err := NewCompositeResolver("SPROUT_SECRET_DEV_", "", "", http.DefaultClient).Resolve(context.Background(), "node")
	if err != nil {
		t.Fatalf("resolve implicit dev secret: %v", err)
	}
	if secret["username"] != "admin" {
		t.Fatalf("expected implicit dev username, got %#v", secret)
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
