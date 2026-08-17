package internal_test

import (
	"context"
	"testing"

	"github.com/example/signal-calibration/internal/audit"
	"github.com/example/signal-calibration/internal/catalog"
	"github.com/example/signal-calibration/internal/cleanup"
	"github.com/example/signal-calibration/internal/domain"
	"github.com/example/signal-calibration/internal/normalize"
	"github.com/example/signal-calibration/internal/policy"
)

func TestCalibrationBoundariesOwnLabelSlices(t *testing.T) {
	ctx := context.Background()
	tracker := cleanup.NewTracker()
	profile := domain.Profile{ID: "optical-v3", Channel: "optical", Baseline: 100, Tolerance: 5, RequiredLabels: []string{"stable", "dry"}}
	catalog := catalog.New()
	if err := catalog.Put(profile); err != nil {
		t.Fatalf("Put() error = %v", err)
	}
	profile.RequiredLabels[0] = "wet"
	resolved, err := catalog.Resolve(ctx, "optical", tracker)
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if resolved.RequiredLabels[0] != "stable" {
		t.Fatalf("resolved labels = %v, want catalog-owned copy", resolved.RequiredLabels)
	}

	reading := domain.Reading{ID: "slice-1", Channel: "optical", Value: 100, Labels: []string{"stable", "dry"}}
	normalized, err := normalize.Normalize(ctx, reading, resolved, tracker)
	if err != nil {
		t.Fatalf("Normalize() error = %v", err)
	}
	reading.Labels[0] = "wet"
	if normalized.Labels[0] != "dry" {
		t.Fatalf("normalized labels = %v, want independent sorted copy", normalized.Labels)
	}

	result, err := policy.Decide(ctx, resolved, normalized, tracker)
	if err != nil {
		t.Fatalf("Decide() error = %v", err)
	}
	normalized.Labels[0] = "changed"
	if result.Labels[0] != "dry" {
		t.Fatalf("result labels = %v, want independent copy", result.Labels)
	}

	ledger := audit.NewLedger()
	lease, err := ledger.Begin(ctx, "slice-1", tracker)
	if err != nil {
		t.Fatalf("Begin() error = %v", err)
	}
	if err := lease.Finish(result); err != nil {
		t.Fatalf("Finish() error = %v", err)
	}
	result.Labels[0] = "mutated"
	if got := ledger.Snapshot()["slice-1"].Labels[0]; got != "dry" {
		t.Fatalf("snapshot label = %q, want independent copy", got)
	}
}
