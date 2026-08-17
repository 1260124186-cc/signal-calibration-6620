package policy

import (
	"context"

	"github.com/example/signal-calibration/internal/cleanup"
	"github.com/example/signal-calibration/internal/domain"
)

func Decide(ctx context.Context, profile domain.Profile, normalized domain.Normalized, tracker *cleanup.Tracker) (domain.Result, error) {
	ticket := cleanup.Acquire(tracker, "policy.decide")
	defer ticket.Release()

	if err := ctx.Err(); err != nil {
		return domain.Result{}, err
	}
	verdict := domain.VerdictAccepted
	if normalized.Ratio > 1 {
		verdict = domain.VerdictDrift
	}
	normalized = normalized.Clone()
	return domain.Result{
		ReadingID:       normalized.ReadingID,
		ProfileID:       profile.ID,
		ProfileRevision: profile.Revision,
		Verdict:         verdict,
		Delta:           normalized.Delta,
		Ratio:           normalized.Ratio,
		Labels:          normalized.Labels,
	}, nil
}
