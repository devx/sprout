package machine

import "time"

type State string

const (
	StateDiscovered    State = "discovered"
	StateEnlisted      State = "enlisted"
	StateCommissioning State = "commissioning"
	StateReady         State = "ready"
	StateProvisioning  State = "provisioning"
	StateProvisioned   State = "provisioned"
	StateMaintenance   State = "maintenance"
	StateReleasing     State = "releasing"
	StateFailed        State = "failed"
	StateRetired       State = "retired"
)

type PowerState string

const (
	PowerStateUnknown PowerState = "unknown"
	PowerStateOn      PowerState = "on"
	PowerStateOff     PowerState = "off"
	PowerStateCycling PowerState = "cycling"
)

type BootSource string

const (
	BootSourceDisk         BootSource = "disk"
	BootSourcePXE          BootSource = "pxe"
	BootSourceVirtualMedia BootSource = "virtual-media"
)

type Interface struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	MACAddress  string `json:"macAddress"`
	IPAddress   string `json:"ipAddress,omitempty"`
	PXEEnabled  bool   `json:"pxeEnabled"`
	NetworkName string `json:"networkName,omitempty"`
}

type Disk struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	SizeBytes     int64  `json:"sizeBytes"`
	Model         string `json:"model,omitempty"`
	SerialNumber  string `json:"serialNumber,omitempty"`
	BootCandidate bool   `json:"bootCandidate"`
}

type BMC struct {
	Address        string   `json:"address"`
	Protocol       string   `json:"protocol"`
	CredentialRef  string   `json:"credentialRef"`
	SystemID       string   `json:"systemId,omitempty"`
	ManagerID      string   `json:"managerId,omitempty"`
	VirtualMediaID string   `json:"virtualMediaId,omitempty"`
	Capabilities   []string `json:"capabilities,omitempty"`
}

type Machine struct {
	ID             string            `json:"id"`
	SiteID         string            `json:"siteId"`
	Hostname       string            `json:"hostname,omitempty"`
	SerialNumber   string            `json:"serialNumber,omitempty"`
	AssetTag       string            `json:"assetTag,omitempty"`
	Architecture   string            `json:"architecture"`
	LifecycleState State             `json:"lifecycleState"`
	PowerState     PowerState        `json:"powerState"`
	Labels         map[string]string `json:"labels"`
	Interfaces     []Interface       `json:"interfaces,omitempty"`
	Disks          []Disk            `json:"disks,omitempty"`
	BMC            *BMC              `json:"bmc,omitempty"`
	CreatedAt      time.Time         `json:"createdAt"`
	UpdatedAt      time.Time         `json:"updatedAt"`
}
