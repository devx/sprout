package store

import (
	"context"

	corenetwork "github.com/opencenter/openCenter-sprout/internal/core/network"
)

func (p *Postgres) CreateNetwork(ctx context.Context, item corenetwork.Network) error {
	dns, err := marshalJSON(item.DNS)
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, `
		INSERT INTO networks(id, site_id, name, cidr, gateway, dns, range_start, range_end, vlan_id, purpose, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, item.ID, item.SiteID, item.Name, item.CIDR, item.Gateway, jsonArg(dns), item.RangeStart, item.RangeEnd, item.VLANID, item.Purpose, item.CreatedAt, item.UpdatedAt)
	return err
}

func (p *Postgres) GetNetwork(ctx context.Context, id string) (corenetwork.Network, error) {
	row := p.pool.QueryRow(ctx, `
		SELECT id, site_id, name, cidr, gateway, dns, range_start, range_end, vlan_id, purpose, created_at, updated_at
		FROM networks WHERE id = $1
	`, id)
	return scanNetwork(row)
}

func (p *Postgres) ListNetworks(ctx context.Context, siteID string) ([]corenetwork.Network, error) {
	query := `
		SELECT id, site_id, name, cidr, gateway, dns, range_start, range_end, vlan_id, purpose, created_at, updated_at
		FROM networks
	`
	args := []any{}
	if siteID != "" {
		query += ` WHERE site_id = $1`
		args = append(args, siteID)
	}
	query += ` ORDER BY name`
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []corenetwork.Network{}
	for rows.Next() {
		item, err := scanNetwork(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanNetwork(row scanner) (corenetwork.Network, error) {
	var item corenetwork.Network
	var dns []byte
	if err := row.Scan(&item.ID, &item.SiteID, &item.Name, &item.CIDR, &item.Gateway, &dns, &item.RangeStart, &item.RangeEnd, &item.VLANID, &item.Purpose, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return corenetwork.Network{}, err
	}
	if err := unmarshalJSON(dns, &item.DNS); err != nil {
		return corenetwork.Network{}, err
	}
	return item, nil
}
