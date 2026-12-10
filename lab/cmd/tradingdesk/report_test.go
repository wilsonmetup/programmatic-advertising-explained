package main

import (
	"testing"
	"time"
)

func TestReportComputesCPAAndROASFromConversions(t *testing.T) {
	c := Campaign{ID: "cmp-x", Budget: 100, Spent: 10, Wins: 2000, Clicks: 20, Conversions: 5, Revenue: 600}
	r := reportRow(c, time.Now())
	if r.CPA != "2.00" || r.ROAS != "60.00" || r.CTR != "1.00" {
		t.Fatalf("spesa 10 €, 5 conversioni da 600 €, 20 clic su 2000: CPA 2, ROAS 60x, CTR 1%%; ottenuto %+v", r)
	}
	if empty := reportRow(Campaign{ID: "cmp-y"}, time.Now()); empty.CPA != "-" || empty.ROAS != "-" || empty.CTR != "-" {
		t.Fatalf("senza dati i KPI non si inventano: ottenuto %+v", empty)
	}
}

func TestReportFlagsPacing(t *testing.T) {
	start := time.Unix(1_000_000, 0)
	at := start.Add(50 * time.Second)
	c := Campaign{ID: "cmp-x", Budget: 10, Pacing: "even", FlightSeconds: 100, Start: start}
	for spent, want := range map[float64]string{5.0: "in linea", 7.0: "overpacing", 3.0: "underpacing"} {
		c.Spent = spent
		if got := reportRow(c, at).Rhythm; got != want {
			t.Fatalf("speso %.2f su un bersaglio di 5: atteso %s, ottenuto %s", spent, want, got)
		}
	}
}
