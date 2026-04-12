package bmc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/opencenter/openCenter-sprout/internal/core/machine"
)

type Endpoint struct {
	Address        string
	SystemID       string
	ManagerID      string
	VirtualMediaID string
	CredentialRef  string
}

type Credentials struct {
	Username string
	Password string
}

type CredentialResolver interface {
	Resolve(ctx context.Context, ref string) (Credentials, error)
}

type Executor interface {
	PowerOn(ctx context.Context, endpoint Endpoint) error
	PowerOff(ctx context.Context, endpoint Endpoint) error
	PowerCycle(ctx context.Context, endpoint Endpoint) error
	SetBootSource(ctx context.Context, endpoint Endpoint, source machine.BootSource) error
	AttachVirtualMedia(ctx context.Context, endpoint Endpoint, mediaURL string) error
	DetachVirtualMedia(ctx context.Context, endpoint Endpoint) error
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

func (c *RedfishClient) PowerOn(ctx context.Context, endpoint Endpoint) error {
	return c.reset(ctx, endpoint, "On")
}

func (c *RedfishClient) PowerOff(ctx context.Context, endpoint Endpoint) error {
	return c.reset(ctx, endpoint, "ForceOff")
}

func (c *RedfishClient) PowerCycle(ctx context.Context, endpoint Endpoint) error {
	return c.reset(ctx, endpoint, "ForceRestart")
}

func (c *RedfishClient) SetBootSource(ctx context.Context, endpoint Endpoint, source machine.BootSource) error {
	target, err := redfishBootTarget(source)
	if err != nil {
		return err
	}
	return c.request(ctx, endpoint, http.MethodPatch, systemURL(endpoint), map[string]any{
		"Boot": map[string]string{
			"BootSourceOverrideEnabled": "Once",
			"BootSourceOverrideTarget":  target,
		},
	})
}

func (c *RedfishClient) AttachVirtualMedia(ctx context.Context, endpoint Endpoint, mediaURL string) error {
	if strings.TrimSpace(mediaURL) == "" {
		return fmt.Errorf("virtual media URL is required")
	}
	return c.request(ctx, endpoint, http.MethodPost, virtualMediaURL(endpoint)+"/Actions/VirtualMedia.InsertMedia", map[string]any{
		"Image":          mediaURL,
		"Inserted":       true,
		"WriteProtected": true,
	})
}

func (c *RedfishClient) DetachVirtualMedia(ctx context.Context, endpoint Endpoint) error {
	return c.request(ctx, endpoint, http.MethodPost, virtualMediaURL(endpoint)+"/Actions/VirtualMedia.EjectMedia", map[string]any{})
}

func (c *RedfishClient) reset(ctx context.Context, endpoint Endpoint, resetType string) error {
	return c.request(ctx, endpoint, http.MethodPost, systemURL(endpoint)+"/Actions/ComputerSystem.Reset", map[string]string{
		"ResetType": resetType,
	})
}

func (c *RedfishClient) request(ctx context.Context, endpoint Endpoint, method, url string, payload any) error {
	creds, err := c.resolver.Resolve(ctx, endpoint.CredentialRef)
	if err != nil {
		return fmt.Errorf("resolve credentials: %w", err)
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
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

func systemURL(endpoint Endpoint) string {
	return strings.TrimRight(endpoint.Address, "/") + "/redfish/v1/Systems/" + endpoint.systemID()
}

func virtualMediaURL(endpoint Endpoint) string {
	return strings.TrimRight(endpoint.Address, "/") + "/redfish/v1/Managers/" + endpoint.managerID() + "/VirtualMedia/" + endpoint.virtualMediaID()
}

func redfishBootTarget(source machine.BootSource) (string, error) {
	switch source {
	case machine.BootSourceDisk:
		return "Hdd", nil
	case machine.BootSourcePXE:
		return "Pxe", nil
	case machine.BootSourceVirtualMedia:
		return "Cd", nil
	default:
		return "", fmt.Errorf("unsupported boot source %q", source)
	}
}

func (e Endpoint) systemID() string {
	if e.SystemID == "" {
		return "System.Embedded.1"
	}
	return e.SystemID
}

func (e Endpoint) managerID() string {
	if e.ManagerID == "" {
		return "BMC"
	}
	return e.ManagerID
}

func (e Endpoint) virtualMediaID() string {
	if e.VirtualMediaID == "" {
		return "CD1"
	}
	return e.VirtualMediaID
}
