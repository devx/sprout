package dhcp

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

func NewBuiltin(bindInterface, bindAddr string, registry *reservation.Registry) *Builtin {
	report := health.Report{Name: "dhcp", Mode: "builtin", Status: health.StatusHealthy}
	switch {
	case bindInterface == "" && bindAddr == "":
		report.Status = health.StatusNotConfigured
		report.Message = "SPROUT_DHCP_BIND_INTERFACE and SPROUT_DHCP_BIND_ADDR are not set"
	case bindInterface == "" || bindAddr == "":
		report.Status = health.StatusUnhealthy
		report.Message = "both SPROUT_DHCP_BIND_INTERFACE and SPROUT_DHCP_BIND_ADDR are required"
	}
	if registry == nil {
		registry = reservation.NewRegistry()
	}
	return &Builtin{registry: registry, report: report}
}

func (b *Builtin) EnsureLease(_ context.Context, lease Lease) error {
	if b.report.Status != health.StatusHealthy {
		return fmt.Errorf("builtin dhcp provider is %s", b.report.Status)
	}
	existing, ok := b.registry.Get(lease.SiteID, lease.MachineID)
	if ok {
		existing.NetworkID = lease.NetworkID
		existing.Hostname = lease.Hostname
		existing.Address = lease.IPAddress
		existing.MACAddress = lease.MACAddress
		b.registry.Upsert(existing)
		return nil
	}
	b.registry.Upsert(reservation.Reservation{
		SiteID:     lease.SiteID,
		MachineID:  lease.MachineID,
		NetworkID:  lease.NetworkID,
		Hostname:   lease.Hostname,
		Address:    lease.IPAddress,
		MACAddress: lease.MACAddress,
	})
	return nil
}

func (b *Builtin) ReleaseLease(_ context.Context, siteID, machineID string) error {
	if b.report.Status == health.StatusUnhealthy {
		return fmt.Errorf("builtin dhcp provider is %s", b.report.Status)
	}
	b.registry.Delete(siteID, machineID)
	return nil
}

func (b *Builtin) Health() health.Report {
	return b.report
}

func (b *Builtin) Lease(siteID, machineID string) (reservation.Reservation, bool) {
	return b.registry.Get(siteID, machineID)
}
