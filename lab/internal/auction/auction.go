// Il cuore dell'Ad Exchange: raccoglie le offerte in parallelo entro tmax e decide chi vince e a che prezzo.
package auction

import (
	"context"
	"math"
	"time"
)

type Type int

const (
	FirstPrice  Type = 1
	SecondPrice Type = 2
)

const increment = 0.01

type Candidate struct {
	Seat  string
	ImpID string
	Price float64
	AdM   string
	NURL   string
	BURL   string
	CID    string
	DealID string
}

type Result struct {
	Sold          bool
	Winner        Candidate
	ClearingPrice float64
	Considered    int
	Discarded     int
	DealID        string
}

func Resolve(cands []Candidate, floor float64, at Type) Result {
	valid := make([]Candidate, 0, len(cands))
	for _, c := range cands {
		if c.Price >= floor && c.Price > 0 {
			valid = append(valid, c)
		}
	}
	res := Result{Considered: len(cands), Discarded: len(cands) - len(valid)}
	if len(valid) == 0 {
		return res
	}
	sortByPrice(valid)
	res.Sold = true
	res.Winner = valid[0]
	if at == FirstPrice {
		res.ClearingPrice = round2(valid[0].Price)
		return res
	}
	base := floor
	if len(valid) > 1 {
		base = valid[1].Price
	}
	res.ClearingPrice = round2(math.Min(base+increment, valid[0].Price))
	return res
}

type Bidder interface {
	Seat() string
	Bid(ctx context.Context) ([]Candidate, error)
}

const (
	StatusAnswered = "answered"
	StatusNoBid    = "no_bid"
	StatusLate     = "late"
	StatusError    = "error"

	OutcomeWon        = "won"
	OutcomeLost       = "lost"
	OutcomeBelowFloor = "below_floor"
	OutcomeNoBid      = "no_bid"
	OutcomeLate       = "late"
	OutcomeError      = "error"
)

type SeatResult struct {
	Seat    string
	Status  string
	Latency time.Duration
}

type Stats struct {
	Asked     int
	Answered  int
	NoBid     int
	TimedOut  int
	Errors    int
	LateSeats []string
	Seats     []SeatResult
}

func Collect(parent context.Context, bidders []Bidder, tmax time.Duration) ([]Candidate, Stats) {
	ctx, cancel := context.WithTimeout(parent, tmax)
	defer cancel()
	start := time.Now()

	type answer struct {
		seat  string
		cands []Candidate
		err   error
		took  time.Duration
	}
	ch := make(chan answer, len(bidders))
	for _, b := range bidders {
		go func(b Bidder) {
			c, err := b.Bid(ctx)
			ch <- answer{b.Seat(), c, err, time.Since(start)}
		}(b)
	}

	stats := Stats{Asked: len(bidders)}
	done := make(map[string]SeatResult, len(bidders))
	var out []Candidate
	for range bidders {
		select {
		case a := <-ch:
			if a.err != nil && ctx.Err() != nil {
				continue
			}
			r := SeatResult{Seat: a.seat, Latency: a.took}
			switch {
			case a.err != nil:
				stats.Errors++
				r.Status = StatusError
			case len(a.cands) == 0:
				stats.Answered++
				stats.NoBid++
				r.Status = StatusNoBid
			default:
				stats.Answered++
				r.Status = StatusAnswered
				out = append(out, a.cands...)
			}
			done[a.seat] = r
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			break
		}
	}
	waited := time.Since(start)
	for _, b := range bidders {
		r, ok := done[b.Seat()]
		if !ok {
			r = SeatResult{Seat: b.Seat(), Status: StatusLate, Latency: waited}
			stats.LateSeats = append(stats.LateSeats, b.Seat())
		}
		stats.Seats = append(stats.Seats, r)
	}
	stats.TimedOut = len(stats.LateSeats)
	return out, stats
}

type SeatOutcome struct {
	Seat     string
	Outcome  string
	Price    float64
	Campaign string
	DealID   string
	Latency  time.Duration
}

func Outcomes(stats Stats, cands []Candidate, res Result, floor float64) []SeatOutcome {
	return outcomes(stats, cands, res, func(Candidate) float64 { return floor })
}

func outcomes(stats Stats, cands []Candidate, res Result, floorOf func(Candidate) float64) []SeatOutcome {
	best := map[string]Candidate{}
	for _, c := range cands {
		if b, ok := best[c.Seat]; !ok || c.Price > b.Price {
			best[c.Seat] = c
		}
	}
	out := make([]SeatOutcome, 0, len(stats.Seats))
	for _, s := range stats.Seats {
		o := SeatOutcome{Seat: s.Seat, Latency: s.Latency}
		c, hasBid := best[s.Seat]
		if hasBid {
			o.Price, o.Campaign, o.DealID = c.Price, c.CID, c.DealID
		}
		switch {
		case s.Status == StatusLate:
			o.Outcome = OutcomeLate
		case s.Status == StatusError:
			o.Outcome = OutcomeError
		case !hasBid:
			o.Outcome = OutcomeNoBid
		case res.Sold && res.Winner.Seat == s.Seat:
			o.Outcome = OutcomeWon
		case c.Price < floorOf(c) || c.Price <= 0:
			o.Outcome = OutcomeBelowFloor
		default:
			o.Outcome = OutcomeLost
		}
		out = append(out, o)
	}
	return out
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
