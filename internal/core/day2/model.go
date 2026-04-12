package day2

import (
	"time"

	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
)

type ActionName string

const (
	ActionReboot           ActionName = "reboot"
	ActionReprovision      ActionName = "reprovision"
	ActionRelease          ActionName = "release"
	ActionMaintenanceEnter ActionName = "maintenance-enter"
	ActionMaintenanceExit  ActionName = "maintenance-exit"
	ActionRemoteTask       ActionName = "remote-task"
)

type Definition struct {
	Name             ActionName `json:"name"`
	Description      string     `json:"description"`
	RequiresApproval bool       `json:"requiresApproval"`
}

type Execution struct {
	ID            string          `json:"id"`
	MachineID     string          `json:"machineId"`
	SiteID        string          `json:"siteId"`
	Action        ActionName      `json:"action"`
	Status        workflow.Status `json:"status"`
	RequestedBy   string          `json:"requestedBy"`
	ApprovalID    string          `json:"approvalId,omitempty"`
	WorkflowID    string          `json:"workflowId,omitempty"`
	Reason        string          `json:"reason,omitempty"`
	Command       string          `json:"command,omitempty"`
	ImageRef      string          `json:"imageRef,omitempty"`
	ProfileRef    string          `json:"profileRef,omitempty"`
	ResultSummary string          `json:"resultSummary,omitempty"`
	CreatedAt     time.Time       `json:"createdAt"`
	UpdatedAt     time.Time       `json:"updatedAt"`
}

var registry = []Definition{
	{Name: ActionReboot, Description: "Restart a machine through the site agent or BMC", RequiresApproval: true},
	{Name: ActionReprovision, Description: "Re-run provisioning on a machine with an approved image/profile", RequiresApproval: true},
	{Name: ActionRelease, Description: "Release a machine back into available inventory", RequiresApproval: true},
	{Name: ActionMaintenanceEnter, Description: "Enter maintenance mode without reprovisioning", RequiresApproval: false},
	{Name: ActionMaintenanceExit, Description: "Exit maintenance mode and return to ready state", RequiresApproval: false},
	{Name: ActionRemoteTask, Description: "Run a bounded diagnostic command through the site agent", RequiresApproval: true},
}

func Registry() []Definition {
	items := make([]Definition, len(registry))
	copy(items, registry)
	return items
}

func LookupAction(name ActionName) (Definition, bool) {
	for _, item := range registry {
		if item.Name == name {
			return item, true
		}
	}
	return Definition{}, false
}
