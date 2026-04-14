package dns

import (
	"context"
	"fmt"

	"github.com/opencenter/openCenter-sprout/internal/providers/health"
	"github.com/opencenter/openCenter-sprout/internal/providers/reservation"
)

type Builtin struct {
	registry *reservation.Registry
	report   health.Report
}

func NewBuiltin(bindAddr string, registry *reservation.Registry) *Builtin {
	report := health.Report{Name: "dns", Mode: "builtin", Status: health.StatusHealthy}
	if bindAddr == "" {
		report.Status = health.StatusNotConfigured
		report.Message = "SPROUT_DNS_BIND_ADDR is not set"
	}
	if registry == nil {
		registry = reservation.NewRegistry()
	}
	return &Builtin{registry: registry, report: report}
}

func (b *Builtin) EnsureRecord(_ context.Context, record Record) error {
	if b.report.Status != health.StatusHealthy {
		return fmt.Errorf("builtin dns provider is %s", b.report.Status)
	}
	b.registry.Upsert(reservation.Reservation{
		SiteID:     record.SiteID,
		MachineID:  record.MachineID,
		NetworkID:  "",
		Zone:       record.Zone,
		Hostname:   record.Hostname,
		Address:    record.Address,
		MACAddress: "",
	})
	return nil
}

func (b *Builtin) DeleteRecord(_ context.Context, zone, hostname string) error {
	if b.report.Status != health.StatusHealthy && b.report.Status != health.StatusNotConfigured {
		return fmt.Errorf("builtin dns provider is %s", b.report.Status)
	}
	b.registry.DeleteByName(zone, hostname)
	return nil
}

func (b *Builtin) Health() health.Report {
	return b.report
}

func (b *Builtin) LookupName(zone, hostname string) (reservation.Reservation, bool) {
	return b.registry.FindByName(zone, hostname)
}

func (b *Builtin) LookupAddress(address string) (reservation.Reservation, bool) {
	return b.registry.FindByAddress(address)
}
