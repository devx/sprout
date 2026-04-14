package store

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	corenetwork "github.com/opencenter/openCenter-sprout/internal/core/network"
)

func (p *Postgres) CreateIPAllocation(ctx context.Context, item corenetwork.IPAllocation) error {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO ip_allocations(id, network_id, machine_id, ip_address, mac_address, hostname, allocated_at, released_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, item.ID, item.NetworkID, item.MachineID, item.IPAddress, item.MACAddress, item.Hostname, item.AllocatedAt, nullableTime(item.ReleasedAt))
	return err
}

func (p *Postgres) UpdateIPAllocation(ctx context.Context, item corenetwork.IPAllocation) error {
	_, err := p.pool.Exec(ctx, `
		UPDATE ip_allocations
		SET network_id = $2, machine_id = $3, ip_address = $4, mac_address = $5, hostname = $6, allocated_at = $7, released_at = $8
		WHERE id = $1
	`, item.ID, item.NetworkID, item.MachineID, item.IPAddress, item.MACAddress, item.Hostname, item.AllocatedAt, nullableTime(item.ReleasedAt))
	return err
}

func (p *Postgres) FindActiveIPAllocation(ctx context.Context, networkID, machineID string) (corenetwork.IPAllocation, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, network_id, machine_id, ip_address, mac_address, hostname, allocated_at, released_at
		FROM ip_allocations
		WHERE network_id = $1 AND machine_id = $2 AND released_at IS NULL
		ORDER BY allocated_at DESC
		LIMIT 1
	`, networkID, machineID)
	return scanIPAllocation(row)
}

func (p *Postgres) ListIPAllocations(ctx context.Context, networkID, machineID string) ([]corenetwork.IPAllocation, error) {
	query := `
		SELECT id, network_id, machine_id, ip_address, mac_address, hostname, allocated_at, released_at
		FROM ip_allocations
		WHERE 1=1
	`
	args := []any{}
	if networkID != "" {
		args = append(args, networkID)
		query += ` AND network_id = $` + argIndex(len(args))
	}
	if machineID != "" {
		args = append(args, machineID)
		query += ` AND machine_id = $` + argIndex(len(args))
	}
	query += ` ORDER BY allocated_at`
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []corenetwork.IPAllocation{}
	for rows.Next() {
		item, err := scanIPAllocation(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanIPAllocation(row scanner) (corenetwork.IPAllocation, error) {
	var item corenetwork.IPAllocation
	var releasedAt pgtype.Timestamptz
	if err := row.Scan(&item.ID, &item.NetworkID, &item.MachineID, &item.IPAddress, &item.MACAddress, &item.Hostname, &item.AllocatedAt, &releasedAt); err != nil {
		return corenetwork.IPAllocation{}, err
	}
	if releasedAt.Valid {
		item.ReleasedAt = &releasedAt.Time
	}
	return item, nil
}

func argIndex(value int) string {
	return strconv.Itoa(value)
}
