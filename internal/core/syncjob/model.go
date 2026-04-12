package syncjob

import "time"

type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
)

type Mode string

const (
	ModePreseed Mode = "preseed"
	ModeRefresh Mode = "refresh"
)

type Job struct {
	ID              string     `json:"id"`
	SiteID          string     `json:"siteId"`
	ArtifactRef     string     `json:"artifactRef"`
	Mode            Mode       `json:"mode"`
	Status          Status     `json:"status"`
	AssignedAgentID string     `json:"assignedAgentId,omitempty"`
	LeaseExpiresAt  *time.Time `json:"leaseExpiresAt,omitempty"`
	ResultSummary   string     `json:"resultSummary,omitempty"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}
