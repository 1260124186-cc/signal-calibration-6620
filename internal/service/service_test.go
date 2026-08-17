package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/example/signal-calibration/internal/domain"
	"github.com/example/signal-calibration/internal/service"
)

func TestEvaluateAcceptsCalibratedReading(t *testing.T) {
	svc := service.NewDemoService()
	result, err := svc.Evaluate(context.Background(), domain.Reading{
		ID:         "healthy-1",
		Channel:    "optical",
		Value:      102,
		Labels:     []string{"dry", "stable"},
		CapturedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if result.Verdict != domain.VerdictAccepted {
		t.Fatalf("verdict = %s, want %s", result.Verdict, domain.VerdictAccepted)
	}
	if got := svc.CleanupTracker().TotalActive(); got != 0 {
		t.Fatalf("active cleanup stages = %d, want 0", got)
	}
}

func TestEvaluateMarksDrift(t *testing.T) {
	svc := service.NewDemoService()
	result, err := svc.Evaluate(context.Background(), domain.Reading{
		ID:      "drift-1",
		Channel: "optical",
		Value:   109,
		Labels:  []string{"stable", "dry"},
	})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if result.Verdict != domain.VerdictDrift {
		t.Fatalf("verdict = %s, want %s", result.Verdict, domain.VerdictDrift)
	}
}
