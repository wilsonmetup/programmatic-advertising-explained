package openrtb

import "testing"

func TestSourceAccessorsSurviveMissingObjects(t *testing.T) {
	var r BidRequest
	if r.TID() != "" || r.LastSeller() != "" {
		t.Fatal("senza source servono stringhe vuote")
	}
	r.Source = &Source{TID: "opp-1", SChain: &SChain{Nodes: []SChainNode{{ASI: "ssp-a.example"}, {ASI: "exchange-a.example"}}}}
	if r.TID() != "opp-1" || r.LastSeller() != "exchange-a.example" {
		t.Fatalf("tid %q ultimo nodo %q", r.TID(), r.LastSeller())
	}
}
