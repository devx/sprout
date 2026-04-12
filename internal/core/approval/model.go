package approval

import (
	"time"

	"github.com/opencenter/openCenter-sprout/internal/core/day2"
)

type Decision string

const (
	DecisionApproved Decision = "approved"
	DecisionRejected Decision = "rejected"
)

type Record struct {
	ID         string          `json:"id"`
	MachineID  string          `json:"machineId"`
	SiteID     string          `json:"siteId"`
	Action     day2.ActionName `json:"action"`
	Decision   Decision        `json:"decision"`
	ApprovedBy string          `json:"approvedBy"`
	Reason     string          `json:"reason,omitempty"`
	ExpiresAt  *time.Time      `json:"expiresAt,omitempty"`
	CreatedAt  time.Time       `json:"createdAt"`
	UpdatedAt  time.Time       `json:"updatedAt"`
}
