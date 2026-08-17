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

func TestCalibrationStagesReleaseTrackedResources(t *testing.T) {
	ctx := context.Background()
	tracker := cleanup.NewTracker()
	profile := domain.Profile{ID: "optical-v3", Channel: "optical", Baseline: 100, Tolerance: 5, RequiredLabels: []string{"stable", "dry"}}
	reading := domain.Reading{ID: "cleanup-1", Channel: "optical", Value: 100, Labels: []string{"stable", "dry"}}

	if _, err := catalog.New().Resolve(ctx, "missing", tracker); err == nil {
		t.Fatal("Resolve() error = nil, want missing profile error")
	}
	if got := tracker.Active("catalog.resolve"); got != 0 {
		t.Fatalf("catalog active resources = %d, want 0", got)
	}
	if _, err := normalize.Normalize(ctx, domain.Reading{ID: "labels-1", Channel: "optical", Value: 100, Labels: []string{"stable"}}, profile, tracker); err == nil {
		t.Fatal("Normalize() error = nil, want label error")
	}
	if got := tracker.Active("normalize.reading"); got != 0 {
		t.Fatalf("normalizer active resources = %d, want 0", got)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := policy.Decide(cancelled, profile, domain.Normalized{ReadingID: reading.ID, Channel: reading.Channel, Labels: reading.Labels}, tracker); err == nil {
		t.Fatal("Decide() error = nil, want cancellation error")
	}
	if got := tracker.Active("policy.decide"); got != 0 {
		t.Fatalf("policy active resources = %d, want 0", got)
	}
	if _, err := audit.NewLedger().Begin(cancelled, reading.ID, tracker); err == nil {
		t.Fatal("Begin() error = nil, want cancellation error")
	}
	if got := tracker.Active("audit.begin"); got != 0 {
		t.Fatalf("audit active resources = %d, want 0", got)
	}
}
