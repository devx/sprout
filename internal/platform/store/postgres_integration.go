package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/opencenter/openCenter-sprout/internal/core/integrationjob"
)

func (p *Postgres) CreateIntegrationJob(ctx context.Context, item integrationjob.Job) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO integration_jobs(id, name, site_id, machine_id, kind, provider, endpoint, status, last_run_at, result_summary, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, item.ID, item.Name, item.SiteID, emptyString(item.MachineID), item.Kind, item.Provider, item.Endpoint, item.Status, nullableTime(item.LastRunAt), emptyString(item.ResultSummary), item.CreatedAt, item.UpdatedAt)
	return err
}

func (p *Postgres) GetIntegrationJob(ctx context.Context, id string) (integrationjob.Job, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, name, site_id, machine_id, kind, provider, endpoint, status, last_run_at, result_summary, created_at, updated_at
		FROM integration_jobs WHERE id = $1
	`, id)
	return scanIntegrationJob(row)
}

func (p *Postgres) UpdateIntegrationJob(ctx context.Context, item integrationjob.Job) error {
	_, err := p.pool.Exec(ctx, `
		UPDATE integration_jobs
		SET name = $2, site_id = $3, machine_id = $4, kind = $5, provider = $6, endpoint = $7, status = $8, last_run_at = $9, result_summary = $10, updated_at = $11
		WHERE id = $1
	`, item.ID, item.Name, item.SiteID, emptyString(item.MachineID), item.Kind, item.Provider, item.Endpoint, item.Status, nullableTime(item.LastRunAt), emptyString(item.ResultSummary), item.UpdatedAt)
	return err
}

func (p *Postgres) ListIntegrationJobs(ctx context.Context, siteID string) ([]integrationjob.Job, error) {
	query := `
		SELECT id, name, site_id, machine_id, kind, provider, endpoint, status, last_run_at, result_summary, created_at, updated_at
		FROM integration_jobs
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

	items := []integrationjob.Job{}
	for rows.Next() {
		item, err := scanIntegrationJob(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanIntegrationJob(row scanner) (integrationjob.Job, error) {
	var item integrationjob.Job
	var machineID, resultSummary *string
	var lastRunAt pgtype.Timestamptz
	if err := row.Scan(&item.ID, &item.Name, &item.SiteID, &machineID, &item.Kind, &item.Provider, &item.Endpoint, &item.Status, &lastRunAt, &resultSummary, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return integrationjob.Job{}, err
	}
	if machineID != nil {
		item.MachineID = *machineID
	}
	if lastRunAt.Valid {
		item.LastRunAt = &lastRunAt.Time
	}
	if resultSummary != nil {
		item.ResultSummary = *resultSummary
	}
	return item, nil
}
