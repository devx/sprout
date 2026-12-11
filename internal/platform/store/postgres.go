package store

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/opencenter/openCenter-sprout/internal/core/audit"
	"github.com/opencenter/openCenter-sprout/internal/core/discovery"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/core/provisioning"
	"github.com/opencenter/openCenter-sprout/internal/core/site"
	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func OpenPostgres(ctx context.Context, url string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("open postgres pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Pool() *pgxpool.Pool {
	return p.pool
}

func (p *Postgres) Close() {
	p.pool.Close()
}

func (p *Postgres) CreateSite(ctx context.Context, item site.Site) error {
	labels, err := marshalJSON(item.Labels)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		INSERT INTO sites(id, name, slug, status, labels, agent_count, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, item.ID, item.Name, item.Slug, item.Status, jsonArg(labels), item.AgentCount, item.CreatedAt, item.UpdatedAt)
	return err
}

func (p *Postgres) GetSite(ctx context.Context, id string) (site.Site, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, name, slug, status, labels, agent_count, created_at, updated_at
		FROM sites WHERE id = $1
	`, id)
	return scanSite(row)
}

func (p *Postgres) GetSiteBySlug(ctx context.Context, slug string) (site.Site, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, name, slug, status, labels, agent_count, created_at, updated_at
		FROM sites WHERE slug = $1
	`, slug)
	return scanSite(row)
}

