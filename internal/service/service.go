package service

import (
	"context"
	"fmt"
	"sync"

	"github.com/example/signal-calibration/internal/audit"
	"github.com/example/signal-calibration/internal/catalog"
	"github.com/example/signal-calibration/internal/cleanup"
	"github.com/example/signal-calibration/internal/domain"
	"github.com/example/signal-calibration/internal/normalize"
	"github.com/example/signal-calibration/internal/policy"
	"github.com/example/signal-calibration/internal/telemetry"
)

type Service struct {
	catalog   *catalog.Catalog
	ledger    *audit.Ledger
	cleanup   *cleanup.Tracker
	telemetry *telemetry.Reporter

	lastMu sync.RWMutex
	last   domain.Result
}

func New(catalog *catalog.Catalog, ledger *audit.Ledger, tracker *cleanup.Tracker, reporter *telemetry.Reporter) *Service {
	return &Service{
		catalog:   catalog,
		ledger:    ledger,
		cleanup:   tracker,
		telemetry: reporter,
	}
}

func NewDemoService() *Service {
	profiles := catalog.New(domain.Profile{
		ID:             "optical-v3",
		Channel:        "optical",
		Baseline:       100,
		Tolerance:      5,
		RequiredLabels: []string{"stable", "dry"},
		Revision:       3,
	})
	return New(profiles, audit.NewLedger(), cleanup.NewTracker(), telemetry.NewReporter())
}

func (s *Service) Evaluate(ctx context.Context, reading domain.Reading) (result domain.Result, err error) {
	if err := ctx.Err(); err != nil {
		return domain.Result{}, err
	}
	// 入口即克隆，避免调用方复用同一读数切片时污染内部标定结果与历史记录
	reading = reading.Clone()
	lease, err := s.ledger.Begin(ctx, reading.ID, s.cleanup)
	if err != nil {
		return domain.Result{}, fmt.Errorf("begin evaluation: %w", err)
	}
	defer lease.Abort()

	profile, err := s.catalog.Resolve(ctx, reading.Channel, s.cleanup)
	if err != nil {
		return domain.Result{}, fmt.Errorf("resolve calibration profile: %w", err)
	}
	normalized, err := normalize.Normalize(ctx, reading, profile, s.cleanup)
	if err != nil {
		return domain.Result{}, fmt.Errorf("normalize calibration reading: %w", err)
	}
	result, err = policy.Decide(ctx, profile, normalized, s.cleanup)
	if err != nil {
		return domain.Result{}, fmt.Errorf("decide calibration verdict: %w", err)
	}
	if err := lease.Finish(result); err != nil {
		return domain.Result{}, fmt.Errorf("finish evaluation: %w", err)
	}
	s.telemetry.Record(result.Verdict == domain.VerdictAccepted)
	s.lastMu.Lock()
	s.last = result.Clone()
	s.lastMu.Unlock()
	return result.Clone(), nil
}

func (s *Service) Last() domain.Result {
	s.lastMu.RLock()
	defer s.lastMu.RUnlock()
	return s.last.Clone()
}

func (s *Service) Ledger() *audit.Ledger {
	return s.ledger
}

func (s *Service) CleanupTracker() *cleanup.Tracker {
	return s.cleanup
}

func (s *Service) Telemetry() *telemetry.Reporter {
	return s.telemetry
}
