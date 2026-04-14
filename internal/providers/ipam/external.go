package ipam

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	corenetwork "github.com/opencenter/openCenter-sprout/internal/core/network"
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

func (e *External) Allocate(ctx context.Context, req AllocationRequest) (corenetwork.IPAllocation, error) {
	body, err := json.Marshal(map[string]string{
		"networkId":  req.NetworkID,
		"machineId":  req.MachineID,
		"macAddress": req.MACAddress,
		"hostname":   req.Hostname,
	})
	if err != nil {
		return corenetwork.IPAllocation{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, e.baseURL+"/allocations", bytes.NewReader(body))
	if err != nil {
		return corenetwork.IPAllocation{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	var item corenetwork.IPAllocation
	if err := e.do(httpReq, &item); err != nil {
		return corenetwork.IPAllocation{}, err
	}
	return item, nil
}

func (e *External) Release(ctx context.Context, networkID, machineID string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, e.baseURL+"/allocations/"+networkID+"/"+machineID, nil)
	if err != nil {
		return err
	}
	return e.do(req, nil)
}

func (e *External) Get(ctx context.Context, machineID, networkID string) (corenetwork.IPAllocation, error) {
	items, err := e.List(ctx, networkID, machineID)
	if err != nil {
		return corenetwork.IPAllocation{}, err
	}
	if len(items) == 0 {
		return corenetwork.IPAllocation{}, fmt.Errorf("allocation not found")
	}
	return items[0], nil
}

func (e *External) List(ctx context.Context, networkID, machineID string) ([]corenetwork.IPAllocation, error) {
	query := []string{}
	if networkID != "" {
		query = append(query, "networkId="+networkID)
	}
	if machineID != "" {
		query = append(query, "machineId="+machineID)
	}
	path := e.baseURL + "/allocations"
	if len(query) > 0 {
		path += "?" + strings.Join(query, "&")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Items []corenetwork.IPAllocation `json:"items"`
	}
	if err := e.do(req, &payload); err != nil {
		return nil, err
	}
	return payload.Items, nil
}

func (e *External) do(req *http.Request, target any) error {
	if e.token != "" {
		req.Header.Set("Authorization", "Bearer "+e.token)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("external ipam provider returned %s", resp.Status)
	}
	if target == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(target)
}
