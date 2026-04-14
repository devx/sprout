package dns

import "context"

type Record struct {
	SiteID    string `json:"siteId"`
	MachineID string `json:"machineId"`
	Zone      string `json:"zone"`
	Hostname  string `json:"hostname"`
	Address   string `json:"address"`
}

type Provider interface {
	EnsureRecord(ctx context.Context, record Record) error
	DeleteRecord(ctx context.Context, zone, hostname string) error
}
