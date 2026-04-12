package integrationjob

import "time"

type Kind string

const (
	KindMetadataExport  Kind = "metadata-export"
	KindInventoryImport Kind = "inventory-import"
)

type Provider string

const (
	ProviderWebhook      Provider = "webhook"
	ProviderOpenMetadata Provider = "openmetadata"
	ProviderHTTP         Provider = "http"
)

type Status string

const (
	StatusReady     Status = "ready"
	StatusRunning   Status = "running"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
)

type Job struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	SiteID        string     `json:"siteId"`
	MachineID     string     `json:"machineId,omitempty"`
	Kind          Kind       `json:"kind"`
	Provider      Provider   `json:"provider"`
	Endpoint      string     `json:"endpoint"`
	Status        Status     `json:"status"`
	LastRunAt     *time.Time `json:"lastRunAt,omitempty"`
	ResultSummary string     `json:"resultSummary,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}
