package hwtest

import (
	"time"

	"github.com/opencenter/openCenter-sprout/internal/core/machine"
)

type Status string

const (
	StatusPassed  Status = "passed"
	StatusFailed  Status = "failed"
	StatusSkipped Status = "skipped"
)

type Check struct {
	Name     string `json:"name"`
	Status   Status `json:"status"`
	Required bool   `json:"required"`
	Summary  string `json:"summary,omitempty"`
}

type Result struct {
	Status      Status              `json:"status"`
	Summary     string              `json:"summary,omitempty"`
	Checks      []Check             `json:"checks,omitempty"`
	Interfaces  []machine.Interface `json:"interfaces,omitempty"`
	Disks       []machine.Disk      `json:"disks,omitempty"`
	CollectedAt time.Time           `json:"collectedAt"`
}