func (p *Postgres) ListSites(ctx context.Context) ([]site.Site, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, name, slug, status, labels, agent_count, created_at, updated_at
		FROM sites ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []site.Site{}
	for rows.Next() {
		item, err := scanSite(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) UpdateSite(ctx context.Context, item site.Site) error {
	labels, err := marshalJSON(item.Labels)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		UPDATE sites
		SET name = $2, slug = $3, status = $4, labels = $5, agent_count = $6, updated_at = $7
		WHERE id = $1
	`, item.ID, item.Name, item.Slug, item.Status, jsonArg(labels), item.AgentCount, item.UpdatedAt)
	return err
}

func (p *Postgres) CreateAgent(ctx context.Context, item site.Agent) error {
	capabilities, err := marshalJSON(item.Capabilities)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		INSERT INTO agents(id, site_id, site_slug, agent_name, version, subject, status, capabilities, last_heartbeat_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, item.ID, item.SiteID, item.SiteSlug, item.AgentName, item.Version, item.Subject, item.Status, jsonArg(capabilities), nilTime(item.LastHeartbeatAt), item.CreatedAt, item.UpdatedAt)
	return err
}

func (p *Postgres) GetAgent(ctx context.Context, id string) (site.Agent, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, site_id, site_slug, agent_name, version, subject, status, capabilities, last_heartbeat_at, created_at, updated_at
		FROM agents WHERE id = $1
	`, id)
	return scanAgent(row)
}

func (p *Postgres) ListAgents(ctx context.Context, siteID string) ([]site.Agent, error) {
	query := `
		SELECT id, site_id, site_slug, agent_name, version, subject, status, capabilities, last_heartbeat_at, created_at, updated_at
		FROM agents
	`
	args := []any{}
	if siteID != "" {
		query += ` WHERE site_id = $1`
		args = append(args, siteID)
	}
	query += ` ORDER BY agent_name`
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []site.Agent{}
	for rows.Next() {
		item, err := scanAgent(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) UpdateAgent(ctx context.Context, item site.Agent) error {
	capabilities, err := marshalJSON(item.Capabilities)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		UPDATE agents
		SET site_id = $2, site_slug = $3, agent_name = $4, version = $5, subject = $6, status = $7,
		    capabilities = $8, last_heartbeat_at = $9, updated_at = $10
		WHERE id = $1
	`, item.ID, item.SiteID, item.SiteSlug, item.AgentName, item.Version, item.Subject, item.Status, jsonArg(capabilities), nilTime(item.LastHeartbeatAt), item.UpdatedAt)
	return err
}

func (p *Postgres) CreateMachine(ctx context.Context, item machine.Machine) error {
	labels, err := marshalJSON(item.Labels)
	if err != nil {
		return err
	}
	interfaces, err := marshalJSON(item.Interfaces)
	if err != nil {
		return err
	}
	disks, err := marshalJSON(item.Disks)
	if err != nil {
		return err
	}
	bmcValue, err := marshalJSON(item.BMC)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		INSERT INTO machines(id, site_id, hostname, serial_number, asset_tag, architecture, lifecycle_state, power_state, labels, interfaces, disks, bmc, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`, item.ID, item.SiteID, emptyString(item.Hostname), emptyString(item.SerialNumber), emptyString(item.AssetTag), item.Architecture, item.LifecycleState, item.PowerState, jsonArg(labels), jsonArg(interfaces), jsonArg(disks), nullableJSON(item.BMC, bmcValue), item.CreatedAt, item.UpdatedAt)
	return err
}

func (p *Postgres) GetMachine(ctx context.Context, id string) (machine.Machine, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, site_id, hostname, serial_number, asset_tag, architecture, lifecycle_state, power_state,
		       labels, interfaces, disks, bmc, created_at, updated_at
		FROM machines WHERE id = $1
	`, id)
	return scanMachine(row)
}

func (p *Postgres) UpdateMachine(ctx context.Context, item machine.Machine) error {
	labels, err := marshalJSON(item.Labels)
	if err != nil {
		return err
	}
	interfaces, err := marshalJSON(item.Interfaces)
	if err != nil {
		return err
	}
	disks, err := marshalJSON(item.Disks)
	if err != nil {
		return err
	}
	bmcValue, err := marshalJSON(item.BMC)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		UPDATE machines
		SET site_id = $2, hostname = $3, serial_number = $4, asset_tag = $5, architecture = $6,
		    lifecycle_state = $7, power_state = $8, labels = $9, interfaces = $10, disks = $11, bmc = $12, updated_at = $13
		WHERE id = $1
	`, item.ID, item.SiteID, emptyString(item.Hostname), emptyString(item.SerialNumber), emptyString(item.AssetTag), item.Architecture, item.LifecycleState, item.PowerState, jsonArg(labels), jsonArg(interfaces), jsonArg(disks), nullableJSON(item.BMC, bmcValue), item.UpdatedAt)
	return err
}

func (p *Postgres) ListMachines(ctx context.Context, siteID string) ([]machine.Machine, error) {
	query := `
		SELECT id, site_id, hostname, serial_number, asset_tag, architecture, lifecycle_state, power_state,
		       labels, interfaces, disks, bmc, created_at, updated_at
		FROM machines
	`
	args := []any{}
	if siteID != "" {
		query += ` WHERE site_id = $1`
		args = append(args, siteID)
	}
	query += ` ORDER BY hostname NULLS LAST, id`
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []machine.Machine{}
	for rows.Next() {
		item, err := scanMachine(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) CreateDiscovery(ctx context.Context, item discovery.Record) error {
	interfaces, err := marshalJSON(item.Interfaces)
	if err != nil {
		return err
	}
	disks, err := marshalJSON(item.Disks)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		INSERT INTO discoveries(id, site_id, agent_id, source, hostname, serial_number, architecture, interfaces, disks, status, accepted_machine_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`, item.ID, item.SiteID, item.AgentID, item.Source, emptyString(item.Hostname), emptyString(item.SerialNumber), item.Architecture, jsonArg(interfaces), jsonArg(disks), item.Status, emptyString(item.AcceptedMachineID), item.CreatedAt, item.UpdatedAt)
	return err
}

func (p *Postgres) GetDiscovery(ctx context.Context, id string) (discovery.Record, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, site_id, agent_id, source, hostname, serial_number, architecture, interfaces, disks, status, accepted_machine_id, created_at, updated_at
		FROM discoveries WHERE id = $1
	`, id)
	return scanDiscovery(row)
}

func (p *Postgres) UpdateDiscovery(ctx context.Context, item discovery.Record) error {
	interfaces, err := marshalJSON(item.Interfaces)
	if err != nil {
		return err
	}
	disks, err := marshalJSON(item.Disks)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		UPDATE discoveries
		SET site_id = $2, agent_id = $3, source = $4, hostname = $5, serial_number = $6, architecture = $7,
		    interfaces = $8, disks = $9, status = $10, accepted_machine_id = $11, updated_at = $12
		WHERE id = $1
	`, item.ID, item.SiteID, item.AgentID, item.Source, emptyString(item.Hostname), emptyString(item.SerialNumber), item.Architecture, jsonArg(interfaces), jsonArg(disks), item.Status, emptyString(item.AcceptedMachineID), item.UpdatedAt)
	return err
}

func (p *Postgres) ListDiscoveries(ctx context.Context, siteID string) ([]discovery.Record, error) {
	query := `
		SELECT id, site_id, agent_id, source, hostname, serial_number, architecture, interfaces, disks, status, accepted_machine_id, created_at, updated_at
		FROM discoveries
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

	items := []discovery.Record{}
	for rows.Next() {
		item, err := scanDiscovery(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) CreateArtifact(ctx context.Context, item provisioning.Artifact) error {
	upstream, err := marshalJSON(item.Upstream)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		INSERT INTO artifacts(id, ref, name, backend, base_url, bucket, prefix, upstream, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, item.ID, item.Ref, item.Name, item.Backend, item.BaseURL, emptyString(item.Bucket), emptyString(item.Prefix), nullableJSON(item.Upstream, upstream), item.CreatedAt, item.UpdatedAt)
	return err
}

func (p *Postgres) GetArtifactByRef(ctx context.Context, ref string) (provisioning.Artifact, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, ref, name, backend, base_url, bucket, prefix, upstream, created_at, updated_at
		FROM artifacts WHERE ref = $1
	`, ref)
	return scanArtifact(row)
}

func (p *Postgres) GetArtifact(ctx context.Context, id string) (provisioning.Artifact, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, ref, name, backend, base_url, bucket, prefix, upstream, created_at, updated_at
		FROM artifacts WHERE id = $1
	`, id)
	return scanArtifact(row)
}

func (p *Postgres) ListArtifacts(ctx context.Context) ([]provisioning.Artifact, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, ref, name, backend, base_url, bucket, prefix, upstream, created_at, updated_at
		FROM artifacts ORDER BY ref
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []provisioning.Artifact{}
	for rows.Next() {
		item, err := scanArtifact(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) CreateImage(ctx context.Context, item provisioning.Image) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO images(id, ref, name, architecture, os_family, artifact_ref, kernel_path, initrd_path, stage2_path, kernel_args, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, item.ID, item.Ref, item.Name, item.Architecture, emptyString(string(item.OSFamily)), item.ArtifactRef, item.KernelPath, item.InitrdPath, emptyString(item.Stage2Path), emptyString(item.KernelArgs), item.CreatedAt, item.UpdatedAt)
	return err
}

func (p *Postgres) GetImageByRef(ctx context.Context, ref string) (provisioning.Image, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, ref, name, architecture, os_family, artifact_ref, kernel_path, initrd_path, stage2_path, kernel_args, created_at, updated_at
		FROM images WHERE ref = $1
	`, ref)
	return scanImage(row)
}

func (p *Postgres) GetImage(ctx context.Context, id string) (provisioning.Image, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, ref, name, architecture, os_family, artifact_ref, kernel_path, initrd_path, stage2_path, kernel_args, created_at, updated_at
		FROM images WHERE id = $1
	`, id)
	return scanImage(row)
}

func (p *Postgres) ListImages(ctx context.Context) ([]provisioning.Image, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, ref, name, architecture, os_family, artifact_ref, kernel_path, initrd_path, stage2_path, kernel_args, created_at, updated_at
		FROM images ORDER BY ref
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []provisioning.Image{}
	for rows.Next() {
		item, err := scanImage(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) CreateProfile(ctx context.Context, item provisioning.Profile) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO profiles(id, ref, name, cloud_config_template, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, item.ID, item.Ref, item.Name, item.CloudConfigTemplate, item.CreatedAt, item.UpdatedAt)
	return err
}

func (p *Postgres) GetProfileByRef(ctx context.Context, ref string) (provisioning.Profile, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, ref, name, cloud_config_template, created_at, updated_at
		FROM profiles WHERE ref = $1
	`, ref)
	return scanProfile(row)
}

func (p *Postgres) GetProfile(ctx context.Context, id string) (provisioning.Profile, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, ref, name, cloud_config_template, created_at, updated_at
		FROM profiles WHERE id = $1
	`, id)
	return scanProfile(row)
}

func (p *Postgres) ListProfiles(ctx context.Context) ([]provisioning.Profile, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, ref, name, cloud_config_template, created_at, updated_at
		FROM profiles ORDER BY ref
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []provisioning.Profile{}
	for rows.Next() {
		item, err := scanProfile(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) CreateWorkflow(ctx context.Context, item workflow.Run) error {
	input, err := marshalJSON(item.Input)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		INSERT INTO workflows(id, machine_id, site_id, type, status, requested_by, assigned_agent_id, lease_expires_at, started_at, completed_at, result_summary, input, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`, item.ID, item.MachineID, item.SiteID, item.Type, item.Status, item.RequestedBy, emptyString(item.AssignedAgentID), item.LeaseExpiresAt, item.StartedAt, item.CompletedAt, emptyString(item.ResultSummary), jsonArg(input), item.CreatedAt, item.UpdatedAt)
	return err
}

func (p *Postgres) GetWorkflow(ctx context.Context, id string) (workflow.Run, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, machine_id, site_id, type, status, requested_by, assigned_agent_id, lease_expires_at, started_at, completed_at, result_summary, input, created_at, updated_at
		FROM workflows WHERE id = $1
	`, id)
	return scanWorkflow(row)
}

func (p *Postgres) UpdateWorkflow(ctx context.Context, item workflow.Run) error {
	input, err := marshalJSON(item.Input)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		UPDATE workflows
		SET machine_id = $2, site_id = $3, type = $4, status = $5, requested_by = $6, assigned_agent_id = $7,
		    lease_expires_at = $8, started_at = $9, completed_at = $10, result_summary = $11, input = $12, updated_at = $13
		WHERE id = $1
	`, item.ID, item.MachineID, item.SiteID, item.Type, item.Status, item.RequestedBy, emptyString(item.AssignedAgentID), item.LeaseExpiresAt, item.StartedAt, item.CompletedAt, emptyString(item.ResultSummary), jsonArg(input), item.UpdatedAt)
	return err
}

func (p *Postgres) ListWorkflows(ctx context.Context, machineID string) ([]workflow.Run, error) {
	query := `
		SELECT id, machine_id, site_id, type, status, requested_by, assigned_agent_id, lease_expires_at, started_at, completed_at, result_summary, input, created_at, updated_at
		FROM workflows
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

	items := []workflow.Run{}
	for rows.Next() {
		item, err := scanWorkflow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) AddWorkflowEvent(ctx context.Context, item workflow.Event) error {
	details, err := marshalJSON(item.Details)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		INSERT INTO workflow_events(id, workflow_id, status, message, details, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, item.ID, item.WorkflowID, item.Status, emptyString(item.Message), jsonArg(details), item.CreatedAt)
	return err
}

func (p *Postgres) ListWorkflowEvents(ctx context.Context, workflowID string) ([]workflow.Event, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, workflow_id, status, message, details, created_at
		FROM workflow_events
		WHERE workflow_id = $1
		ORDER BY created_at
	`, workflowID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []workflow.Event{}
	for rows.Next() {
		var item workflow.Event
		var details []byte
		if err := rows.Scan(&item.ID, &item.WorkflowID, &item.Status, &item.Message, &details, &item.CreatedAt); err != nil {
			return nil, err
		}
		if err := unmarshalJSON(details, &item.Details); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) CreateAuditEvent(ctx context.Context, item audit.Event) error {
	metadata, err := marshalJSON(item.Metadata)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		INSERT INTO audit_events(id, actor_type, actor_id, resource_type, resource_id, action, outcome, metadata, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, item.ID, item.ActorType, item.ActorID, item.ResourceType, item.ResourceID, item.Action, item.Outcome, jsonArg(metadata), item.Timestamp)
	return err
}

func (p *Postgres) ListAuditEvents(ctx context.Context) ([]audit.Event, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, actor_type, actor_id, resource_type, resource_id, action, outcome, metadata, created_at
		FROM audit_events ORDER BY created_at
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []audit.Event{}
	for rows.Next() {
		var item audit.Event
		var metadata []byte
		if err := rows.Scan(&item.ID, &item.ActorType, &item.ActorID, &item.ResourceType, &item.ResourceID, &item.Action, &item.Outcome, &metadata, &item.Timestamp); err != nil {
			return nil, err
		}
		if err := unmarshalJSON(metadata, &item.Metadata); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) AddOutbox(ctx context.Context, item OutboxMessage) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO outbox(id, subject, payload, created_at, published_at)
		VALUES ($1, $2, $3, $4, $5)
	`, item.ID, item.Subject, jsonArg(item.Payload), item.CreatedAt, item.PublishedAt)
	return err
}

func (p *Postgres) PendingOutbox(ctx context.Context) ([]OutboxMessage, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, subject, payload, created_at, published_at
		FROM outbox WHERE published_at IS NULL ORDER BY created_at
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []OutboxMessage{}
	for rows.Next() {
		item, err := scanOutbox(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items, rows.Err()
}

func (p *Postgres) MarkOutboxPublished(ctx context.Context, id string, at time.Time) error {
	_, err := p.pool.Exec(ctx, `UPDATE outbox SET published_at = $2 WHERE id = $1`, id, at)
	return err
}

type scanner interface {
	Scan(dest ...any) error
}

func scanSite(row scanner) (site.Site, error) {
	var item site.Site
	var labels []byte
	err := row.Scan(&item.ID, &item.Name, &item.Slug, &item.Status, &labels, &item.AgentCount, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return site.Site{}, err
	}
	if err := unmarshalJSON(labels, &item.Labels); err != nil {
		return site.Site{}, err
	}
	return item, nil
}

func scanAgent(row scanner) (site.Agent, error) {
	var item site.Agent
	var capabilities []byte
	var heartbeat pgtype.Timestamptz
	err := row.Scan(&item.ID, &item.SiteID, &item.SiteSlug, &item.AgentName, &item.Version, &item.Subject, &item.Status, &capabilities, &heartbeat, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return site.Agent{}, err
	}
	if err := unmarshalJSON(capabilities, &item.Capabilities); err != nil {
		return site.Agent{}, err
	}
	if heartbeat.Valid {
		item.LastHeartbeatAt = heartbeat.Time
	}
	return item, nil
}

func scanMachine(row scanner) (machine.Machine, error) {
	var item machine.Machine
	var labels, interfaces, disks []byte
	var bmcJSON []byte
	err := row.Scan(
		&item.ID, &item.SiteID, &item.Hostname, &item.SerialNumber, &item.AssetTag, &item.Architecture,
		&item.LifecycleState, &item.PowerState, &labels, &interfaces, &disks, &bmcJSON, &item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		return machine.Machine{}, err
	}
	if err := unmarshalJSON(labels, &item.Labels); err != nil {
		return machine.Machine{}, err
	}
	if err := unmarshalJSON(interfaces, &item.Interfaces); err != nil {
		return machine.Machine{}, err
	}
	if err := unmarshalJSON(disks, &item.Disks); err != nil {
		return machine.Machine{}, err
	}
	if len(bmcJSON) > 0 && string(bmcJSON) != "null" {
		var bmc machine.BMC
		if err := unmarshalJSON(bmcJSON, &bmc); err != nil {
			return machine.Machine{}, err
		}
		item.BMC = &bmc
	}
	return item, nil
}

func scanDiscovery(row scanner) (discovery.Record, error) {
	var item discovery.Record
	var interfaces, disks []byte
	var hostname *string
	var serialNumber *string
	var acceptedMachineID *string
	err := row.Scan(&item.ID, &item.SiteID, &item.AgentID, &item.Source, &hostname, &serialNumber, &item.Architecture, &interfaces, &disks, &item.Status, &acceptedMachineID, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return discovery.Record{}, err
	}
	if hostname != nil {
		item.Hostname = *hostname
	}
	if serialNumber != nil {
		item.SerialNumber = *serialNumber
	}
	if acceptedMachineID != nil {
		item.AcceptedMachineID = *acceptedMachineID
	}
	if err := unmarshalJSON(interfaces, &item.Interfaces); err != nil {
		return discovery.Record{}, err
	}
	if err := unmarshalJSON(disks, &item.Disks); err != nil {
		return discovery.Record{}, err
	}
	return item, nil
}

func scanArtifact(row scanner) (provisioning.Artifact, error) {
	var item provisioning.Artifact
	var bucket *string
	var prefix *string
	var upstream []byte
	if err := row.Scan(&item.ID, &item.Ref, &item.Name, &item.Backend, &item.BaseURL, &bucket, &prefix, &upstream, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return provisioning.Artifact{}, err
	}
	if bucket != nil {
		item.Bucket = *bucket
	}
	if prefix != nil {
		item.Prefix = *prefix
	}
	if len(upstream) > 0 {
		var parsed provisioning.UpstreamSpec
		if err := unmarshalJSON(upstream, &parsed); err != nil {
			return provisioning.Artifact{}, err
		}
		item.Upstream = &parsed
	}
	return item, nil
}

func scanImage(row scanner) (provisioning.Image, error) {
	var item provisioning.Image
	var osFamily *string
	var stage2Path *string
	var kernelArgs *string
	if err := row.Scan(&item.ID, &item.Ref, &item.Name, &item.Architecture, &osFamily, &item.ArtifactRef, &item.KernelPath, &item.InitrdPath, &stage2Path, &kernelArgs, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return provisioning.Image{}, err
	}
	if osFamily != nil {
		item.OSFamily = provisioning.OSFamily(*osFamily)
	}
	if stage2Path != nil {
		item.Stage2Path = *stage2Path
	}
	if kernelArgs != nil {
		item.KernelArgs = *kernelArgs
	}
	return item, nil
}

func scanProfile(row scanner) (provisioning.Profile, error) {
	var item provisioning.Profile
	if err := row.Scan(&item.ID, &item.Ref, &item.Name, &item.CloudConfigTemplate, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return provisioning.Profile{}, err
	}
	return item, nil
}

func scanWorkflow(row scanner) (workflow.Run, error) {
	var item workflow.Run
	var input []byte
	var leaseExpiresAt, startedAt, completedAt pgtype.Timestamptz
	var assignedAgentID *string
	var resultSummary *string
	err := row.Scan(&item.ID, &item.MachineID, &item.SiteID, &item.Type, &item.Status, &item.RequestedBy, &assignedAgentID, &leaseExpiresAt, &startedAt, &completedAt, &resultSummary, &input, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return workflow.Run{}, err
	}
	if err := unmarshalJSON(input, &item.Input); err != nil {
		return workflow.Run{}, err
	}
	if assignedAgentID != nil {
		item.AssignedAgentID = *assignedAgentID
	}
	if leaseExpiresAt.Valid {
		item.LeaseExpiresAt = &leaseExpiresAt.Time
	}
	if startedAt.Valid {
		item.StartedAt = &startedAt.Time
	}
	if completedAt.Valid {
		item.CompletedAt = &completedAt.Time
	}
	if resultSummary != nil {
		item.ResultSummary = *resultSummary
	}
	return item, nil
}

func scanOutbox(row scanner) (OutboxMessage, error) {
	var item OutboxMessage
	var publishedAt pgtype.Timestamptz
	if err := row.Scan(&item.ID, &item.Subject, &item.Payload, &item.CreatedAt, &publishedAt); err != nil {
		return OutboxMessage{}, err
	}
	if publishedAt.Valid {
		item.PublishedAt = &publishedAt.Time
	}
	return item, nil
}

func marshalJSON(value any) ([]byte, error) {
	return json.Marshal(value)
}

func unmarshalJSON(payload []byte, target any) error {
	if len(payload) == 0 {
		return nil
	}
	return json.Unmarshal(payload, target)
}

func nilTime(value time.Time) any {
	if value.IsZero() {
		return nil
	}
	return value
}

func emptyString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func nullableJSON(source any, payload []byte) any {
	if source == nil {
		return nil
	}
	return jsonArg(payload)
}

func jsonArg(payload []byte) any {
	return string(payload)
}
