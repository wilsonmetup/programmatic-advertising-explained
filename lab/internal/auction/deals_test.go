package auction

import "testing"

func TestPreferredDealWinsAtAgreedPriceOverHigherOpenBid(t *testing.T) {
	m := Market{Floor: 1, Type: SecondPrice, Deals: []Deal{{ID: "PD-1", Price: 2.00, Kind: PreferredDeal}}}
	r := m.Resolve([]Candidate{
		{Seat: "alfa", Price: 9.00},
		{Seat: "beta", Price: 2.00, DealID: "PD-1"},
	})
	if !r.Sold || r.Winner.Seat != "beta" || r.DealID != "PD-1" {
		t.Fatalf("il preferred deal ha la precedenza sull'open market, ottenuto %+v", r)
	}
	if r.ClearingPrice != 2.00 {
		t.Fatalf("il preferred deal paga il prezzo concordato, ottenuto %v", r.ClearingPrice)
	}
}

func TestPreferredDealBelowAgreedPriceIsIgnored(t *testing.T) {
	m := Market{Floor: 1, Type: SecondPrice, Deals: []Deal{{ID: "PD-1", Price: 2.00, Kind: PreferredDeal}}}
	r := m.Resolve([]Candidate{
		{Seat: "alfa", Price: 3.00},
		{Seat: "beta", Price: 1.50, DealID: "PD-1"},
	})
	if !r.Sold || r.Winner.Seat != "alfa" || r.DealID != "" {
		t.Fatalf("sotto il prezzo concordato il deal non vale: decide l'open market, ottenuto %+v", r)
	}
}

func TestPrivateAuctionRunsAmongDealBidsAtDealFloor(t *testing.T) {
	m := Market{Floor: 1, Type: FirstPrice, Deals: []Deal{{ID: "PMP-1", Price: 3.50, Kind: PrivateAuction, Type: SecondPrice}}}
	r := m.Resolve([]Candidate{
		{Seat: "gamma", Price: 9.00},
		{Seat: "alfa", Price: 5.00, DealID: "PMP-1"},
		{Seat: "beta", Price: 4.00, DealID: "PMP-1"},
		{Seat: "delta", Price: 3.00, DealID: "PMP-1"},
	})
	if !r.Sold || r.Winner.Seat != "alfa" || r.DealID != "PMP-1" {
		t.Fatalf("il PMP viene prima dell'open market, ottenuto %+v", r)
	}
	if r.ClearingPrice != 4.01 {
		t.Fatalf("asta privata al secondo prezzo del deal: atteso 4.01, ottenuto %v", r.ClearingPrice)
	}
}

func TestPrivateOnlyMarketRefusesOpenBids(t *testing.T) {
	m := Market{Floor: 1, Type: SecondPrice, PrivateOnly: true, Deals: []Deal{{ID: "PMP-1", Price: 3.50, Kind: PrivateAuction}}}
	r := m.Resolve([]Candidate{{Seat: "alfa", Price: 9.00}})
	if r.Sold {
		t.Fatalf("private_auction=1: le offerte senza deal non possono comprare, ottenuto %+v", r)
	}
}

func TestBidWithUnknownDealIsDiscarded(t *testing.T) {
	m := Market{Floor: 1, Type: SecondPrice}
	r := m.Resolve([]Candidate{{Seat: "alfa", Price: 9.00, DealID: "NON-ESISTE"}, {Seat: "beta", Price: 2.00}})
	if !r.Sold || r.Winner.Seat != "beta" {
		t.Fatalf("un deal non offerto dalla SSP non vale nemmeno come open market, ottenuto %+v", r)
	}
}

func TestMarketWithoutDealsIsTheOpenAuction(t *testing.T) {
	cands := []Candidate{{Seat: "alfa", Price: 4.00}, {Seat: "beta", Price: 2.50}}
	got := Market{Floor: 0.5, Type: SecondPrice}.Resolve(cands)
	want := Resolve(cands, 0.5, SecondPrice)
	if got.Winner.Seat != want.Winner.Seat || got.ClearingPrice != want.ClearingPrice || got.DealID != "" {
		t.Fatalf("senza deal il mercato coincide con l'asta aperta: atteso %+v, ottenuto %+v", want, got)
	}
}

func TestMarketOutcomesUseTheDealFloor(t *testing.T) {
	m := Market{Floor: 1, Type: SecondPrice, Deals: []Deal{{ID: "PMP-1", Price: 3.50, Kind: PrivateAuction}}}
	cands := []Candidate{{Seat: "alfa", Price: 5.00, DealID: "PMP-1"}, {Seat: "beta", Price: 3.00, DealID: "PMP-1"}}
	stats := Stats{Seats: []SeatResult{{Seat: "alfa", Status: StatusAnswered}, {Seat: "beta", Status: StatusAnswered}}}
	out := m.Outcomes(stats, cands, m.Resolve(cands))
	got := map[string]SeatOutcome{}
	for _, o := range out {
		got[o.Seat] = o
	}
	if got["alfa"].Outcome != OutcomeWon || got["beta"].Outcome != OutcomeBelowFloor || got["beta"].DealID != "PMP-1" {
		t.Fatalf("beta offre 3,00 su un deal con floor 3,50: sotto floor, ottenuto %+v", out)
	}
}
