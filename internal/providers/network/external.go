package network

import (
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

func (e *External) CreateNetwork(context.Context, corenetwork.Network) error {
	return fmt.Errorf("external network provider is read-only")
}

func (e *External) GetNetwork(ctx context.Context, id string) (corenetwork.Network, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.baseURL+"/networks/"+id, nil)
	if err != nil {
		return corenetwork.Network{}, err
	}
	var item corenetwork.Network
	if err := e.do(req, &item); err != nil {
		return corenetwork.Network{}, err
	}
	return item, nil
}

func (e *External) ListNetworks(ctx context.Context, siteID string) ([]corenetwork.Network, error) {
	path := e.baseURL + "/networks"
	if siteID != "" {
		path += "?siteId=" + siteID
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Items []corenetwork.Network `json:"items"`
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
		return fmt.Errorf("external network provider returned %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(target)
}
