package normalize

import (
	"context"
	"fmt"
	"math"

	"github.com/example/signal-calibration/internal/cleanup"
	"github.com/example/signal-calibration/internal/domain"
)

func Normalize(ctx context.Context, reading domain.Reading, profile domain.Profile, tracker *cleanup.Tracker) (domain.Normalized, error) {
	ticket := cleanup.Acquire(tracker, "normalize.reading")
	defer ticket.Release()

	// 请求已取消则提前返回，不再执行归一化计算
	if err := ctx.Err(); err != nil {
		return domain.Normalized{}, err
	}

	if err := domain.ValidateReading(reading); err != nil {
		return domain.Normalized{}, fmt.Errorf("normalize reading: %w", err)
	}
	if !domain.HasAllLabels(reading.Labels, profile.RequiredLabels) {
		return domain.Normalized{}, fmt.Errorf("labels for %s: %w", reading.ID, domain.ErrIncompleteLabels)
	}
	delta := reading.Value - profile.Baseline
	return domain.Normalized{
		ReadingID: reading.ID,
		Channel:   reading.Channel,
		Delta:     delta,
		Ratio:     math.Abs(delta) / profile.Tolerance,
		Labels:    domain.SortedLabels(reading.Labels),
	}, nil
}
