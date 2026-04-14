package integrations

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/core/site"
)

type InventoryRecord struct {
	Hostname     string              `json:"hostname"`
	SerialNumber string              `json:"serialNumber"`
	Architecture string              `json:"architecture"`
	AssetTag     string              `json:"assetTag,omitempty"`
	Labels       map[string]string   `json:"labels,omitempty"`
	Interfaces   []machine.Interface `json:"interfaces,omitempty"`
}

type MetadataEnvelope struct {
	JobID      string            `json:"jobId"`
	Kind       string            `json:"kind"`
	Provider   string            `json:"provider"`
	ExportedAt time.Time         `json:"exportedAt"`
	Site       site.Site         `json:"site"`
	Machines   []machine.Machine `json:"machines"`
}

type OpenMetadataEnvelope struct {
	Service map[string]any   `json:"service"`
	Hosts   []map[string]any `json:"hosts"`
}

func ExportWebhook(ctx context.Context, client *http.Client, endpoint string, payload MetadataEnvelope) error {
	return postJSON(ctx, client, endpoint, payload)
}

func ExportOpenMetadata(ctx context.Context, client *http.Client, endpoint string, siteRecord site.Site, machines []machine.Machine) error {
	hosts := make([]map[string]any, 0, len(machines))
	for _, item := range machines {
		hosts = append(hosts, map[string]any{
			"id":             item.ID,
			"hostname":       item.Hostname,
			"serialNumber":   item.SerialNumber,
			"architecture":   item.Architecture,
			"lifecycleState": item.LifecycleState,
			"powerState":     item.PowerState,
			"assetTag":       item.AssetTag,
		})
	}
	payload := OpenMetadataEnvelope{
		Service: map[string]any{
			"id":          siteRecord.ID,
			"name":        siteRecord.Slug,
			"displayName": siteRecord.Name,
			"type":        "BareMetalSite",
		},
		Hosts: hosts,
	}
	return postJSON(ctx, client, endpoint, payload)
}

func ImportInventoryHTTP(ctx context.Context, client *http.Client, endpoint string) ([]InventoryRecord, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("inventory import failed with %s: %s", resp.Status, string(body))
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var items []InventoryRecord
	if err := json.Unmarshal(body, &items); err == nil {
		return items, nil
	}
	var wrapped struct {
		Items []InventoryRecord `json:"items"`
	}
	if err := json.Unmarshal(body, &wrapped); err != nil {
		return nil, err
	}
	return wrapped.Items, nil
}

func postJSON(ctx context.Context, client *http.Client, endpoint string, payload any) error {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(encoded))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("integration request failed with %s: %s", resp.Status, string(body))
	}
	return nil
}
