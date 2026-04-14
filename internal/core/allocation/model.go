package allocation

type Request struct {
	SiteID       string            `json:"siteId"`
	Count        int               `json:"count"`
	Labels       map[string]string `json:"labels,omitempty"`
	Architecture string            `json:"architecture,omitempty"`
	MinMemoryMiB int               `json:"minMemoryMiB,omitempty"`
	MinDiskBytes int64             `json:"minDiskBytes,omitempty"`
	NetworkID    string            `json:"networkId,omitempty"`
}

type Match struct {
	MachineID string            `json:"machineId"`
	Hostname  string            `json:"hostname,omitempty"`
	SiteID    string            `json:"siteId"`
	Labels    map[string]string `json:"labels,omitempty"`
}
