// Ad server dell'editore: confronta più SSP in parallelo (header bidding) o una dopo l'altra (waterfall).
package mediation

import (
	"context"
	"time"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/auction"
)

const (
	StepWon      = "won"
	StepLost     = "lost"
	StepNoFill   = "no_fill"
	StepLate     = "late"
	StepError    = "error"
	StepNotAsked = "not_asked"
)

type Step struct {
	Seat    string
	Status  string
	Price   float64
	Latency time.Duration
}

type Outcome struct {
	Sold    bool
	Winner  auction.Candidate
	Steps   []Step
	Latency time.Duration
}

func HeaderBidding(ctx context.Context, ssps []auction.Bidder, timeout time.Duration) Outcome {
	start := time.Now()
	cands, stats := auction.Collect(ctx, ssps, timeout)
	res := auction.Resolve(cands, 0, auction.FirstPrice)
	out := Outcome{Sold: res.Sold, Winner: res.Winner}
	for _, o := range auction.Outcomes(stats, cands, res, 0) {
		s := Step{Seat: o.Seat, Price: o.Price, Latency: o.Latency}
		switch o.Outcome {
		case auction.OutcomeWon:
			s.Status = StepWon
		case auction.OutcomeLate:
			s.Status = StepLate
		case auction.OutcomeError:
			s.Status = StepError
		case auction.OutcomeNoBid:
			s.Status = StepNoFill
		default:
			s.Status = StepLost
		}
		out.Steps = append(out.Steps, s)
	}
	out.Latency = time.Since(start)
	return out
}

func Waterfall(ctx context.Context, ssps []auction.Bidder, budget time.Duration) Outcome {
	start := time.Now()
	deadline := start.Add(budget)
	var out Outcome
	for _, b := range ssps {
		if out.Sold || !time.Now().Before(deadline) {
			status := StepNotAsked
			if !out.Sold {
				status = StepLate
			}
			out.Steps = append(out.Steps, Step{Seat: b.Seat(), Status: status})
			continue
		}
		stepCtx, cancel := context.WithDeadline(ctx, deadline)
		t0 := time.Now()
		cands, err := b.Bid(stepCtx)
		expired := stepCtx.Err() != nil
		cancel()
		s := Step{Seat: b.Seat(), Latency: time.Since(t0)}
		best := bestOf(cands)
		switch {
		case err != nil && expired:
			s.Status = StepLate
		case err != nil:
			s.Status = StepError
		case best.Price <= 0:
			s.Status = StepNoFill
		default:
			s.Status, s.Price = StepWon, best.Price
			out.Sold, out.Winner = true, best
		}
		out.Steps = append(out.Steps, s)
	}
	out.Latency = time.Since(start)
	return out
}

func bestOf(cands []auction.Candidate) auction.Candidate {
	var best auction.Candidate
	for _, c := range cands {
		if c.Price > best.Price {
			best = c
		}
	}
	return best
}
