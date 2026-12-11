package antifrode

import (
	"fmt"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)

func ev(user, typ string, i int, at time.Time) Event {
	return Event{TID: fmt.Sprintf("%s-%d", user, i), Type: typ, UserID: user, Campaign: "cmp", DSP: "alfa", SSP: "ssp-a", Gross: 3, At: at}
}

func feed(d *Detector, evs []Event) []Alert {
	var out []Alert
	for _, e := range evs {
		out = append(out, d.Observe(e)...)
	}
	return out
}

func TestOrdinaryReaderIsNeverFlagged(t *testing.T) {
	var evs []Event
	for i := 0; i < 30; i++ {
		evs = append(evs, ev("u-001", "imp", i, t0.Add(time.Duration(i)*time.Second)))
	}
	evs = append(evs, ev("u-001", "click", 7, t0.Add(8*time.Second)))
	if got := feed(NewDetector(), evs); len(got) != 0 {
		t.Fatalf("lettore normale segnalato: %+v", got)
	}
}

func TestClickFarmIsFlaggedByCTRWithEveryEventOfTheUser(t *testing.T) {
	var evs []Event
	for i := 0; i < 5; i++ {
		at := t0.Add(time.Duration(i) * time.Second)
		evs = append(evs, ev("u-farm", "imp", i, at), ev("u-farm", "click", i, at.Add(10*time.Millisecond)))
	}
	got := feed(NewDetector(), evs)
	if len(got) != 10 {
		t.Fatalf("attesi 10 allarmi (5 impression e 5 clic), avuti %d", len(got))
	}
	for _, a := range got {
		if a.Rule != RuleCTR || a.UserID != "u-farm" {
			t.Errorf("allarme inatteso %+v", a)
		}
	}
}

func TestClickBurstIsFlaggedEvenWithANormalLookingCTR(t *testing.T) {
	var evs []Event
	for i := 0; i < 100; i++ {
		evs = append(evs, ev("u-002", "imp", i, t0.Add(time.Duration(i)*time.Second)))
	}
	for i := 0; i < 10; i++ {
		evs = append(evs, ev("u-002", "click", i, t0.Add(100*time.Second+time.Duration(i)*3*time.Second)))
	}
	got := feed(NewDetector(), evs)
	if len(got) == 0 || got[0].Rule != RuleBurst {
		t.Fatalf("attesa la regola %s, avuti %+v", RuleBurst, got)
	}
}

func TestNineClicksInAMinuteAreNotABurst(t *testing.T) {
	var evs []Event
	for i := 0; i < 100; i++ {
		evs = append(evs, ev("u-003", "imp", i, t0.Add(time.Duration(i)*time.Second)))
	}
	for i := 0; i < 9; i++ {
		evs = append(evs, ev("u-003", "click", i, t0.Add(100*time.Second+time.Duration(i)*time.Second)))
	}
	if got := feed(NewDetector(), evs); len(got) != 0 {
		t.Fatalf("9 clic su 100 impression segnalati: %+v", got[0])
	}
}

func TestAnonymousTrafficIsNotProfiled(t *testing.T) {
	var evs []Event
	for i := 0; i < 10; i++ {
		evs = append(evs, ev("", "imp", i, t0), ev("", "click", i, t0))
	}
	if got := feed(NewDetector(), evs); len(got) != 0 {
		t.Fatalf("traffico anonimo segnalato: %d", len(got))
	}
}

func TestReplayedEventsDoNotDuplicateAlerts(t *testing.T) {
	var evs []Event
	for i := 0; i < 5; i++ {
		evs = append(evs, ev("u-farm", "imp", i, t0), ev("u-farm", "click", i, t0))
	}
	d := NewDetector()
	first := feed(d, evs)
	again := feed(d, evs)
	if len(first) != 10 || len(again) != 0 {
		t.Fatalf("primo giro %d allarmi, rilettura %d (attesi 10 e 0)", len(first), len(again))
	}
	ids := map[string]bool{}
	for _, a := range first {
		if ids[a.ID] {
			t.Fatalf("id ripetuto %s", a.ID)
		}
		ids[a.ID] = true
	}
}

func TestOldActivityLeavesTheWindow(t *testing.T) {
	var evs []Event
	for i := 0; i < 4; i++ {
		evs = append(evs, ev("u-004", "imp", i, t0), ev("u-004", "click", i, t0))
	}
	for i := 4; i < 30; i++ {
		evs = append(evs, ev("u-004", "imp", i, t0.Add(11*time.Minute)))
	}
	evs = append(evs, ev("u-004", "click", 99, t0.Add(11*time.Minute)))
	if got := feed(NewDetector(), evs); len(got) != 0 {
		t.Fatalf("clic di 11 minuti prima ancora contati: %+v", got[0])
	}
}
