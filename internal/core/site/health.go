package site

import "time"

type Health struct {
	SiteID             string    `json:"siteId"`
	Status             Status    `json:"status"`
	RegisteredAgents   int       `json:"registeredAgents"`
	ActiveAgents       int       `json:"activeAgents"`
	StaleAgents        int       `json:"staleAgents"`
	PendingDiscoveries int       `json:"pendingDiscoveries"`
	LastHeartbeatAt    time.Time `json:"lastHeartbeatAt,omitempty"`
}
