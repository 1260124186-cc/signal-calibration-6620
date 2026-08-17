package catalog

import (
	"context"
	"fmt"
	"sync"

	"github.com/example/signal-calibration/internal/cleanup"
	"github.com/example/signal-calibration/internal/domain"
)

type Catalog struct {
	mu       sync.RWMutex
	profiles map[string]domain.Profile
}

func New(profiles ...domain.Profile) *Catalog {
	catalog := &Catalog{profiles: make(map[string]domain.Profile)}
	for _, profile := range profiles {
		_ = catalog.Put(profile)
	}
	return catalog
}

func (c *Catalog) Put(profile domain.Profile) error {
	if profile.ID == "" || profile.Channel == "" || profile.Tolerance <= 0 {
		return fmt.Errorf("store profile: %w", domain.ErrInvalidReading)
	}
	c.mu.Lock()
	c.profiles[profile.Channel] = profile.Clone()
	c.mu.Unlock()
	return nil
}

func (c *Catalog) Resolve(ctx context.Context, channel string, tracker *cleanup.Tracker) (domain.Profile, error) {
	ticket := cleanup.Acquire(tracker, "catalog.resolve")
	defer ticket.Release()

	// 请求已取消则提前返回，不再读取 profile
	if err := ctx.Err(); err != nil {
		return domain.Profile{}, err
	}

	c.mu.RLock()
	profile, ok := c.profiles[channel]
	c.mu.RUnlock()
	if !ok {
		return domain.Profile{}, fmt.Errorf("resolve profile for channel %q: %w", channel, domain.ErrProfileNotFound)
	}
	return profile.Clone(), nil
}
