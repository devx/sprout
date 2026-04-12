package messaging

import "testing"

func TestEncodeAndDecodeEnvelope(t *testing.T) {
	payload, err := EncodeEnvelope(NewEnvelope("workflow.assignment", EnvelopeMetadata{
		CorrelationID:  "workflow-1",
		IdempotencyKey: "outbox-1",
		SiteID:         "site-1",
		AgentID:        "agent-1",
	}, Assignment{
		WorkflowID: "workflow-1",
		MachineID:  "machine-1",
		SiteID:     "site-1",
	}))
	if err != nil {
		t.Fatalf("encode envelope: %v", err)
	}

	envelope, err := DecodeEnvelope[Assignment](payload)
	if err != nil {
		t.Fatalf("decode envelope: %v", err)
	}

	if envelope.Metadata.SchemaVersion != CurrentSchemaVersion {
		t.Fatalf("expected schema version %q, got %q", CurrentSchemaVersion, envelope.Metadata.SchemaVersion)
	}
	if envelope.Metadata.Kind != "workflow.assignment" {
		t.Fatalf("expected kind workflow.assignment, got %q", envelope.Metadata.Kind)
	}
	if envelope.Metadata.CorrelationID != "workflow-1" {
		t.Fatalf("expected correlation id workflow-1, got %q", envelope.Metadata.CorrelationID)
	}
	if envelope.Metadata.IdempotencyKey != "outbox-1" {
		t.Fatalf("expected idempotency key outbox-1, got %q", envelope.Metadata.IdempotencyKey)
	}
	if envelope.Metadata.SiteID != "site-1" {
		t.Fatalf("expected site id site-1, got %q", envelope.Metadata.SiteID)
	}
	if envelope.Metadata.AgentID != "agent-1" {
		t.Fatalf("expected agent id agent-1, got %q", envelope.Metadata.AgentID)
	}
	if envelope.Payload.WorkflowID != "workflow-1" {
		t.Fatalf("expected workflow id workflow-1, got %q", envelope.Payload.WorkflowID)
	}
}
