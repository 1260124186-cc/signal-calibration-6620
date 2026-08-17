package audit

import (
	"context"
	"fmt"
	"sync"

	"github.com/example/signal-calibration/internal/cleanup"
	"github.com/example/signal-calibration/internal/domain"
)

type Ledger struct {
	mu        sync.RWMutex
	active    map[string]struct{}
	completed map[string]domain.Result
}

type Lease struct {
	ledger *Ledger
	id     string
	ticket *cleanup.Ticket
	once   sync.Once
}

func NewLedger() *Ledger {
	return &Ledger{
		active:    make(map[string]struct{}),
		completed: make(map[string]domain.Result),
	}
}

func (l *Ledger) Begin(ctx context.Context, id string, tracker *cleanup.Tracker) (*Lease, error) {
	ticket := cleanup.Acquire(tracker, "audit.begin")

	if err := ctx.Err(); err != nil {
		ticket.Release()
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.active[id]; ok {
		ticket.Release()
		return nil, fmt.Errorf("begin evaluation %q: %w", id, domain.ErrLeaseActive)
	}
	l.active[id] = struct{}{}
	return &Lease{ledger: l, id: id, ticket: ticket}, nil
}

func (l *Lease) Finish(result domain.Result) error {
	if l == nil || l.ledger == nil {
		return fmt.Errorf("finish evaluation: %w", domain.ErrLeaseActive)
	}
	l.once.Do(func() {
		l.ledger.mu.Lock()
		delete(l.ledger.active, l.id)
		l.ledger.completed[l.id] = result.Clone()
		l.ledger.mu.Unlock()
		l.ticket.Release()
	})
	return nil
}

func (l *Lease) Abort() {
	if l == nil || l.ledger == nil {
		return
	}
	l.once.Do(func() {
		l.ledger.mu.Lock()
		delete(l.ledger.active, l.id)
		l.ledger.mu.Unlock()
		l.ticket.Release()
	})
}

func (l *Ledger) Snapshot() map[string]domain.Result {
	l.mu.RLock()
	defer l.mu.RUnlock()
	copy := make(map[string]domain.Result, len(l.completed))
	for id, result := range l.completed {
		copy[id] = result.Clone()
	}
	return copy
}
