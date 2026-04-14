package allocation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	coreallocation "github.com/opencenter/openCenter-sprout/internal/core/allocation"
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

func (e *External) Allocate(ctx context.Context, req coreallocation.Request) ([]coreallocation.Match, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, e.baseURL+"/machine-allocations", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if e.token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+e.token)
	}
	resp, err := e.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("external allocation provider returned %s", resp.Status)
	}
	var payload struct {
		Items []coreallocation.Match `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	return payload.Items, nil
}
