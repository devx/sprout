package bmc

import (
	"context"
	"fmt"

	"github.com/opencenter/openCenter-sprout/internal/core/machine"
)

type CommandRunner interface {
	Run(ctx context.Context, name string, args ...string) error
}

type IPMIClient struct {
	resolver CredentialResolver
	runner   CommandRunner
}

func NewIPMIClient(resolver CredentialResolver, runner CommandRunner) *IPMIClient {
	return &IPMIClient{
		resolver: resolver,
		runner:   runner,
	}
}

func (c *IPMIClient) PowerOn(ctx context.Context, endpoint Endpoint) error {
	return c.powerCommand(ctx, endpoint, "on")
}

func (c *IPMIClient) PowerOff(ctx context.Context, endpoint Endpoint) error {
	return c.powerCommand(ctx, endpoint, "off")
}

func (c *IPMIClient) PowerCycle(ctx context.Context, endpoint Endpoint) error {
	return c.powerCommand(ctx, endpoint, "cycle")
}

func (c *IPMIClient) SetBootSource(ctx context.Context, endpoint Endpoint, source machine.BootSource) error {
	device, err := ipmiBootDevice(source)
	if err != nil {
		return err
	}
	return c.run(ctx, endpoint, "chassis", "bootdev", device, "options=efiboot")
}

func (c *IPMIClient) AttachVirtualMedia(context.Context, Endpoint, string) error {
	return fmt.Errorf("ipmi does not support virtual media")
}

func (c *IPMIClient) DetachVirtualMedia(context.Context, Endpoint) error {
	return fmt.Errorf("ipmi does not support virtual media")
}

func (c *IPMIClient) powerCommand(ctx context.Context, endpoint Endpoint, state string) error {
	return c.run(ctx, endpoint, "chassis", "power", state)
}

func (c *IPMIClient) run(ctx context.Context, endpoint Endpoint, args ...string) error {
	if c.runner == nil {
		return fmt.Errorf("ipmi runner is not configured")
	}
	creds, err := c.resolver.Resolve(ctx, endpoint.CredentialRef)
	if err != nil {
		return fmt.Errorf("resolve credentials: %w", err)
	}
	base := []string{
		"-I", "lanplus",
		"-H", endpoint.Address,
		"-U", creds.Username,
		"-P", creds.Password,
	}
	base = append(base, args...)
	if err := c.runner.Run(ctx, "ipmitool", base...); err != nil {
		return fmt.Errorf("run ipmitool: %w", err)
	}
	return nil
}

func ipmiBootDevice(source machine.BootSource) (string, error) {
	switch source {
	case machine.BootSourceDisk:
		return "disk", nil
	case machine.BootSourcePXE:
		return "pxe", nil
	case machine.BootSourceVirtualMedia:
		return "cdrom", nil
	default:
		return "", fmt.Errorf("unsupported boot source %q", source)
	}
}
