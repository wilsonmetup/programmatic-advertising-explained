package main

import (
	"testing"
	"time"
)

func TestDuplicatesSeparateVariationFromReplication(t *testing.T) {
	d := newDuplicates(time.Minute)
	t0 := time.Unix(1_000_000, 0)
	d.observe("opp-1", "exchange-a.example", t0)
	d.observe("opp-1", "exchange-b.example", t0)
	d.observe("opp-1", "exchange-c.example", t0)
	d.observe("opp-1", "exchange-a.example", t0)
	d.observe("opp-2", "exchange-a.example", t0)

	s := d.stats()
	if s.Requests != 5 || s.Opportunities != 2 {
		t.Fatalf("richieste %d opportunità %d, attese 5 e 2", s.Requests, s.Opportunities)
	}
	if s.Variations != 2 || s.Replications != 1 {
		t.Fatalf("variazioni %d repliche %d, attese 2 e 1", s.Variations, s.Replications)
	}
	if s.ByPaths[3] != 1 || s.ByPaths[1] != 1 {
		t.Fatalf("opportunità per numero di percorsi %v, attese {1:1, 3:1}", s.ByPaths)
	}
}

func TestDuplicatesWithoutTIDCannotBeRecognised(t *testing.T) {
	d := newDuplicates(time.Minute)
	t0 := time.Unix(1_000_000, 0)
	d.observe("", "exchange-a.example", t0)
	d.observe("", "exchange-a.example", t0)
	s := d.stats()
	if s.WithoutTID != 2 || s.Requests != 2 || s.Opportunities != 0 || s.Replications != 0 {
		t.Fatalf("senza tid: %+v", s)
	}
}

func TestDuplicatesForgetOpportunitiesOutsideTheWindow(t *testing.T) {
	d := newDuplicates(time.Minute)
	t0 := time.Unix(1_000_000, 0)
	d.observe("opp-1", "exchange-a.example", t0)
	d.observe("opp-1", "exchange-a.example", t0.Add(2*time.Minute))
	s := d.stats()
	if s.Replications != 0 {
		t.Fatalf("la stessa opportunità dopo la finestra non è una replica: %+v", s)
	}
	if s.Requests != 2 || s.Opportunities != 2 {
		t.Fatalf("i totali restano cumulativi: %+v", s)
	}
}
