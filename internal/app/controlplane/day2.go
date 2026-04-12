package controlplane

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/opencenter/openCenter-sprout/internal/core/approval"
	"github.com/opencenter/openCenter-sprout/internal/core/day2"
	"github.com/opencenter/openCenter-sprout/internal/core/evidence"
	"github.com/opencenter/openCenter-sprout/internal/core/policy"
	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
	"github.com/opencenter/openCenter-sprout/internal/platform/auth"
	"github.com/opencenter/openCenter-sprout/internal/platform/messaging"
	"github.com/opencenter/openCenter-sprout/internal/platform/store"
)

type CreateApprovalInput struct {
	MachineID string
	Action    day2.ActionName
	Decision  approval.Decision
	Reason    string
}

type ExecuteActionInput struct {
	MachineID  string
	Action     day2.ActionName
	Reason     string
	ApprovalID string
	Command    string
	ImageRef   string
	ProfileRef string
}

func (s *Service) ListDay2Actions(_ context.Context, actor Actor) ([]day2.Definition, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) && len(actor.SiteRoles) == 0 {
		return nil, ErrForbidden
	}
	return day2.Registry(), nil
}

func (s *Service) CreateApproval(ctx context.Context, actor Actor, input CreateApprovalInput) (approval.Record, error) {
	definition, ok := day2.LookupAction(input.Action)
	if !ok {
		return approval.Record{}, fmt.Errorf("unknown day2 action %q", input.Action)
	}
	host, err := s.repo.GetMachine(ctx, input.MachineID)
	if err != nil {
		return approval.Record{}, fmt.Errorf("get machine: %w", err)
	}
	if err := s.requireSitePermission(actor, host.SiteID, auth.PermissionAdmin); err != nil {
		return approval.Record{}, err
	}
	if input.Decision != approval.DecisionApproved && input.Decision != approval.DecisionRejected {
		return approval.Record{}, fmt.Errorf("unsupported approval decision %q", input.Decision)
	}
	now := time.Now().UTC()
	item := approval.Record{
		ID:         uuid.NewString(),
		MachineID:  host.ID,
		SiteID:     host.SiteID,
		Action:     definition.Name,
		Decision:   input.Decision,
		ApprovedBy: actor.Subject,
		Reason:     input.Reason,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.repo.CreateApproval(ctx, item); err != nil {
		return approval.Record{}, err
	}
	s.writeAudit(ctx, actor, "approval", item.ID, "approval.created", "succeeded", map[string]string{
		"machineId": host.ID,
		"action":    string(item.Action),
		"decision":  string(item.Decision),
	})
	return item, nil
}

func (s *Service) ListApprovals(ctx context.Context, actor Actor, machineID string) ([]approval.Record, error) {
	if machineID != "" {
		host, err := s.repo.GetMachine(ctx, machineID)
		if err != nil {
			return nil, err
		}
		if err := s.requireSitePermission(actor, host.SiteID, auth.PermissionRead); err != nil {
			return nil, err
		}
		return s.repo.ListApprovals(ctx, machineID)
	}
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.repo.ListApprovals(ctx, "")
}

func (s *Service) ExecuteAction(ctx context.Context, actor Actor, input ExecuteActionInput) (day2.Execution, error) {
	definition, ok := day2.LookupAction(input.Action)
	if !ok {
		return day2.Execution{}, fmt.Errorf("unknown day2 action %q", input.Action)
	}
	host, err := s.repo.GetMachine(ctx, input.MachineID)
	if err != nil {
		return day2.Execution{}, fmt.Errorf("get machine: %w", err)
	}
	if err := s.requireSitePermission(actor, host.SiteID, auth.PermissionOperate); err != nil {
		return day2.Execution{}, err
	}
	if err := s.validateActionApproval(ctx, host.ID, definition, input.ApprovalID); err != nil {
		return day2.Execution{}, err
	}
	if err := s.evaluateActionPolicy(ctx, actor, host.ID, input); err != nil {
		return day2.Execution{}, err
	}

	var run workflow.Run
	switch input.Action {
	case day2.ActionReprovision:
		if strings.TrimSpace(input.ImageRef) == "" || strings.TrimSpace(input.ProfileRef) == "" {
			return day2.Execution{}, fmt.Errorf("reprovision requires imageRef and profileRef")
		}
		run, err = s.StartWorkflow(ctx, actor, StartWorkflowInput{
			MachineID:  host.ID,
			Type:       workflow.TypeProvision,
			Reason:     input.Reason,
			ImageRef:   input.ImageRef,
			ProfileRef: input.ProfileRef,
		})
	case day2.ActionRelease:
		run, err = s.StartWorkflow(ctx, actor, StartWorkflowInput{
			MachineID: host.ID,
			Type:      workflow.TypeRelease,
			Reason:    input.Reason,
		})
	default:
		run, err = s.StartWorkflow(ctx, actor, StartWorkflowInput{
			MachineID: host.ID,
			Type:      workflow.TypeDay2,
			Reason:    input.Reason,
			Action:    string(input.Action),
			Command:   input.Command,
		})
	}
	if err != nil {
		return day2.Execution{}, err
	}

	now := time.Now().UTC()
	item := day2.Execution{
		ID:          uuid.NewString(),
		MachineID:   host.ID,
		SiteID:      host.SiteID,
		Action:      definition.Name,
		Status:      run.Status,
		RequestedBy: actor.Subject,
		ApprovalID:  input.ApprovalID,
		WorkflowID:  run.ID,
		Reason:      input.Reason,
		Command:     input.Command,
		ImageRef:    input.ImageRef,
		ProfileRef:  input.ProfileRef,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.CreateActionExecution(ctx, item); err != nil {
		return day2.Execution{}, err
	}
	s.writeAudit(ctx, actor, "action-execution", item.ID, "action-execution.created", "succeeded", map[string]string{
		"machineId":  host.ID,
		"action":     string(item.Action),
		"workflowId": item.WorkflowID,
	})
	return item, nil
}

func (s *Service) ListActionExecutions(ctx context.Context, actor Actor, machineID string) ([]day2.Execution, error) {
	if machineID != "" {
		host, err := s.repo.GetMachine(ctx, machineID)
		if err != nil {
			return nil, err
		}
		if err := s.requireSitePermission(actor, host.SiteID, auth.PermissionRead); err != nil {
			return nil, err
		}
		return s.repo.ListActionExecutions(ctx, machineID)
	}
	items, err := s.repo.ListActionExecutions(ctx, "")
	if err != nil {
		return nil, err
	}
	items = s.filterActionExecutionsByActor(actor, items)
	if len(items) == 0 && !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return items, nil
}

func (s *Service) GetActionExecution(ctx context.Context, actor Actor, executionID string) (day2.Execution, error) {
	item, err := s.repo.GetActionExecution(ctx, executionID)
	if err != nil {
		return day2.Execution{}, err
	}
	if err := s.requireSitePermission(actor, item.SiteID, auth.PermissionRead); err != nil {
		return day2.Execution{}, err
	}
	return item, nil
}

func (s *Service) ListEvidence(ctx context.Context, actor Actor, executionID string) ([]evidence.Record, error) {
	item, err := s.repo.GetActionExecution(ctx, executionID)
	if err != nil {
		return nil, err
	}
	if err := s.requireSitePermission(actor, item.SiteID, auth.PermissionRead); err != nil {
		return nil, err
	}
	return s.repo.ListEvidence(ctx, executionID)
}

func (s *Service) ListPolicyDecisions(ctx context.Context, actor Actor, machineID string) ([]policy.Decision, error) {
	if machineID != "" {
		host, err := s.repo.GetMachine(ctx, machineID)
		if err != nil {
			return nil, err
		}
		if err := s.requireSitePermission(actor, host.SiteID, auth.PermissionRead); err != nil {
			return nil, err
		}
		return s.repo.ListPolicyDecisions(ctx, machineID)
	}
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.repo.ListPolicyDecisions(ctx, "")
}

func (s *Service) validateActionApproval(ctx context.Context, machineID string, definition day2.Definition, approvalID string) error {
	if !definition.RequiresApproval {
		return nil
	}
	if strings.TrimSpace(approvalID) == "" {
		return fmt.Errorf("action %s requires an approval", definition.Name)
	}
	record, err := s.repo.GetApproval(ctx, approvalID)
	if err != nil {
		return fmt.Errorf("get approval: %w", err)
	}
	if record.MachineID != machineID || record.Action != definition.Name {
		return fmt.Errorf("approval %s does not match action request", approvalID)
	}
	if record.Decision != approval.DecisionApproved {
		return fmt.Errorf("approval %s is not approved", approvalID)
	}
	if record.ExpiresAt != nil && record.ExpiresAt.Before(time.Now().UTC()) {
		return fmt.Errorf("approval %s has expired", approvalID)
	}
	return nil
}

func (s *Service) evaluateActionPolicy(ctx context.Context, actor Actor, machineID string, input ExecuteActionInput) error {
	host, err := s.repo.GetMachine(ctx, machineID)
	if err != nil {
		return err
	}
	if input.Action != day2.ActionRemoteTask {
		_ = s.repo.CreatePolicyDecision(ctx, policy.Decision{
			ID:        uuid.NewString(),
			SiteID:    host.SiteID,
			MachineID: machineID,
			Action:    string(input.Action),
			Subject:   actor.Subject,
			Allowed:   true,
			Reason:    "action allowed by registry",
			CreatedAt: time.Now().UTC(),
		})
		return nil
	}
	if err := validateRemoteTaskCommand(input.Command); err != nil {
		_ = s.repo.CreatePolicyDecision(ctx, policy.Decision{
			ID:        uuid.NewString(),
			SiteID:    host.SiteID,
			MachineID: machineID,
			Action:    string(input.Action),
			Subject:   actor.Subject,
			Allowed:   false,
			Reason:    err.Error(),
			CreatedAt: time.Now().UTC(),
		})
		s.writeAudit(ctx, actor, "machine", machineID, "policy.denied", "failed", map[string]string{
			"action":  string(input.Action),
			"command": input.Command,
			"reason":  err.Error(),
		})
		return err
	}
	_ = s.repo.CreatePolicyDecision(ctx, policy.Decision{
		ID:        uuid.NewString(),
		SiteID:    host.SiteID,
		MachineID: machineID,
		Action:    string(input.Action),
		Subject:   actor.Subject,
		Allowed:   true,
		Reason:    "remote task command allowed",
		CreatedAt: time.Now().UTC(),
	})
	return nil
}

func validateRemoteTaskCommand(command string) error {
	command = strings.TrimSpace(command)
	if command == "" {
		return fmt.Errorf("remote task command is required")
	}
	if len(command) > 120 {
		return fmt.Errorf("remote task command exceeds 120 characters")
	}
	if strings.ContainsAny(command, ";|&><$`()") {
		return fmt.Errorf("remote task command contains forbidden shell metacharacters")
	}
	parts := strings.Fields(command)
	if len(parts) == 0 || len(parts) > 8 {
		return fmt.Errorf("remote task command must contain between 1 and 8 arguments")
	}
	switch parts[0] {
	case "echo", "hostname", "uptime", "uname":
		return nil
	case "systemctl":
		if len(parts) >= 2 && parts[1] == "status" {
			return nil
		}
	case "journalctl":
		if len(parts) >= 2 && parts[1] == "-n" {
			return nil
		}
	}
	return fmt.Errorf("remote task command %q is not allowed", parts[0])
}

func (s *Service) trackActionExecution(ctx context.Context, run workflow.Run, update messaging.WorkflowStatus, now time.Time) error {
	item, err := s.repo.GetActionExecutionByWorkflowID(ctx, run.ID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
		return err
	}
	item.Status = update.Status
	item.ResultSummary = update.ResultSummary
	item.UpdatedAt = now
	if err := s.repo.UpdateActionExecution(ctx, item); err != nil {
		return err
	}
	for _, ref := range update.EvidenceRefs {
		if err := s.repo.CreateEvidence(ctx, evidence.Record{
			ID:          uuid.NewString(),
			ExecutionID: item.ID,
			URI:         ref,
			Kind:        evidenceKind(ref),
			CreatedAt:   now,
		}); err != nil {
			return err
		}
	}
	return nil
}

func evidenceKind(ref string) string {
	if prefix, _, ok := strings.Cut(ref, "://"); ok {
		return prefix
	}
	return "reference"
}
