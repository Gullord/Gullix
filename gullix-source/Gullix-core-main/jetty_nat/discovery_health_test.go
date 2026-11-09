package JettyNat

import (
	"testing"
	"time"
)

func TestDiscoveryStabilityPenalizesFailuresAndJitter(t *testing.T) {
	var stable, flaky, jitter discoveryHealth
	for i := 0; i < 20; i++ {
		stable.record(80*time.Millisecond, true)
		flaky.record(10*time.Millisecond, i%3 != 0)
		sample := 10 * time.Millisecond
		if i%2 == 0 {
			sample = 300 * time.Millisecond
		}
		jitter.record(sample, true)
	}
	if stable.score() >= flaky.score() || stable.score() >= jitter.score() {
		t.Fatal("stable route must beat fast unreliable or jittery routes")
	}
	old := flaky.score()
	for i := 0; i < 20; i++ {
		flaky.record(10*time.Millisecond, true)
	}
	if flaky.score() >= old || flaky.score() >= stable.score() {
		t.Fatal("recovered route must eventually regain preference")
	}
}
