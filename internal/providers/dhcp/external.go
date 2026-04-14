package dhcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/opencenter/openCenter-sprout/internal/providers/health"
)

type External struct {
	baseURL string
	token   string
	client  *http.Client
}

func NewExternal(baseURL, token string, client *http.Client) *External {
	if client == nil {
		client = http.DefaultClient
	}
	return &External{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		client:  client,
	}
}

func (e *External) EnsureLease(ctx context.Context, lease Lease) error {
	body, err := json.Marshal(lease)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, e.baseURL+"/leases/"+lease.SiteID+"/"+lease.MachineID, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	return e.do(req)
}

func (e *External) ReleaseLease(ctx context.Context, siteID, machineID string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, e.baseURL+"/leases/"+siteID+"/"+machineID, nil)
	if err != nil {
		return err
	}
	return e.do(req)
}

func (e *External) do(req *http.Request) error {
	if e.token != "" {
		req.Header.Set("Authorization", "Bearer "+e.token)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest && resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("external dhcp provider returned %s", resp.Status)
	}
	return nil
}

func (e *External) Health() health.Report {
	report := health.Report{Name: "dhcp", Mode: "external", Status: health.StatusHealthy}
	if e.baseURL == "" {
		report.Status = health.StatusUnhealthy
		report.Message = "SPROUT_DHCP_EXTERNAL_URL is not set"
	}
	return report
}
