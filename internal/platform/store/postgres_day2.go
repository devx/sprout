package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/opencenter/openCenter-sprout/internal/core/approval"
	"github.com/opencenter/openCenter-sprout/internal/core/day2"
	"github.com/opencenter/openCenter-sprout/internal/core/evidence"
	"github.com/opencenter/openCenter-sprout/internal/core/policy"
)

func (p *Postgres) CreateApproval(ctx context.Context, item approval.Record) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO approvals(id, machine_id, site_id, action, decision, approved_by, reason, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, item.ID, item.MachineID, item.SiteID, item.Action, item.Decision, item.ApprovedBy, emptyString(item.Reason), nullableTime(item.ExpiresAt), item.CreatedAt, item.UpdatedAt)
	return err
}

func (p *Postgres) GetApproval(ctx context.Context, id string) (approval.Record, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, machine_id, site_id, action, decision, approved_by, reason, expires_at, created_at, updated_at
		FROM approvals WHERE id = $1
	`, id)
	return scanApproval(row)
}

func (p *Postgres) ListApprovals(ctx context.Context, machineID string) ([]approval.Record, error) {
	query := `
		SELECT id, machine_id, site_id, action, decision, approved_by, reason, expires_at, created_at, updated_at
		FROM approvals
	`
	args := []any{}
	if machineID != "" {
		query += ` WHERE machine_id = $1`
		args = append(args, machineID)
	}
	query += ` ORDER BY created_at`
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []approval.Record{}
	for rows.Next() {
		item, err := scanApproval(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) CreateActionExecution(ctx context.Context, item day2.Execution) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO action_executions(id, machine_id, site_id, action, status, requested_by, approval_id, workflow_id, reason, command, image_ref, profile_ref, result_summary, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`, item.ID, item.MachineID, item.SiteID, item.Action, item.Status, item.RequestedBy, emptyString(item.ApprovalID), emptyString(item.WorkflowID), emptyString(item.Reason), emptyString(item.Command), emptyString(item.ImageRef), emptyString(item.ProfileRef), emptyString(item.ResultSummary), item.CreatedAt, item.UpdatedAt)
	return err
}

func (p *Postgres) GetActionExecution(ctx context.Context, id string) (day2.Execution, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, machine_id, site_id, action, status, requested_by, approval_id, workflow_id, reason, command, image_ref, profile_ref, result_summary, created_at, updated_at
		FROM action_executions WHERE id = $1
	`, id)
	return scanActionExecution(row)
}

func (p *Postgres) GetActionExecutionByWorkflowID(ctx context.Context, workflowID string) (day2.Execution, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, machine_id, site_id, action, status, requested_by, approval_id, workflow_id, reason, command, image_ref, profile_ref, result_summary, created_at, updated_at
		FROM action_executions WHERE workflow_id = $1
	`, workflowID)
	return scanActionExecution(row)
}

func (p *Postgres) UpdateActionExecution(ctx context.Context, item day2.Execution) error {
	_, err := p.pool.Exec(ctx, `
		UPDATE action_executions
		SET machine_id = $2, site_id = $3, action = $4, status = $5, requested_by = $6, approval_id = $7, workflow_id = $8,
		    reason = $9, command = $10, image_ref = $11, profile_ref = $12, result_summary = $13, updated_at = $14
		WHERE id = $1
	`, item.ID, item.MachineID, item.SiteID, item.Action, item.Status, item.RequestedBy, emptyString(item.ApprovalID), emptyString(item.WorkflowID), emptyString(item.Reason), emptyString(item.Command), emptyString(item.ImageRef), emptyString(item.ProfileRef), emptyString(item.ResultSummary), item.UpdatedAt)
	return err
}

