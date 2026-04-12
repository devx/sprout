package bmc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type Endpoint struct {
	Address       string
	SystemID      string
	CredentialRef string
}

type Credentials struct {
	Username string
	Password string
}

type CredentialResolver interface {
	Resolve(ctx context.Context, ref string) (Credentials, error)
}

type RedfishClient struct {
	resolver   CredentialResolver
	httpClient *http.Client
}

func NewRedfishClient(resolver CredentialResolver, httpClient *http.Client) *RedfishClient {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &RedfishClient{resolver: resolver, httpClient: httpClient}
}

func (c *RedfishClient) PowerCycle(ctx context.Context, endpoint Endpoint) error {
	creds, err := c.resolver.Resolve(ctx, endpoint.CredentialRef)
	if err != nil {
		return fmt.Errorf("resolve credentials: %w", err)
	}

	payload, err := json.Marshal(map[string]string{"ResetType": "ForceRestart"})
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	url := strings.TrimRight(endpoint.Address, "/") + "/redfish/v1/Systems/" + endpoint.SystemID + "/Actions/ComputerSystem.Reset"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.SetBasicAuth(creds.Username, creds.Password)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("perform request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected redfish status %d", resp.StatusCode)
	}
	return nil
}
