package audit

import "sync"

type Activity struct {
	mu          sync.RWMutex
	completions int
}

func (a *Activity) RecordCompletion() {
	a.mu.Lock()
	a.completions++
	a.mu.Unlock()
}

func (a *Activity) Completions() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.completions
}
