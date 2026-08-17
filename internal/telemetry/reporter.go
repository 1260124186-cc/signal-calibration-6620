package telemetry

import "sync"

type Reporter struct {
	mu       sync.RWMutex
	accepted int
	drift    int
}

func NewReporter() *Reporter {
	return &Reporter{}
}

func (r *Reporter) Record(accepted bool) {
	r.mu.Lock()
	if accepted {
		r.accepted++
	} else {
		r.drift++
	}
	r.mu.Unlock()
}

func (r *Reporter) Snapshot() (accepted, drift int) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.accepted, r.drift
}
