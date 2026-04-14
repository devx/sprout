package hwtest

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	corehwtest "github.com/opencenter/openCenter-sprout/internal/core/hwtest"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/providers/health"
)

type taskRunner interface {
	Run(ctx context.Context, command string) (string, error)
}

type Builtin struct {
	runner taskRunner
}

func NewBuiltin(runner taskRunner) *Builtin {
	return &Builtin{runner: runner}
}

func (b *Builtin) RunSuite(ctx context.Context, req Request) (corehwtest.Result, error) {
	if b.runner == nil {
		return corehwtest.Result{}, fmt.Errorf("builtin hwtest provider requires a task runner")
	}

	result := corehwtest.Result{CollectedAt: time.Now().UTC()}
	requiredFailed := false

	cpuCheck, _ := b.runCheck(ctx, "cpu-inventory", "uname -m", true)
	memoryCheck, _ := b.runCheck(ctx, "memory-inventory", "free -m", true)
	diskCheck, diskOutput := b.runCheck(ctx, "disk-inventory", "lsblk -J -b", true)
	nicCheck, nicOutput := b.runCheck(ctx, "nic-inventory", "ip -j link", true)
	stressCheck, _ := b.runCheck(ctx, "stress", "stress-ng --version", false)
	smartCheck, _ := b.runCheck(ctx, "smart", "smartctl --version", false)

	result.Checks = append(result.Checks, cpuCheck, memoryCheck, diskCheck, nicCheck, stressCheck, smartCheck)
	for _, check := range result.Checks {
		if check.Required && check.Status == corehwtest.StatusFailed {
			requiredFailed = true
		}
	}

	if diskCheck.Status == corehwtest.StatusPassed {
		disks, err := parseDisks(diskOutput)
		if err != nil {
			requiredFailed = true
			result.Checks[2] = corehwtest.Check{Name: "disk-inventory", Status: corehwtest.StatusFailed, Required: true, Summary: err.Error()}
		} else {
			result.Disks = disks
		}
	}
	if nicCheck.Status == corehwtest.StatusPassed {
		interfaces, err := parseInterfaces(nicOutput)
		if err != nil {
			requiredFailed = true
			result.Checks[3] = corehwtest.Check{Name: "nic-inventory", Status: corehwtest.StatusFailed, Required: true, Summary: err.Error()}
		} else {
			result.Interfaces = interfaces
		}
	}

	if requiredFailed {
		result.Status = corehwtest.StatusFailed
		result.Summary = "hardware test suite failed"
		return result, nil
	}
	result.Status = corehwtest.StatusPassed
	result.Summary = "hardware test suite passed"
	if len(result.Interfaces) == 0 {
		result.Interfaces = append([]machine.Interface(nil), req.Machine.Interfaces...)
	}
	if len(result.Disks) == 0 {
		result.Disks = append([]machine.Disk(nil), req.Machine.Disks...)
	}
	return result, nil
}

func (b *Builtin) Health() health.Report {
	report := health.Report{Name: "hwtest", Mode: "builtin", Status: health.StatusHealthy}
	if b.runner == nil {
		report.Status = health.StatusUnhealthy
		report.Message = "builtin hwtest provider requires a task runner"
	}
	return report
}

func (b *Builtin) runCheck(ctx context.Context, name, command string, required bool) (corehwtest.Check, string) {
	output, err := b.runner.Run(ctx, command)
	if err == nil {
		return corehwtest.Check{Name: name, Status: corehwtest.StatusPassed, Required: required, Summary: strings.TrimSpace(output)}, output
	}
	status := corehwtest.StatusFailed
	if !required && strings.Contains(strings.ToLower(err.Error()), "not found") {
		status = corehwtest.StatusSkipped
	}
	return corehwtest.Check{Name: name, Status: status, Required: required, Summary: strings.TrimSpace(err.Error())}, output
}

func parseDisks(payload string) ([]machine.Disk, error) {
	var decoded struct {
		Blockdevices []struct {
			Name   string `json:"name"`
			Size   string `json:"size"`
			Model  string `json:"model"`
			Serial string `json:"serial"`
			Type   string `json:"type"`
		} `json:"blockdevices"`
	}
	if err := json.Unmarshal([]byte(payload), &decoded); err != nil {
		return nil, err
	}
	out := make([]machine.Disk, 0, len(decoded.Blockdevices))
	for _, item := range decoded.Blockdevices {
		if item.Type != "disk" {
			continue
		}
		size, _ := strconv.ParseInt(strings.TrimSpace(item.Size), 10, 64)
		out = append(out, machine.Disk{
			ID:            item.Name,
			Name:          item.Name,
			SizeBytes:     size,
			Model:         strings.TrimSpace(item.Model),
			SerialNumber:  strings.TrimSpace(item.Serial),
			BootCandidate: len(out) == 0,
		})
	}
	return out, nil
}

func parseInterfaces(payload string) ([]machine.Interface, error) {
	var decoded []struct {
		IfName    string `json:"ifname"`
		Address   string `json:"address"`
		OperState string `json:"operstate"`
	}
	if err := json.Unmarshal([]byte(payload), &decoded); err != nil {
		return nil, err
	}
	out := make([]machine.Interface, 0, len(decoded))
	for _, item := range decoded {
		if item.IfName == "lo" {
			continue
		}
		out = append(out, machine.Interface{
			ID:         item.IfName,
			Name:       item.IfName,
			MACAddress: strings.TrimSpace(item.Address),
			PXEEnabled: len(out) == 0,
		})
	}
	return out, nil
}
