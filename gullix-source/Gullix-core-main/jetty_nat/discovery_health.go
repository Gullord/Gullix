package JettyNat

import "time"

// Called with info.mu held; observations are real authenticated discovery RPCs.
type discoveryHealth struct {
	samples             []bool
	rtt, jitter         time.Duration
	failures, successes int
}

func (h *discoveryHealth) record(rtt time.Duration, success bool) {
	h.samples = append(h.samples, success)
	if len(h.samples) > 20 {
		h.samples = h.samples[1:]
	}
	if !success {
		h.failures++
		h.successes = 0
		return
	}
	if h.rtt == 0 {
		h.rtt = rtt
	} else {
		delta := rtt - h.rtt
		if delta < 0 {
			delta = -delta
		}
		h.jitter = (h.jitter*3 + delta) / 4
		h.rtt = (h.rtt*3 + rtt) / 4
	}
	h.failures = 0
	h.successes++
}
func (h *discoveryHealth) score() time.Duration {
	if len(h.samples) == 0 {
		return time.Hour
	}
	failed := 0
	for _, ok := range h.samples {
		if !ok {
			failed++
		}
	}
	return h.rtt + 2*h.jitter + time.Duration(float64(5*time.Second)*float64(failed)/float64(len(h.samples))) + time.Duration(h.failures)*2*time.Second
}
