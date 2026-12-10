package main

import (
	"fmt"
	"testing"
)

func TestEachSSPSeesItsOwnStableUserID(t *testing.T) {
	a1, a2, b := localUserID("ssp-a", "u-001"), localUserID("ssp-a", "u-001"), localUserID("ssp-b", "u-001")
	if a1 != a2 {
		t.Fatalf("lo stesso lettore deve avere sempre lo stesso id per la stessa SSP: %s contro %s", a1, a2)
	}
	if a1 == b || a1 == "u-001" || b == "u-001" {
		t.Fatalf("ogni SSP ha il suo cookie, diverso dall'id della DMP: a=%s b=%s", a1, b)
	}
	if localUserID("ssp-a", "") != "" {
		t.Fatalf("senza lettore non si inventa un id")
	}
}

func TestCookieSyncSucceedsAtTheConfiguredRate(t *testing.T) {
	if synced("ssp-a", "u-001", 0) || !synced("ssp-a", "u-001", 100) {
		t.Fatalf("match rate 0: mai sincronizzato; 100: sempre")
	}
	n := 0
	for i := 0; i < 2000; i++ {
		if synced("ssp-c", fmt.Sprintf("u-%04d", i), 40) {
			n++
		}
	}
	if n < 700 || n > 900 {
		t.Fatalf("match rate 40%% su 2000 lettori: attesi circa 800 sincronizzati, ottenuti %d", n)
	}
}
