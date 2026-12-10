package main

import (
	"testing"
	"time"
)

func TestFrequencyCountsOnlyInsideTheWindow(t *testing.T) {
	f := newFrequency()
	t0 := time.Unix(1_000_000, 0)
	f.add("u-001", "cmp-maglie", t0)
	f.add("u-001", "cmp-maglie", t0.Add(30*time.Second))
	f.add("u-002", "cmp-maglie", t0)
	if n := f.count("u-001", "cmp-maglie", t0.Add(40*time.Second), time.Minute); n != 2 {
		t.Fatalf("due impression di u-001 nell'ultimo minuto, ottenute %d", n)
	}
	if n := f.count("u-001", "cmp-maglie", t0.Add(80*time.Second), time.Minute); n != 1 {
		t.Fatalf("dopo 80 s la prima è uscita dalla finestra, ottenute %d", n)
	}
	if n := f.count("u-001", "cmp-auto", t0, time.Minute); n != 0 {
		t.Fatalf("il conteggio è per campagna, ottenute %d", n)
	}
}
