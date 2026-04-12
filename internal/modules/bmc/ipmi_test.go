package bmc

import (
	"context"
	"testing"

	"github.com/opencenter/openCenter-sprout/internal/core/machine"
)

func TestIPMISetBootSourceInvokesIPMITool(t *testing.T) {
	runner := &recordingRunner{}
	client := NewIPMIClient(staticResolver{
		creds: Credentials{
			Username: "admin",
			Password: "secret",
		},
	}, runner)

	if err := client.SetBootSource(context.Background(), Endpoint{
		Address:       "10.0.0.15",
		CredentialRef: "lab-bmc",
	}, machine.BootSourcePXE); err != nil {
		t.Fatalf("set boot source: %v", err)
	}

	if runner.name != "ipmitool" {
		t.Fatalf("expected ipmitool invocation, got %q", runner.name)
	}
	if len(runner.args) < 11 {
		t.Fatalf("expected populated ipmitool args, got %v", runner.args)
	}
	if runner.args[len(runner.args)-3] != "bootdev" || runner.args[len(runner.args)-2] != "pxe" {
		t.Fatalf("unexpected bootdev args %v", runner.args)
	}
}

type recordingRunner struct {
	name string
	args []string
}

func (r *recordingRunner) Run(_ context.Context, name string, args ...string) error {
	r.name = name
	r.args = append([]string(nil), args...)
	return nil
}
