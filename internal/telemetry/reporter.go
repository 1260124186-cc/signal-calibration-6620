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
	if accepted {
		r.accepted++
	} else {
		r.drift++
	}
}

func (r *Reporter) Snapshot() (accepted, drift int) {
	return r.accepted, r.drift
}
