package internal_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/example/signal-calibration/internal/audit"
	"github.com/example/signal-calibration/internal/catalog"
	"github.com/example/signal-calibration/internal/domain"
	"github.com/example/signal-calibration/internal/service"
)

func TestConcurrentCalibrationAccounting(t *testing.T) {
	svc := service.NewDemoService()
	catalogActivity := &catalog.Activity{}
	auditActivity := &audit.Activity{}
	const workers = 40

	var group sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		group.Add(1)
		go func(worker int) {
			defer group.Done()
			for iteration := 0; iteration < 25; iteration++ {
				catalogActivity.RecordResolution()
				_ = catalogActivity.Resolutions()
				auditActivity.RecordCompletion()
				_ = auditActivity.Completions()
				svc.Telemetry().Record((worker+iteration)%2 == 0)
				_, _ = svc.Telemetry().Snapshot()
				_, err := svc.Evaluate(context.Background(), readingFor(worker, iteration))
				if err != nil {
					t.Errorf("Evaluate() error = %v", err)
					return
				}
				_ = svc.Last()
			}
		}(worker)
	}
	group.Wait()
}

func readingFor(worker, iteration int) domain.Reading {
	return domain.Reading{
		ID:      fmt.Sprintf("concurrent-%d-%d", worker, iteration),
		Channel: "optical",
		Value:   100 + float64(iteration%4),
		Labels:  []string{"stable", "dry"},
	}
}
