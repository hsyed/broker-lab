package model

import "time"

// ProviderOutcome describes the result of a synthetic provider RPC.
type ProviderOutcome string

const (
	OutcomeAccepted         ProviderOutcome = "accepted"
	OutcomeTimeout          ProviderOutcome = "timeout"
	OutcomeProvider5xx      ProviderOutcome = "provider_5xx"
	OutcomeRateLimited      ProviderOutcome = "rate_limited"
	OutcomeInvalidRecipient ProviderOutcome = "invalid_recipient"
	OutcomeTransientNetwork ProviderOutcome = "transient_network_error"
)

// SendSMSCommand is an async best-effort request to send an SMS.
//
// The command represents cheap bulk traffic: accepted work, not a promise that
// the provider has already delivered the message.
type SendSMSCommand struct {
	// Id identifies this send command and is stable across retries.
	Id string `json:"id"`
	// TenantId identifies the client tenant.
	TenantId string `json:"tenant_id"`
	// Recipient is the synthetic destination phone number.
	Recipient string `json:"recipient"`
	// Sender is the synthetic sender id or originating address.
	Sender string `json:"sender"`
	// Body is the synthetic SMS content.
	Body string `json:"body"`
	// RequestedAt records when the client-side command was created.
	RequestedAt time.Time `json:"requested_at"`
}

// SMSCommandProcessedEvent is written to Redpanda for billing after SMSBackend finishes provider processing.
//
// This is the billing-facing "we did the work" (or tried to) event. It does
// not imply a perfect end-user delivery guarantee; the product is async bulk
// SMS with a measurable client SLA. The ProviderOutcome field lets billing
// distinguish successful delivery from provider errors, invalid recipients,
// and other outcomes.
type SMSCommandProcessedEvent struct {
	// CommandId links this processed event to the original SendSMSCommand.
	CommandId string `json:"command_id"`
	// TenantId identifies the client tenant and is used as the Redpanda partition key.
	TenantId string `json:"tenant_id"`
	// ProviderId identifies the upstream provider used by SMSBackend.
	ProviderId string `json:"provider"`
	// ProviderMessageID is the upstream provider's message id for accepted sends.
	ProviderMessageID string `json:"provider_message_id"`
	// ProviderDurationMS is how long the provider call took in milliseconds.
	ProviderDurationMS int64 `json:"provider_duration_ms"`
	// ProviderOutcome records the provider processing result.
	ProviderOutcome ProviderOutcome `json:"provider_outcome"`
	// RequestedAt is copied from the original command so processors can calculate client-facing latency.
	RequestedAt time.Time `json:"request_at"`
	// ProcessedAt records when SMSBackend finished processing the command.
	ProcessedAt time.Time `json:"processed_at"`
}

// SMSProviderEvent is written to Redpanda for SLA analysis with upstream/provider systems.
//
// This stream is about the provider interaction: latency, outcome, and failure
// shape. A later SLA processor can compare this against client commitments.
type SMSProviderEvent struct {
	// CommandId links the provider event to the original SendSMSCommand.
	CommandId string `json:"command_id"`
	// ProviderId identifies the upstream provider used by SMSBackend.
	ProviderId string `json:"provider"`
	// ProviderMessageId is the upstream provider's message id when one exists.
	ProviderMessageId string `json:"provider_message_id"`
	// ProviderDurationMS is how long the provider interaction took in milliseconds.
	ProviderDurationMS int64 `json:"provider_duration_ms"`
	// ProviderOutcome records the provider processing result.
	ProviderOutcome ProviderOutcome `json:"provider_outcome"`
	// Message is human-readable provider detail for logs and inspection, not metric labels.
	Message string `json:"error_message"`
}
