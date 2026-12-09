// Il cuore dell'Ad Exchange: raccoglie le offerte in parallelo entro tmax e decide chi vince e a che prezzo.
package auction

import (
	"context"
	"math"
	"sort"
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
	NURL  string
	CID   string
}

type Result struct {
	Sold          bool
	Winner        Candidate
	ClearingPrice float64
	Considered    int
	Discarded     int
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
	sort.SliceStable(valid, func(i, j int) bool {
		if valid[i].Price != valid[j].Price {
			return valid[i].Price > valid[j].Price
		}
		return valid[i].Seat < valid[j].Seat
	})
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

type Stats struct {
	Asked     int
	Answered  int
	NoBid     int
	TimedOut  int
	Errors    int
	LateSeats []string
}

func Collect(parent context.Context, bidders []Bidder, tmax time.Duration) ([]Candidate, Stats) {
	ctx, cancel := context.WithTimeout(parent, tmax)
	defer cancel()

	type answer struct {
		seat  string
		cands []Candidate
		err   error
	}
	ch := make(chan answer, len(bidders))
	for _, b := range bidders {
		go func(b Bidder) {
			c, err := b.Bid(ctx)
			ch <- answer{b.Seat(), c, err}
		}(b)
	}

	stats := Stats{Asked: len(bidders)}
	pending := make(map[string]bool, len(bidders))
	for _, b := range bidders {
		pending[b.Seat()] = true
	}
	var out []Candidate
	for range bidders {
		select {
		case a := <-ch:
			if a.err != nil && ctx.Err() != nil {
				continue
			}
			delete(pending, a.seat)
			switch {
			case a.err != nil:
				stats.Errors++
			case len(a.cands) == 0:
				stats.Answered++
				stats.NoBid++
			default:
				stats.Answered++
				out = append(out, a.cands...)
			}
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			break
		}
	}
	for _, b := range bidders {
		if pending[b.Seat()] {
			stats.LateSeats = append(stats.LateSeats, b.Seat())
		}
	}
	stats.TimedOut = len(stats.LateSeats)
	return out, stats
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
