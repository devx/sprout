package audit

import "time"

type Event struct {
	ID           string            `json:"id"`
	ActorType    string            `json:"actorType"`
	ActorID      string            `json:"actorId"`
	ResourceType string            `json:"resourceType"`
	ResourceID   string            `json:"resourceId"`
	Action       string            `json:"action"`
	Timestamp    time.Time         `json:"timestamp"`
	Outcome      string            `json:"outcome"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}
