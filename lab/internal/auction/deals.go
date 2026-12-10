// Deal ID: preferred deal (prezzo fisso, precedenza), asta privata (PMP) e poi open market, nell'ordine dell'ad server.
package auction

import (
	"math"
	"sort"
)

type DealKind int

const (
	PrivateAuction DealKind = 1
	PreferredDeal  DealKind = 2
)

type Deal struct {
	ID    string
	Price float64
	Kind  DealKind
	Type  Type
}

type Market struct {
	Floor       float64
	Type        Type
	Deals       []Deal
	PrivateOnly bool
}

func (m Market) deal(id string) (Deal, bool) {
	for _, d := range m.Deals {
		if d.ID == id {
			return d, true
		}
	}
	return Deal{}, false
}

func (m Market) FloorFor(c Candidate) float64 {
	if c.DealID != "" {
		if d, ok := m.deal(c.DealID); ok {
			return d.Price
		}
		return math.Inf(1)
	}
	if m.PrivateOnly {
		return math.Inf(1)
	}
	return m.Floor
}

func (m Market) Resolve(cands []Candidate) Result {
	valid := 0
	for _, c := range cands {
		if c.Price > 0 && c.Price >= m.FloorFor(c) {
			valid++
		}
	}
	res := Result{Considered: len(cands), Discarded: len(cands) - valid}
	withCounts := func(r Result) Result {
		r.Considered, r.Discarded = res.Considered, res.Discarded
		return r
	}

	for _, kind := range []DealKind{PreferredDeal, PrivateAuction} {
		for _, d := range m.Deals {
			if d.Kind != kind {
				continue
			}
			var in []Candidate
			for _, c := range cands {
				if c.DealID == d.ID {
					in = append(in, c)
				}
			}
			if kind == PreferredDeal {
				in = above(in, d.Price)
				if len(in) == 0 {
					continue
				}
				sortByPrice(in)
				return withCounts(Result{Sold: true, Winner: in[0], ClearingPrice: round2(d.Price), DealID: d.ID})
			}
			at := d.Type
			if at == 0 {
				at = m.Type
			}
			if r := Resolve(in, d.Price, at); r.Sold {
				r.DealID = d.ID
				return withCounts(r)
			}
		}
	}

	if m.PrivateOnly {
		return res
	}
	var open []Candidate
	for _, c := range cands {
		if c.DealID == "" {
			open = append(open, c)
		}
	}
	return withCounts(Resolve(open, m.Floor, m.Type))
}

func (m Market) Outcomes(stats Stats, cands []Candidate, res Result) []SeatOutcome {
	return outcomes(stats, cands, res, m.FloorFor)
}

func above(cands []Candidate, price float64) []Candidate {
	var out []Candidate
	for _, c := range cands {
		if c.Price >= price && c.Price > 0 {
			out = append(out, c)
		}
	}
	return out
}

func sortByPrice(cands []Candidate) {
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].Price != cands[j].Price {
			return cands[i].Price > cands[j].Price
		}
		return cands[i].Seat < cands[j].Seat
	})
}
