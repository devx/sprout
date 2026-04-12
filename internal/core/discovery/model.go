package discovery

import (
	"time"

	"github.com/opencenter/openCenter-sprout/internal/core/machine"
)

type Status string

const (
	StatusPending  Status = "pending"
	StatusAccepted Status = "accepted"
	StatusRejected Status = "rejected"
)

type Record struct {
	ID                string              `json:"id"`
	SiteID            string              `json:"siteId"`
	AgentID           string              `json:"agentId"`
	Source            string              `json:"source"`
	Hostname          string              `json:"hostname,omitempty"`
	SerialNumber      string              `json:"serialNumber,omitempty"`
	Architecture      string              `json:"architecture"`
	Interfaces        []machine.Interface `json:"interfaces,omitempty"`
	Disks             []machine.Disk      `json:"disks,omitempty"`
	Status            Status              `json:"status"`
	AcceptedMachineID string              `json:"acceptedMachineId,omitempty"`
	CreatedAt         time.Time           `json:"createdAt"`
	UpdatedAt         time.Time           `json:"updatedAt"`
}
