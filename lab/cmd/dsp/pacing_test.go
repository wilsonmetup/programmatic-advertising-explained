package main

import (
	"testing"
	"time"
)

func TestEvenPacingFollowsTheLinearTarget(t *testing.T) {
	start := time.Unix(1_000_000, 0)
	c := campaign{ID: "cmp-phone", Budget: 10, Pacing: "even", FlightSeconds: 100, Start: start}
	at := start.Add(50 * time.Second)
	if !paced(c, 5.05, at) {
		t.Fatalf("a metà volo il bersaglio è 5 €: 5,05 sta nella tolleranza dell'1%% del budget")
	}
	if paced(c, 5.20, at) {
		t.Fatalf("5,20 € a metà volo è overpacing: la DSP deve frenare")
	}
	if !paced(c, 9.95, start.Add(10*time.Minute)) {
		t.Fatalf("a volo finito il bersaglio è tutto il budget")
	}
}

func TestASAPAndUnscheduledCampaignsAreNeverThrottled(t *testing.T) {
	start := time.Unix(1_000_000, 0)
	if !paced(campaign{Budget: 10, Pacing: "asap", FlightSeconds: 100, Start: start}, 9, start.Add(time.Second)) {
		t.Fatalf("asap: spende appena può")
	}
	if !paced(campaign{Budget: 10, Pacing: "even"}, 9, start) {
		t.Fatalf("senza volo definito non c'è bersaglio da rispettare")
	}
}
