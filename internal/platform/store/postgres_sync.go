package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/opencenter/openCenter-sprout/internal/core/syncjob"
)

func (p *Postgres) CreateSyncJob(ctx context.Context, item syncjob.Job) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO sync_jobs(id, site_id, artifact_ref, mode, status, assigned_agent_id, lease_expires_at, result_summary, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, item.ID, item.SiteID, item.ArtifactRef, item.Mode, item.Status, emptyString(item.AssignedAgentID), item.LeaseExpiresAt, emptyString(item.ResultSummary), item.CreatedAt, item.UpdatedAt)
	return err
}

func (p *Postgres) GetSyncJob(ctx context.Context, id string) (syncjob.Job, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, site_id, artifact_ref, mode, status, assigned_agent_id, lease_expires_at, result_summary, created_at, updated_at
		FROM sync_jobs WHERE id = $1
	`, id)
	return scanSyncJob(row)
}

func (p *Postgres) UpdateSyncJob(ctx context.Context, item syncjob.Job) error {
	_, err := p.pool.Exec(ctx, `
		UPDATE sync_jobs
		SET site_id = $2, artifact_ref = $3, mode = $4, status = $5, assigned_agent_id = $6,
		    lease_expires_at = $7, result_summary = $8, updated_at = $9
		WHERE id = $1
	`, item.ID, item.SiteID, item.ArtifactRef, item.Mode, item.Status, emptyString(item.AssignedAgentID), item.LeaseExpiresAt, emptyString(item.ResultSummary), item.UpdatedAt)
	return err
}

func (p *Postgres) ListSyncJobs(ctx context.Context, siteID string) ([]syncjob.Job, error) {
	query := `
		SELECT id, site_id, artifact_ref, mode, status, assigned_agent_id, lease_expires_at, result_summary, created_at, updated_at
		FROM sync_jobs
	`
	args := []any{}
	if siteID != "" {
		query += ` WHERE site_id = $1`
		args = append(args, siteID)
	}
	query += ` ORDER BY created_at`
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []syncjob.Job{}
	for rows.Next() {
		item, err := scanSyncJob(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanSyncJob(row scanner) (syncjob.Job, error) {
	var item syncjob.Job
	var assignedAgentID, resultSummary *string
	var leaseExpiresAt pgtype.Timestamptz
	if err := row.Scan(&item.ID, &item.SiteID, &item.ArtifactRef, &item.Mode, &item.Status, &assignedAgentID, &leaseExpiresAt, &resultSummary, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return syncjob.Job{}, err
	}
	if assignedAgentID != nil {
		item.AssignedAgentID = *assignedAgentID
	}
	if leaseExpiresAt.Valid {
		item.LeaseExpiresAt = &leaseExpiresAt.Time
	}
	if resultSummary != nil {
		item.ResultSummary = *resultSummary
	}
	return item, nil
}
