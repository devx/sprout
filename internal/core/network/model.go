package network

import "time"

const PurposeProvisioning = "provisioning"

type Network struct {
	ID         string    `json:"id"`
	SiteID     string    `json:"siteId"`
	Name       string    `json:"name"`
	CIDR       string    `json:"cidr"`
	Gateway    string    `json:"gateway"`
	DNS        []string  `json:"dns"`
	RangeStart string    `json:"rangeStart"`
	RangeEnd   string    `json:"rangeEnd"`
	VLANID     *int      `json:"vlanId,omitempty"`
	Purpose    string    `json:"purpose"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type IPAllocation struct {
	ID          string     `json:"id"`
	NetworkID   string     `json:"networkId"`
	MachineID   string     `json:"machineId"`
	IPAddress   string     `json:"ipAddress"`
	MACAddress  string     `json:"macAddress"`
	Hostname    string     `json:"hostname"`
	AllocatedAt time.Time  `json:"allocatedAt"`
	ReleasedAt  *time.Time `json:"releasedAt,omitempty"`
}
