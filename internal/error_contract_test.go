package internal_test

import (
	"context"
	"errors"
	"testing"

	"github.com/example/signal-calibration/internal/audit"
	"github.com/example/signal-calibration/internal/catalog"
	"github.com/example/signal-calibration/internal/cleanup"
	"github.com/example/signal-calibration/internal/domain"
	"github.com/example/signal-calibration/internal/normalize"
	"github.com/example/signal-calibration/internal/service"
	"github.com/example/signal-calibration/internal/telemetry"
)

func TestCalibrationErrorsKeepSentinelIdentity(t *testing.T) {
	ctx := context.Background()
	tracker := cleanup.NewTracker()
	profile := domain.Profile{ID: "optical-v3", Channel: "optical", Baseline: 100, Tolerance: 5, RequiredLabels: []string{"stable", "dry"}}

	if _, err := catalog.New().Resolve(ctx, "missing", tracker); !errors.Is(err, domain.ErrProfileNotFound) {
		t.Fatalf("Resolve() error = %v, want ErrProfileNotFound in chain", err)
	}
	if _, err := normalize.Normalize(ctx, domain.Reading{ID: "labels-1", Channel: "optical", Value: 100, Labels: []string{"stable"}}, profile, tracker); !errors.Is(err, domain.ErrIncompleteLabels) {
		t.Fatalf("Normalize() error = %v, want ErrIncompleteLabels in chain", err)
	}
	ledger := audit.NewLedger()
	if _, err := ledger.Begin(ctx, "same-id", tracker); err != nil {
		t.Fatalf("first Begin() error = %v", err)
	}
	if _, err := ledger.Begin(ctx, "same-id", tracker); !errors.Is(err, domain.ErrLeaseActive) {
		t.Fatalf("second Begin() error = %v, want ErrLeaseActive in chain", err)
	}
	svc := service.New(catalog.New(), audit.NewLedger(), cleanup.NewTracker(), telemetry.NewReporter())
	if _, err := svc.Evaluate(ctx, domain.Reading{ID: "missing-1", Channel: "missing", Value: 100, Labels: []string{"stable", "dry"}}); !errors.Is(err, domain.ErrProfileNotFound) {
		t.Fatalf("Evaluate() error = %v, want ErrProfileNotFound in chain", err)
	}
}
