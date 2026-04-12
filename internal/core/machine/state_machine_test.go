package machine

import "testing"

func TestCanTransitionAllowsCommissioningAndProvisioning(t *testing.T) {
	if !CanTransition(StateDiscovered, StateCommissioning) {
		t.Fatalf("expected discovered -> commissioning to be allowed")
	}
	if !CanTransition(StateReady, StateProvisioning) {
		t.Fatalf("expected ready -> provisioning to be allowed")
	}
	if !CanTransition(StateProvisioning, StateProvisioned) {
		t.Fatalf("expected provisioning -> provisioned to be allowed")
	}
}

func TestTransitionRejectsInvalidMove(t *testing.T) {
	if err := Transition(StateProvisioned, StateCommissioning); err == nil {
		t.Fatalf("expected provisioned -> commissioning to be rejected")
	}
}
