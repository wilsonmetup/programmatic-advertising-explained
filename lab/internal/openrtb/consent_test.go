package openrtb

import "testing"

func TestPersonalisationNeedsConsentWhenGDPRApplies(t *testing.T) {
	cases := []struct {
		name string
		req  BidRequest
		want bool
	}{
		{"gdpr e consenso dato", BidRequest{Regs: &Regs{GDPR: 1}, User: &User{ID: "a-1", Consent: ConsentGranted}}, true},
		{"gdpr e consenso negato", BidRequest{Regs: &Regs{GDPR: 1}, User: &User{ID: "a-1", Consent: ConsentDenied}}, false},
		{"gdpr senza stringa di consenso", BidRequest{Regs: &Regs{GDPR: 1}, User: &User{ID: "a-1"}}, false},
		{"gdpr senza utente", BidRequest{Regs: &Regs{GDPR: 1}}, false},
		{"fuori dal gdpr", BidRequest{User: &User{ID: "a-1"}}, true},
	}
	for _, c := range cases {
		if got := c.req.Personalised(); got != c.want {
			t.Fatalf("%s: atteso %v, ottenuto %v", c.name, c.want, got)
		}
	}
}

func TestContextCategoriesJoinSiteAndPageContent(t *testing.T) {
	req := BidRequest{Site: &Site{Cat: []string{"sport"}, Content: &Content{Cat: []string{"motori", "sport"}}}}
	got := req.ContextCategories()
	if len(got) != 2 || got[0] != "sport" || got[1] != "motori" {
		t.Fatalf("categorie del sito più quelle della pagina, senza doppioni: ottenuto %v", got)
	}
}
