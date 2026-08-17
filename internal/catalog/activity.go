package catalog

import "sync"

type Activity struct {
	mu          sync.RWMutex
	resolutions int
}

func (a *Activity) RecordResolution() {
	a.mu.Lock()
	a.resolutions++
	a.mu.Unlock()
}

func (a *Activity) Resolutions() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.resolutions
}
