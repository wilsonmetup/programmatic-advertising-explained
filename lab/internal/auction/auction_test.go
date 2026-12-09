package auction

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSecondPriceWinnerPaysSecondBidPlusIncrement(t *testing.T) {
	r := Resolve([]Candidate{
		{Seat: "alfa", Price: 4.00},
		{Seat: "beta", Price: 2.50},
		{Seat: "gamma", Price: 1.00},
	}, 0.50, SecondPrice)
	if !r.Sold || r.Winner.Seat != "alfa" {
		t.Fatalf("vincitore atteso alfa, ottenuto %+v", r)
	}
	if r.ClearingPrice != 2.51 {
		t.Fatalf("prezzo atteso 2.51, ottenuto %v", r.ClearingPrice)
	}
}

func TestSecondPriceNeverAboveWinnerBid(t *testing.T) {
	r := Resolve([]Candidate{{Seat: "alfa", Price: 3.00}, {Seat: "beta", Price: 3.00}}, 0, SecondPrice)
	if r.ClearingPrice != 3.00 {
		t.Fatalf("a parità il vincitore paga la propria offerta, ottenuto %v", r.ClearingPrice)
	}
}

func TestSingleBidderPaysFloor(t *testing.T) {
	r := Resolve([]Candidate{{Seat: "alfa", Price: 4.00}}, 1.20, SecondPrice)
	if !r.Sold || r.ClearingPrice != 1.21 {
		t.Fatalf("unico offerente: atteso floor+0.01=1.21, ottenuto %+v", r)
	}
}

func TestBidsBelowFloorAreDiscarded(t *testing.T) {
	r := Resolve([]Candidate{{Seat: "alfa", Price: 0.90}, {Seat: "beta", Price: 0.40}}, 1.00, SecondPrice)
	if r.Sold {
		t.Fatalf("nessuna offerta supera il floor: l'impression resta invenduta, ottenuto %+v", r)
	}
	if r.Discarded != 2 {
		t.Fatalf("attese 2 offerte scartate, ottenute %d", r.Discarded)
	}
}

func TestFirstPriceWinnerPaysOwnBid(t *testing.T) {
	r := Resolve([]Candidate{{Seat: "alfa", Price: 4.00}, {Seat: "beta", Price: 2.50}}, 0.50, FirstPrice)
	if r.ClearingPrice != 4.00 {
		t.Fatalf("prima asta: atteso 4.00, ottenuto %v", r.ClearingPrice)
	}
}

func TestTieBrokenDeterministicallyBySeat(t *testing.T) {
	r := Resolve([]Candidate{{Seat: "zeta", Price: 2}, {Seat: "beta", Price: 2}}, 0, SecondPrice)
	if r.Winner.Seat != "beta" {
		t.Fatalf("a parità vince il seat in ordine alfabetico, ottenuto %s", r.Winner.Seat)
	}
}

func TestCollectDropsLateBidders(t *testing.T) {
	bidders := []Bidder{
		fakeBidder{seat: "veloce", delay: 5 * time.Millisecond, price: 2},
		fakeBidder{seat: "lento", delay: 200 * time.Millisecond, price: 9},
		fakeBidder{seat: "rotto", delay: 1 * time.Millisecond, err: errors.New("500")},
	}
	start := time.Now()
	got, stats := Collect(context.Background(), bidders, 50*time.Millisecond)
	elapsed := time.Since(start)

	if elapsed > 120*time.Millisecond {
		t.Fatalf("Collect deve rispettare tmax, ha impiegato %v", elapsed)
	}
	if len(got) != 1 || got[0].Seat != "veloce" {
		t.Fatalf("atteso solo il bidder veloce, ottenuto %+v", got)
	}
	if stats.TimedOut != 1 || stats.Errors != 1 {
		t.Fatalf("attesi 1 timeout e 1 errore, ottenuto %+v", stats)
	}
	if len(stats.LateSeats) != 1 || stats.LateSeats[0] != "lento" {
		t.Fatalf("atteso solo il seat lento fra i ritardatari, ottenuto %v", stats.LateSeats)
	}
}

