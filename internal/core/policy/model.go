package policy

import "time"

type Decision struct {
	ID        string    `json:"id"`
	SiteID    string    `json:"siteId"`
	MachineID string    `json:"machineId"`
	Action    string    `json:"action"`
	Subject   string    `json:"subject"`
	Allowed   bool      `json:"allowed"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"createdAt"`
}
