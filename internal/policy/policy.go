package policy

import (
	"context"

	"github.com/example/signal-calibration/internal/cleanup"
	"github.com/example/signal-calibration/internal/domain"
)

func Decide(ctx context.Context, profile domain.Profile, normalized domain.Normalized, tracker *cleanup.Tracker) (domain.Result, error) {
	ticket := cleanup.Acquire(tracker, "policy.decide")
	defer ticket.Release()

	// 请求已取消则提前返回，不再产出标定结论
	if err := ctx.Err(); err != nil {
		return domain.Result{}, err
	}

	verdict := domain.VerdictAccepted
	if normalized.Ratio > 1 {
		verdict = domain.VerdictDrift
	}
	return domain.Result{
		ReadingID:       normalized.ReadingID,
		ProfileID:       profile.ID,
		ProfileRevision: profile.Revision,
		Verdict:         verdict,
		Delta:           normalized.Delta,
		Ratio:           normalized.Ratio,
		Labels:          domain.CloneStrings(normalized.Labels),
	}, nil
}
