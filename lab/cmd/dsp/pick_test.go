package main

import (
	"testing"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/openrtb"
)

var u001 = []string{"acquirente-sportivo", "eta-25-34", "geo-milano", "runner", "tifoso-calcio"}

var maglie = campaign{ID: "cmp-maglie", Segments: []string{"tifoso-calcio", "eta-18-24", "eta-25-34"},
	Categories: []string{"sport"}, Sizes: []string{"300x250"}, BaseCPM: 2.40, MaxCPM: 6.50, Budget: 40}

func box(floor float64, pmp *openrtb.PMP) openrtb.Imp {
	return openrtb.Imp{ID: "1", Banner: &openrtb.Banner{W: 300, H: 250}, BidFloor: floor, PMP: pmp}
}

func TestOpenBidUnchangedWithoutDeals(t *testing.T) {
	b, ok := pick("alfa", []campaign{maglie}, nil, nil, box(3, nil), u001, []string{"sport"}, 2)
	if !ok || b.price != 4.56 || b.dealID != "" {
		t.Fatalf("u-001 sul box: cmp-maglie offre 4,56 in open market, ottenuto %+v %v", b, ok)
	}
}

func TestPreferredDealBidsTheAgreedPriceWithoutAudience(t *testing.T) {
	casco := campaign{ID: "cmp-casco", Segments: []string{"appassionato-motori"}, Sizes: []string{"300x250"},
		BaseCPM: 2.60, MaxCPM: 7, Budget: 30, Deals: []string{"PD-CASCO"}}
	pmp := &openrtb.PMP{Deals: []openrtb.Deal{{ID: "PD-CASCO", BidFloor: 2.00, AT: 3, WSeat: []string{"beta"}}}}
	b, ok := pick("beta", []campaign{casco}, nil, nil, box(1, pmp), nil, nil, 2)
	if !ok || b.price != 2.00 || b.dealID != "PD-CASCO" || b.c.ID != "cmp-casco" {
		t.Fatalf("preferred deal: si compra al prezzo concordato anche senza segmenti, ottenuto %+v %v", b, ok)
	}
}

func TestDealReservedToAnotherSeatIsIgnored(t *testing.T) {
	c := maglie
	c.Deals = []string{"PD-X"}
	pmp := &openrtb.PMP{Deals: []openrtb.Deal{{ID: "PD-X", BidFloor: 2.00, AT: 3, WSeat: []string{"beta"}}}}
	b, ok := pick("alfa", []campaign{c}, nil, nil, box(3, pmp), u001, []string{"sport"}, 2)
	if !ok || b.dealID != "" || b.price != 4.56 {
		t.Fatalf("il deal è riservato a beta: alfa resta in open market, ottenuto %+v %v", b, ok)
	}
}

func TestPrivateAuctionBidMustReachTheDealFloor(t *testing.T) {
	c := maglie
	c.Deals = []string{"PMP-SPORT"}
	pmp := &openrtb.PMP{Deals: []openrtb.Deal{{ID: "PMP-SPORT", BidFloor: 5.00, AT: 2}}}
	b, ok := pick("alfa", []campaign{c}, nil, nil, box(3, pmp), u001, []string{"sport"}, 2)
	if !ok || b.dealID != "" {
		t.Fatalf("4,56 non raggiunge il floor del deal (5,00): resta l'offerta open, ottenuto %+v %v", b, ok)
	}
	pmp.Deals[0].BidFloor = 3.50
	b, ok = pick("alfa", []campaign{c}, nil, nil, box(3, pmp), u001, []string{"sport"}, 2)
	if !ok || b.dealID != "PMP-SPORT" || b.price != 4.56 {
		t.Fatalf("4,56 supera il floor 3,50: offerta sul deal, ottenuto %+v %v", b, ok)
	}
}

