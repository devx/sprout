package dhcp

import "context"

type Lease struct {
	SiteID     string `json:"siteId"`
	MachineID  string `json:"machineId"`
	NetworkID  string `json:"networkId"`
	Hostname   string `json:"hostname"`
	IPAddress  string `json:"ipAddress"`
	MACAddress string `json:"macAddress"`
}

type Provider interface {
	EnsureLease(ctx context.Context, lease Lease) error
	ReleaseLease(ctx context.Context, siteID, machineID string) error
}
