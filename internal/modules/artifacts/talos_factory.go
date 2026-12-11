package artifacts

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// TalosExtension describes an official system extension published by Talos Image Factory.
type TalosExtension struct {
	Name        string `json:"name"`
	Ref         string `json:"ref"`
	Digest      string `json:"digest,omitempty"`
	Author      string `json:"author,omitempty"`
	Description string `json:"description,omitempty"`
}

// TalosFactoryClient queries Talos Image Factory catalog endpoints (versions and official extensions).
type TalosFactoryClient struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewTalosFactoryClient(baseURL string, client *http.Client) *TalosFactoryClient {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = DefaultTalosFactoryBaseURL
	}
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	return &TalosFactoryClient{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		HTTPClient: client,
	}
}

func (c *TalosFactoryClient) Versions(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/versions", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch talos versions: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("talos factory versions returned %s", resp.Status)
	}
	var versions []string
	if err := json.NewDecoder(resp.Body).Decode(&versions); err != nil {
		return nil, fmt.Errorf("decode talos versions: %w", err)
	}
	return versions, nil
}

func (c *TalosFactoryClient) OfficialExtensions(ctx context.Context, version string) ([]TalosExtension, error) {
	ver := strings.TrimSpace(version)
	if ver == "" {
		ver = "v1.14.8"
	}
	endpoint := fmt.Sprintf("%s/version/%s/extensions/official", c.BaseURL, url.PathEscape(ver))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch talos official extensions: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("talos factory extensions returned %s", resp.Status)
	}
	var items []TalosExtension
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, fmt.Errorf("decode talos extensions: %w", err)
	}
	return items, nil
}
