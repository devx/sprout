package site

import "time"

type Status string

const (
	StatusPending  Status = "pending"
	StatusActive   Status = "active"
	StatusDegraded Status = "degraded"
	StatusDisabled Status = "disabled"
)

type Site struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Slug       string            `json:"slug"`
	Status     Status            `json:"status"`
	Labels     map[string]string `json:"labels"`
	AgentCount int               `json:"agentCount"`
	CreatedAt  time.Time         `json:"createdAt"`
	UpdatedAt  time.Time         `json:"updatedAt"`
}

type AgentStatus string

const (
	AgentStatusRegistered AgentStatus = "registered"
	AgentStatusActive     AgentStatus = "active"
)

type Agent struct {
	ID              string      `json:"id"`
	SiteID          string      `json:"siteId"`
	SiteSlug        string      `json:"siteSlug"`
	AgentName       string      `json:"agentName"`
	Version         string      `json:"version"`
	Subject         string      `json:"subject"`
	Status          AgentStatus `json:"status"`
	Capabilities    []string    `json:"capabilities"`
	LastHeartbeatAt time.Time   `json:"lastHeartbeatAt,omitempty"`
	CreatedAt       time.Time   `json:"createdAt"`
	UpdatedAt       time.Time   `json:"updatedAt"`
}
