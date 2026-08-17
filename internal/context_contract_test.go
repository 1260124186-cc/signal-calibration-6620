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
	"github.com/example/signal-calibration/internal/policy"
	"github.com/example/signal-calibration/internal/service"
)

func TestCancelledCalibrationStagesStopBeforeWork(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	tracker := cleanup.NewTracker()
	profile := domain.Profile{ID: "optical-v3", Channel: "optical", Baseline: 100, Tolerance: 5, RequiredLabels: []string{"stable", "dry"}}
	reading := domain.Reading{ID: "cancelled-1", Channel: "optical", Value: 100, Labels: []string{"stable", "dry"}}

	if _, err := catalog.New(profile).Resolve(ctx, "optical", tracker); !errors.Is(err, context.Canceled) {
		t.Fatalf("Resolve() error = %v, want context.Canceled", err)
	}
	if _, err := normalize.Normalize(ctx, reading, profile, tracker); !errors.Is(err, context.Canceled) {
		t.Fatalf("Normalize() error = %v, want context.Canceled", err)
	}
	if _, err := policy.Decide(ctx, profile, domain.Normalized{ReadingID: reading.ID, Channel: reading.Channel, Labels: reading.Labels}, tracker); !errors.Is(err, context.Canceled) {
		t.Fatalf("Decide() error = %v, want context.Canceled", err)
	}
	if _, err := audit.NewLedger().Begin(ctx, reading.ID, tracker); !errors.Is(err, context.Canceled) {
		t.Fatalf("Begin() error = %v, want context.Canceled", err)
	}
	if _, err := service.NewDemoService().Evaluate(ctx, reading); !errors.Is(err, context.Canceled) {
		t.Fatalf("Evaluate() error = %v, want context.Canceled", err)
	}
}
