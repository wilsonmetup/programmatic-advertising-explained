// Scelta dell'offerta di una DSP per una impression: prima i deal a cui la campagna aderisce, poi l'open market; budget, frequency cap e sezioni escluse dal marchio.
package main

import (
	"fmt"
	"math"
	"slices"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/openrtb"
)

type choice struct {
	c      campaign
	price  float64
	dealID string
	why    string
}

func overlap(a, b []string) int {
	n := 0
	for _, x := range a {
		if slices.Contains(b, x) {
			n++
		}
	}
	return n
}

func score(c campaign, segs, cats []string) (float64, int, int) {
	audience, contextual := overlap(c.Segments, segs), overlap(c.Categories, cats)
	bid := math.Min(c.BaseCPM*(1+0.35*float64(audience)+0.20*float64(contextual)), c.MaxCPM)
	return bid, audience, contextual
}

func openPrice(c campaign, segs, cats []string, at int) (float64, string) {
	bid, audience, contextual := score(c, segs, cats)
	if len(c.Segments) > 0 && audience == 0 && contextual == 0 {
		return 0, ""
	}
	if at == 1 {
		bid *= 0.85
	}
	return math.Round(bid*100) / 100, fmt.Sprintf("audience=%d contesto=%d", audience, contextual)
}

func dealPrice(c campaign, d openrtb.Deal, segs, cats []string) (float64, string) {
	if d.AT == openrtb.DealFixedPrice {
		if c.MaxCPM < d.BidFloor {
			return 0, ""
		}
		return d.BidFloor, "preferred deal " + d.ID
	}
	bid, audience, contextual := score(c, segs, cats)
	return math.Round(bid*100) / 100, fmt.Sprintf("deal %s audience=%d contesto=%d", d.ID, audience, contextual)
}

func pick(seat string, cs []campaign, localSpend map[string]float64, capped func(campaign) bool, imp openrtb.Imp, segs, cats []string, at int) (choice, bool) {
	if imp.Banner == nil {
		return choice{}, false
	}
	size := fmt.Sprintf("%dx%d", imp.Banner.W, imp.Banner.H)
	affordable := func(c campaign, p float64) bool {
		return slices.Contains(c.Sizes, size) && overlap(c.Excluded, cats) == 0 && c.Budget-c.Spent-localSpend[c.ID] >= p/1000 && (capped == nil || !capped(c))
	}

	var best choice
	if imp.PMP != nil {
		for _, d := range imp.PMP.Deals {
			if len(d.WSeat) > 0 && !slices.Contains(d.WSeat, seat) {
				continue
			}
			for _, c := range cs {
				if !slices.Contains(c.Deals, d.ID) {
					continue
				}
				p, why := dealPrice(c, d, segs, cats)
				if p <= 0 || p < d.BidFloor || !affordable(c, p) {
					continue
				}
				if p > best.price {
					best = choice{c: c, price: p, dealID: d.ID, why: why}
				}
			}
		}
		if best.price > 0 || imp.PMP.PrivateAuction == 1 {
			return best, best.price > 0
		}
	}

	for _, c := range cs {
		p, why := openPrice(c, segs, cats, at)
		if p <= 0 || p < imp.BidFloor || !affordable(c, p) {
			continue
		}
		if p > best.price {
			best = choice{c: c, price: p, why: why}
		}
	}
	return best, best.price > 0
}
