package main

import (
	"testing"
	"time"
)

func TestEventsAreCountedOncePerOpportunity(t *testing.T) {
	e := newEvents(time.Minute)
	t0 := time.Unix(1_000_000, 0)
	e.served("opp-1", served{burl: "http://dsp/bill", campaign: "cmp-x"}, t0)

	s, ok := e.accept("opp-1", EventImpression, t0.Add(time.Second))
	if !ok || s.burl != "http://dsp/bill" {
		t.Fatalf("la prima impression va accettata e porta la billing notice, ottenuto %+v %v", s, ok)
	}
	if _, ok := e.accept("opp-1", EventImpression, t0.Add(2*time.Second)); ok {
		t.Fatalf("una seconda impression sulla stessa opportunità è un duplicato: niente doppia fatturazione")
	}
	if _, ok := e.accept("opp-1", EventView, t0.Add(3*time.Second)); !ok {
		t.Fatalf("la viewability dopo l'impression va accettata")
	}
}

func TestEventsNeedAServedOpportunityAndAnImpressionFirst(t *testing.T) {
	e := newEvents(time.Minute)
	t0 := time.Unix(1_000_000, 0)
	if _, ok := e.accept("sconosciuta", EventImpression, t0); ok {
		t.Fatalf("un evento su un'opportunità mai servita non vale")
	}
	e.served("opp-2", served{}, t0)
	if _, ok := e.accept("opp-2", EventClick, t0); ok {
		t.Fatalf("un clic senza impression non vale")
	}
	if _, ok := e.accept("opp-2", EventImpression, t0.Add(2*time.Minute)); ok {
		t.Fatalf("oltre la finestra l'opportunità è scaduta")
	}
}
