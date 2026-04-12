package workflow

import "time"

type Type string

const (
	TypeCommission Type = "commission"
	TypeProvision  Type = "provision"
	TypeImage      Type = "image"
	TypePowerOn    Type = "power-on"
	TypePowerOff   Type = "power-off"
	TypePowerCycle Type = "power-cycle"
	TypeBootSource Type = "boot-source"
	TypeRelease    Type = "release"
	TypeDay2       Type = "day2"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
	StatusCancelled Status = "cancelled"
)

type Run struct {
	ID              string            `json:"id"`
	MachineID       string            `json:"machineId"`
	SiteID          string            `json:"siteId"`
	Type            Type              `json:"type"`
	Status          Status            `json:"status"`
	RequestedBy     string            `json:"requestedBy"`
	AssignedAgentID string            `json:"assignedAgentId,omitempty"`
	LeaseExpiresAt  *time.Time        `json:"leaseExpiresAt,omitempty"`
	StartedAt       *time.Time        `json:"startedAt,omitempty"`
	CompletedAt     *time.Time        `json:"completedAt,omitempty"`
	ResultSummary   string            `json:"resultSummary,omitempty"`
	Input           map[string]string `json:"input,omitempty"`
	CreatedAt       time.Time         `json:"createdAt"`
	UpdatedAt       time.Time         `json:"updatedAt"`
}

type Event struct {
	ID         string            `json:"id"`
	WorkflowID string            `json:"workflowId"`
	Status     Status            `json:"status"`
	Message    string            `json:"message,omitempty"`
	Details    map[string]string `json:"details,omitempty"`
	CreatedAt  time.Time         `json:"createdAt"`
}
