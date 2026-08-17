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
	// 请求已取消则立即停止，不占用 lease、不写 ledger、不记 telemetry
	if err := ctx.Err(); err != nil {
		return domain.Result{}, err
	}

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
	// 每个阶段结束后再确认一次取消信号，避免半途取消仍写入结果
	if err := ctx.Err(); err != nil {
		return domain.Result{}, err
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