func (p *Postgres) ListActionExecutions(ctx context.Context, machineID string) ([]day2.Execution, error) {
	query := `
		SELECT id, machine_id, site_id, action, status, requested_by, approval_id, workflow_id, reason, command, image_ref, profile_ref, result_summary, created_at, updated_at
		FROM action_executions
	`
	args := []any{}
	if machineID != "" {
		query += ` WHERE machine_id = $1`
		args = append(args, machineID)
	}
	query += ` ORDER BY created_at`
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []day2.Execution{}
	for rows.Next() {
		item, err := scanActionExecution(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) CreateEvidence(ctx context.Context, item evidence.Record) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO evidence_records(id, execution_id, uri, kind, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, item.ID, item.ExecutionID, item.URI, item.Kind, item.CreatedAt)
	return err
}

func (p *Postgres) ListEvidence(ctx context.Context, executionID string) ([]evidence.Record, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, execution_id, uri, kind, created_at
		FROM evidence_records WHERE execution_id = $1 ORDER BY created_at
	`, executionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []evidence.Record{}
	for rows.Next() {
		item, err := scanEvidence(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) CreatePolicyDecision(ctx context.Context, item policy.Decision) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO policy_decisions(id, site_id, machine_id, action, subject, allowed, reason, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, item.ID, item.SiteID, item.MachineID, item.Action, item.Subject, item.Allowed, item.Reason, item.CreatedAt)
	return err
}

func (p *Postgres) ListPolicyDecisions(ctx context.Context, machineID string) ([]policy.Decision, error) {
	query := `
		SELECT id, site_id, machine_id, action, subject, allowed, reason, created_at
		FROM policy_decisions
	`
	args := []any{}
	if machineID != "" {
		query += ` WHERE machine_id = $1`
		args = append(args, machineID)
	}
	query += ` ORDER BY created_at`
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []policy.Decision{}
	for rows.Next() {
		item, err := scanPolicyDecision(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanApproval(row scanner) (approval.Record, error) {
	var item approval.Record
	var reason *string
	var expiresAt pgtype.Timestamptz
	if err := row.Scan(&item.ID, &item.MachineID, &item.SiteID, &item.Action, &item.Decision, &item.ApprovedBy, &reason, &expiresAt, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return approval.Record{}, err
	}
	if reason != nil {
		item.Reason = *reason
	}
	if expiresAt.Valid {
		item.ExpiresAt = &expiresAt.Time
	}
	return item, nil
}

func scanActionExecution(row scanner) (day2.Execution, error) {
	var item day2.Execution
	var approvalID, workflowID, reason, command, imageRef, profileRef, resultSummary *string
	if err := row.Scan(&item.ID, &item.MachineID, &item.SiteID, &item.Action, &item.Status, &item.RequestedBy, &approvalID, &workflowID, &reason, &command, &imageRef, &profileRef, &resultSummary, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return day2.Execution{}, err
	}
	if approvalID != nil {
		item.ApprovalID = *approvalID
	}
	if workflowID != nil {
		item.WorkflowID = *workflowID
	}
	if reason != nil {
		item.Reason = *reason
	}
	if command != nil {
		item.Command = *command
	}
	if imageRef != nil {
		item.ImageRef = *imageRef
	}
	if profileRef != nil {
		item.ProfileRef = *profileRef
	}
	if resultSummary != nil {
		item.ResultSummary = *resultSummary
	}
	return item, nil
}

func scanEvidence(row scanner) (evidence.Record, error) {
	var item evidence.Record
	if err := row.Scan(&item.ID, &item.ExecutionID, &item.URI, &item.Kind, &item.CreatedAt); err != nil {
		return evidence.Record{}, err
	}
	return item, nil
}

func scanPolicyDecision(row scanner) (policy.Decision, error) {
	var item policy.Decision
	if err := row.Scan(&item.ID, &item.SiteID, &item.MachineID, &item.Action, &item.Subject, &item.Allowed, &item.Reason, &item.CreatedAt); err != nil {
		return policy.Decision{}, err
	}
	return item, nil
}

func nullableTime(value *time.Time) any {
	if value == nil || value.IsZero() {
		return nil
	}
	return *value
}
