package messaging

import (
	"time"

	"github.com/opencenter/openCenter-sprout/internal/core/discovery"
	corehwtest "github.com/opencenter/openCenter-sprout/internal/core/hwtest"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/core/provisioning"
	"github.com/opencenter/openCenter-sprout/internal/core/syncjob"
	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
)

type Assignment struct {
	WorkflowID   string                 `json:"workflowId"`
	MachineID    string                 `json:"machineId"`
	SiteID       string                 `json:"siteId"`
	Type         workflow.Type          `json:"type"`
	RequestedBy  string                 `json:"requestedBy"`
	Machine      machine.Machine        `json:"machine"`
	Input        map[string]string      `json:"input"`
	Image        *provisioning.Image    `json:"image,omitempty"`
	Profile      *provisioning.Profile  `json:"profile,omitempty"`
	Artifact     *provisioning.Artifact `json:"artifact,omitempty"`
	Provisioning *ProvisioningContext   `json:"provisioning,omitempty"`
}

type ProvisioningContext struct {
	NetworkID          string   `json:"networkId"`
	CIDR               string   `json:"cidr"`
	Gateway            string   `json:"gateway"`
	DNS                []string `json:"dns"`
	IPAddress          string   `json:"ipAddress"`
	MACAddress         string   `json:"macAddress"`
	ProvisioningDomain string   `json:"provisioningDomain,omitempty"`
}

type Heartbeat struct {
	AgentID   string    `json:"agentId"`
	SiteID    string    `json:"siteId"`
	SiteSlug  string    `json:"siteSlug"`
	AgentName string    `json:"agentName"`
	Timestamp time.Time `json:"timestamp"`
}

type WorkflowStatus struct {
	WorkflowID     string              `json:"workflowId"`
	MachineID      string              `json:"machineId"`
	SiteID         string              `json:"siteId"`
	AgentID        string              `json:"agentId"`
	Type           workflow.Type       `json:"type"`
	Status         workflow.Status     `json:"status"`
	ResultSummary  string              `json:"resultSummary,omitempty"`
	LifecycleState machine.State       `json:"lifecycleState,omitempty"`
	PowerState     machine.PowerState  `json:"powerState,omitempty"`
	Interfaces     []machine.Interface `json:"interfaces,omitempty"`
	Disks          []machine.Disk      `json:"disks,omitempty"`
	HardwareTests  *corehwtest.Result  `json:"hardwareTests,omitempty"`
	EvidenceRefs   []string            `json:"evidenceRefs,omitempty"`
	Error          string              `json:"error,omitempty"`
}

type DiscoveryReport struct {
	SiteID       string              `json:"siteId"`
	AgentID      string              `json:"agentId"`
	Source       string              `json:"source"`
	Hostname     string              `json:"hostname,omitempty"`
	SerialNumber string              `json:"serialNumber,omitempty"`
	Architecture string              `json:"architecture"`
	Interfaces   []machine.Interface `json:"interfaces,omitempty"`
	Disks        []machine.Disk      `json:"disks,omitempty"`
	Status       discovery.Status    `json:"status,omitempty"`
}

type ArtifactSyncRequest struct {
	JobID       string                 `json:"jobId"`
	SiteID      string                 `json:"siteId"`
	AgentID     string                 `json:"agentId"`
	ArtifactRef string                 `json:"artifactRef"`
	Mode        syncjob.Mode           `json:"mode"`
	Artifact    *provisioning.Artifact `json:"artifact,omitempty"`
}

type ArtifactSyncStatus struct {
	JobID         string         `json:"jobId"`
	SiteID        string         `json:"siteId"`
	AgentID       string         `json:"agentId"`
	Status        syncjob.Status `json:"status"`
	ResultSummary string         `json:"resultSummary,omitempty"`
}
