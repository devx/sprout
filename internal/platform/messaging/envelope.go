package messaging

import "encoding/json"

const CurrentSchemaVersion = "v1alpha1"

type EnvelopeMetadata struct {
	SchemaVersion  string `json:"schemaVersion"`
	Kind           string `json:"kind"`
	CorrelationID  string `json:"correlationId"`
	IdempotencyKey string `json:"idempotencyKey"`
	SiteID         string `json:"siteId"`
	AgentID        string `json:"agentId,omitempty"`
}

type Envelope[T any] struct {
	Metadata EnvelopeMetadata `json:"metadata"`
	Payload  T                `json:"payload"`
}

func NewEnvelope[T any](kind string, metadata EnvelopeMetadata, payload T) Envelope[T] {
	metadata.Kind = kind
	if metadata.SchemaVersion == "" {
		metadata.SchemaVersion = CurrentSchemaVersion
	}
	return Envelope[T]{
		Metadata: metadata,
		Payload:  payload,
	}
}

func EncodeEnvelope[T any](envelope Envelope[T]) ([]byte, error) {
	return json.Marshal(envelope)
}

func DecodeEnvelope[T any](payload []byte) (Envelope[T], error) {
	var envelope Envelope[T]
	err := json.Unmarshal(payload, &envelope)
	return envelope, err
}
