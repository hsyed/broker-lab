// Package runtime provides live simulation helpers for broker-lab actors.
//
// The simulator models synthetic provider RPC outcomes using weighted random
// selection and uniform latency sampling — no external dependency needed.
package runtime

import (
	"math/rand/v2"
	"time"

	"broker-lab/cmd/broker-lab/model"
)

// ProviderSimulatorConfig controls the synthetic provider RPC behaviour.
//
// All rates are probabilities in [0.0, 1.0]. The failure classes are tried in
// order; if none hit, the outcome is accepted.
type ProviderSimulatorConfig struct {
	MinLatency  time.Duration // fastest possible provider call
	MaxLatency  time.Duration // slowest possible provider call (before timeout)
	FailureRate float64       // probability of any non-accepted outcome
	TimeoutRate float64       // fraction of failures that are timeouts
	Provider5xx float64       // fraction of failures that are server errors
	RateLimited float64       // fraction of failures that are rate-limited
	InvalidRcpt float64       // fraction of failures that are invalid recipient
}

// DefaultProviderSimulatorConfig returns sensible defaults for the lab.
func DefaultProviderSimulatorConfig() ProviderSimulatorConfig {
	return ProviderSimulatorConfig{
		MinLatency:  50 * time.Millisecond,
		MaxLatency:  2500 * time.Millisecond,
		FailureRate: 0.05,
		TimeoutRate: 0.20,
		Provider5xx: 0.30,
		RateLimited: 0.20,
		InvalidRcpt: 0.15,
	}
}

// SimulateProviderRPC samples an outcome and duration from the configured
// distributions.
func (cfg ProviderSimulatorConfig) SimulateProviderRPC() (model.ProviderOutcome, time.Duration) {
	latency := cfg.sampleLatency()

	// Short-circuit timeouts at the latency cap — if the call would have taken
	// longer than our patience threshold, treat it as a timeout regardless.
	// This keeps the model honest: a timeout is not just a random label but
	// is correlated with high observed latency.
	if latency > cfg.MaxLatency {
		return model.OutcomeTimeout, cfg.MaxLatency
	}

	if rand.Float64() < cfg.FailureRate {
		return cfg.sampleFailure(), latency
	}

	return model.OutcomeAccepted, latency
}

// sampleLatency draws a uniform duration between MinLatency and MaxLatency.
func (cfg ProviderSimulatorConfig) sampleLatency() time.Duration {
	delta := cfg.MaxLatency - cfg.MinLatency
	if delta <= 0 {
		return cfg.MinLatency
	}
	return cfg.MinLatency + time.Duration(rand.Int64N(int64(delta+1)))
}

// sampleFailure picks a failure class according to the configured weights.
func (cfg ProviderSimulatorConfig) sampleFailure() model.ProviderOutcome {
	// Build a CDF over failure sub-classes.
	type slot struct {
		rate    float64
		outcome model.ProviderOutcome
	}
	slots := []slot{
		{cfg.TimeoutRate, model.OutcomeTimeout},
		{cfg.Provider5xx, model.OutcomeProvider5xx},
		{cfg.RateLimited, model.OutcomeRateLimited},
		{cfg.InvalidRcpt, model.OutcomeInvalidRecipient},
	}

	// Anything left over that isn't explicitly weighted maps to transient network error.
	used := cfg.TimeoutRate + cfg.Provider5xx + cfg.RateLimited + cfg.InvalidRcpt
	residual := 1.0 - used
	if residual > 0 {
		slots = append(slots, slot{residual, model.OutcomeTransientNetwork})
	}

	r := rand.Float64()
	var cum float64
	for _, s := range slots {
		cum += s.rate
		if r < cum {
			return s.outcome
		}
	}
	return model.OutcomeTransientNetwork
}