func TestCollectNoBidIsNotLate(t *testing.T) {
	bidders := []Bidder{
		fakeBidder{seat: "passa", delay: 1 * time.Millisecond},
		fakeBidder{seat: "lento", delay: 200 * time.Millisecond, price: 9},
	}
	_, stats := Collect(context.Background(), bidders, 30*time.Millisecond)
	if stats.NoBid != 1 || len(stats.LateSeats) != 1 || stats.LateSeats[0] != "lento" {
		t.Fatalf("chi risponde senza offerta non e' in ritardo, ottenuto %+v", stats)
	}
}

type fakeBidder struct {
	seat  string
	delay time.Duration
	price float64
	err   error
}

func (f fakeBidder) Seat() string { return f.seat }

func (f fakeBidder) Bid(ctx context.Context) ([]Candidate, error) {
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
	return []Candidate{{Seat: f.seat, Price: f.price}}, nil
}

func TestCollectRecordsPerSeatStatusAndLatency(t *testing.T) {
	bidders := []Bidder{
		fakeBidder{seat: "veloce", delay: 2 * time.Millisecond, price: 2},
		fakeBidder{seat: "passa", delay: 1 * time.Millisecond},
		fakeBidder{seat: "lento", delay: 200 * time.Millisecond, price: 9},
		fakeBidder{seat: "rotto", delay: 1 * time.Millisecond, err: errors.New("500")},
	}
	_, stats := Collect(context.Background(), bidders, 30*time.Millisecond)
	got := map[string]SeatResult{}
	for _, s := range stats.Seats {
		got[s.Seat] = s
	}
	want := map[string]string{"veloce": StatusAnswered, "passa": StatusNoBid, "lento": StatusLate, "rotto": StatusError}
	for seat, st := range want {
		if got[seat].Status != st {
			t.Fatalf("%s: stato atteso %s, ottenuto %+v", seat, st, got[seat])
		}
	}
	if got["veloce"].Latency <= 0 || got["veloce"].Latency > 25*time.Millisecond {
		t.Fatalf("latenza del seat veloce non registrata: %v", got["veloce"].Latency)
	}
	if got["lento"].Latency < 30*time.Millisecond {
		t.Fatalf("il ritardatario vale almeno tmax, ottenuto %v", got["lento"].Latency)
	}
}

func TestOutcomesClassifiesEverySeat(t *testing.T) {
	stats := Stats{Seats: []SeatResult{
		{Seat: "alfa", Status: StatusAnswered}, {Seat: "beta", Status: StatusAnswered},
		{Seat: "gamma", Status: StatusAnswered}, {Seat: "delta", Status: StatusNoBid},
		{Seat: "lenta", Status: StatusLate}, {Seat: "rotta", Status: StatusError},
	}}
	cands := []Candidate{{Seat: "alfa", Price: 4}, {Seat: "beta", Price: 2.5}, {Seat: "gamma", Price: 0.4}}
	res := Resolve(cands, 1.0, SecondPrice)
	out := Outcomes(stats, cands, res, 1.0)
	want := map[string]string{"alfa": OutcomeWon, "beta": OutcomeLost, "gamma": OutcomeBelowFloor,
		"delta": OutcomeNoBid, "lenta": OutcomeLate, "rotta": OutcomeError}
	if len(out) != len(want) {
		t.Fatalf("attesi %d esiti, ottenuti %d: %+v", len(want), len(out), out)
	}
	for _, o := range out {
		if want[o.Seat] != o.Outcome {
			t.Fatalf("%s: esito atteso %s, ottenuto %s", o.Seat, want[o.Seat], o.Outcome)
		}
		if o.Seat == "beta" && o.Price != 2.5 {
			t.Fatalf("il prezzo offerto va conservato anche per chi perde, ottenuto %v", o.Price)
		}
	}
}