func TestPrivateOnlyImpressionGetsNoOpenBid(t *testing.T) {
	pmp := &openrtb.PMP{PrivateAuction: 1, Deals: []openrtb.Deal{{ID: "PMP-SPORT", BidFloor: 3.50, AT: 2}}}
	if b, ok := pick("alfa", []campaign{maglie}, nil, nil, box(3, pmp), u001, []string{"sport"}, 2); ok {
		t.Fatalf("private_auction=1 e nessuna campagna nel deal: niente offerta, ottenuto %+v", b)
	}
}

func TestExhaustedBudgetStopsTheDealBidToo(t *testing.T) {
	c := maglie
	c.Deals, c.Budget = []string{"PMP-SPORT"}, 0.001
	pmp := &openrtb.PMP{PrivateAuction: 1, Deals: []openrtb.Deal{{ID: "PMP-SPORT", BidFloor: 3.50, AT: 2}}}
	if b, ok := pick("alfa", []campaign{c}, nil, nil, box(3, pmp), u001, []string{"sport"}, 2); ok {
		t.Fatalf("budget finito: nessuna offerta, nemmeno sul deal, ottenuto %+v", b)
	}
}

func TestFrequencyCapMovesTheBidToTheNextCampaign(t *testing.T) {
	scarpe := campaign{ID: "cmp-scarpe", Segments: []string{"runner"}, Categories: []string{"sport"},
		Sizes: []string{"300x250"}, BaseCPM: 2.20, MaxCPM: 6, Budget: 30}
	capped := func(c campaign) bool { return c.ID == "cmp-maglie" }
	b, ok := pick("alfa", []campaign{maglie, scarpe}, nil, capped, box(1, nil), u001, []string{"sport"}, 2)
	if !ok || b.c.ID != "cmp-scarpe" {
		t.Fatalf("cmp-maglie ha raggiunto il cap per questo lettore: offre cmp-scarpe, ottenuto %+v %v", b, ok)
	}
}

func TestContextAloneIsEnoughWithoutAudience(t *testing.T) {
	auto := campaign{ID: "cmp-auto", Segments: []string{"in-mercato-auto"}, Categories: []string{"motori"},
		Sizes: []string{"300x250"}, BaseCPM: 3.00, MaxCPM: 8, Budget: 40}
	b, ok := pick("alfa", []campaign{maglie, auto}, nil, nil, box(1, nil), nil, []string{"sport", "motori"}, 2)
	if !ok || b.c.ID != "cmp-auto" || b.price != 3.60 {
		t.Fatalf("lettore senza profilo su una pagina motori: cmp-auto a 3,60 col solo contesto, ottenuto %+v %v", b, ok)
	}
}

func TestBrandSuitabilityEscludeLaSezioneAncheNeiDeal(t *testing.T) {
	bibita := campaign{ID: "cmp-brand", Sizes: []string{"300x250"}, BaseCPM: 0.80, MaxCPM: 1.50, Budget: 20,
		Excluded: []string{"motori"}, Deals: []string{"PMP-X"}}
	if _, ok := pick("beta", []campaign{bibita}, nil, nil, box(0.5, nil), nil, []string{"sport", "calcio"}, 2); !ok {
		t.Fatal("sezione calcio ammessa: la campagna run-of-network deve offrire")
	}
	if b, ok := pick("beta", []campaign{bibita}, nil, nil, box(0.5, nil), nil, []string{"sport", "motori"}, 2); ok {
		t.Fatalf("sezione motori esclusa dal marchio: nessuna offerta, ottenuto %+v", b)
	}
	pmp := &openrtb.PMP{Deals: []openrtb.Deal{{ID: "PMP-X", BidFloor: 0.5, AT: 2}}}
	if b, ok := pick("beta", []campaign{bibita}, nil, nil, box(0.5, pmp), nil, []string{"motori"}, 2); ok {
		t.Fatalf("anche in deal la sezione esclusa resta esclusa, ottenuto %+v", b)
	}
}
