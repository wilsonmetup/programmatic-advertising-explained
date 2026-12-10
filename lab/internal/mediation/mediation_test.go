package mediation

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/auction"
)

type fakeSSP struct {
	seat  string
	delay time.Duration
	price float64
	err   error
}

func (f fakeSSP) Seat() string { return f.seat }

func (f fakeSSP) Bid(ctx context.Context) ([]auction.Candidate, error) {
	select {
	case <-time.After(f.delay):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if f.err != nil {
		return nil, f.err
	}
	if f.price == 0 {
		return nil, nil
	}
	return []auction.Candidate{{Seat: f.seat, Price: f.price}}, nil
}

func lesson43(cDelay time.Duration) []auction.Bidder {
	return []auction.Bidder{
		fakeSSP{seat: "a", delay: 3 * time.Millisecond, price: 2},
		fakeSSP{seat: "b", delay: 5 * time.Millisecond, price: 4},
		fakeSSP{seat: "c", delay: cDelay, price: 6},
	}
}

func steps(o Outcome) map[string]Step {
	out := map[string]Step{}
	for _, s := range o.Steps {
		out[s.Seat] = s
	}
	return out
}

func TestHeaderBiddingFindsTheHighestSSP(t *testing.T) {
	o := HeaderBidding(context.Background(), lesson43(8*time.Millisecond), 50*time.Millisecond)
	if !o.Sold || o.Winner.Seat != "c" || o.Winner.Price != 6 {
		t.Fatalf("esercizio 4.3: l'header bidding fa emergere C a 6 €, ottenuto %+v", o)
	}
	st := steps(o)
	if st["a"].Status != StepLost || st["b"].Status != StepLost || st["c"].Status != StepWon {
		t.Fatalf("tutte e tre le SSP interrogate, vince C: ottenuto %+v", o.Steps)
	}
}

func TestWaterfallStopsAtTheFirstSSPThatFills(t *testing.T) {
	o := Waterfall(context.Background(), lesson43(8*time.Millisecond), 200*time.Millisecond)
	if !o.Sold || o.Winner.Seat != "a" || o.Winner.Price != 2 {
		t.Fatalf("esercizio 4.3: la cascata si ferma ad A a 2 €, ottenuto %+v", o)
	}
	st := steps(o)
	if st["b"].Status != StepNotAsked || st["c"].Status != StepNotAsked {
		t.Fatalf("dopo A la cascata non interroga nessuno, ottenuto %+v", o.Steps)
	}
}

func TestHeaderBiddingDropsTheSSPThatMissesTheTimeout(t *testing.T) {
	o := HeaderBidding(context.Background(), lesson43(200*time.Millisecond), 50*time.Millisecond)
	if !o.Sold || o.Winner.Seat != "b" || steps(o)["c"].Status != StepLate {
		t.Fatalf("prova dell'esercizio 4.3: C fuori tempo, vince B a 4 €, ottenuto %+v", o)
	}
}

func TestWaterfallFallsThroughEmptyAndBrokenSources(t *testing.T) {
	o := Waterfall(context.Background(), []auction.Bidder{
		fakeSSP{seat: "a", delay: time.Millisecond},
		fakeSSP{seat: "b", delay: time.Millisecond, err: errors.New("500")},
		fakeSSP{seat: "c", delay: time.Millisecond, price: 1.5},
	}, 100*time.Millisecond)
	st := steps(o)
	if !o.Sold || o.Winner.Seat != "c" || st["a"].Status != StepNoFill || st["b"].Status != StepError {
		t.Fatalf("la cascata scende finché qualcuno compra, ottenuto %+v", o)
	}
}

func TestWaterfallSharesOneBudgetAcrossItsSteps(t *testing.T) {
	start := time.Now()
	o := Waterfall(context.Background(), []auction.Bidder{
		fakeSSP{seat: "a", delay: 30 * time.Millisecond},
		fakeSSP{seat: "b", delay: 30 * time.Millisecond, price: 3},
	}, 40*time.Millisecond)
	if took := time.Since(start); took > 90*time.Millisecond {
		t.Fatalf("la cascata deve stare nel budget complessivo, ha impiegato %v", took)
	}
	if o.Sold || steps(o)["b"].Status != StepLate {
		t.Fatalf("A consuma 30 dei 40 ms: B non fa in tempo, ottenuto %+v", o)
	}
}

func TestWaterfallLatencyIsTheSumOfItsSteps(t *testing.T) {
	o := Waterfall(context.Background(), []auction.Bidder{
		fakeSSP{seat: "a", delay: 10 * time.Millisecond},
		fakeSSP{seat: "b", delay: 10 * time.Millisecond, price: 3},
	}, 200*time.Millisecond)
	if o.Latency < 20*time.Millisecond {
		t.Fatalf("in cascata le attese si sommano: attesi almeno 20 ms, ottenuti %v", o.Latency)
	}
}
