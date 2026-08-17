package cleanup

import "sync"

type Tracker struct {
	mu     sync.Mutex
	active map[string]int
}

type Ticket struct {
	tracker *Tracker
	stage   string
	once    sync.Once
}

func NewTracker() *Tracker {
	return &Tracker{active: make(map[string]int)}
}

func Acquire(tracker *Tracker, stage string) *Ticket {
	if tracker == nil {
		return &Ticket{}
	}
	tracker.mu.Lock()
	tracker.active[stage]++
	tracker.mu.Unlock()
	return &Ticket{tracker: tracker, stage: stage}
}

func (t *Ticket) Release() {
	if t == nil || t.tracker == nil {
		return
	}
	t.once.Do(func() {
		t.tracker.mu.Lock()
		t.tracker.active[t.stage]--
		if t.tracker.active[t.stage] == 0 {
			delete(t.tracker.active, t.stage)
		}
		t.tracker.mu.Unlock()
	})
}

func (t *Tracker) Active(stage string) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.active[stage]
}

func (t *Tracker) TotalActive() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	total := 0
	for _, count := range t.active {
		total += count
	}
	return total
}
