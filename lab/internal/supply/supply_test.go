package supply

import (
	"testing"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/openrtb"
)

const gazzettaAds = `# ads.txt di gazzetta.local
ssp-a.example, pub-gz-a, DIRECT
SSP-B.example ,pub-gz-b, direct, f08c47fec0942fa0
ssp-c.example, res-77, RESELLER

riga rotta senza virgole
contact=adops@gazzetta.local
`

func dir() Directory {
	return Directory{
		AdsTxt: map[string]AdsTxt{"gazzetta.local": ParseAdsTxt(gazzettaAds)},
		Sellers: map[string]SellersJSON{
			"ssp-a.example":      {Sellers: []Seller{{SellerID: "pub-gz-a", SellerType: "PUBLISHER", Domain: "gazzetta.local"}}},
			"ssp-c.example":      {Sellers: []Seller{{SellerID: "res-77", SellerType: "INTERMEDIARY"}}},
			"ssp-x.example":      {Sellers: []Seller{{SellerID: "pub-gz-x", SellerType: "PUBLISHER", Domain: "gazzetta.local"}}},
			"exchange-a.example": {Sellers: []Seller{{SellerID: "ssp-a", SellerType: "INTERMEDIARY"}, {SellerID: "ssp-x", SellerType: "INTERMEDIARY"}}},
			"exchange-c.example": {Sellers: []Seller{{SellerID: "ssp-c", SellerType: "INTERMEDIARY"}}},
		},
	}
}

func chain(nodes ...string) *openrtb.SChain {
	sc := &openrtb.SChain{Ver: "1.0", Complete: 1}
	for i := 0; i+1 < len(nodes); i += 2 {
		sc.Nodes = append(sc.Nodes, openrtb.SChainNode{ASI: nodes[i], SID: nodes[i+1], HP: 1})
	}
	return sc
}

func request(domain, ua string, sc *openrtb.SChain) openrtb.BidRequest {
	return openrtb.BidRequest{
		Site:   &openrtb.Site{Domain: domain},
		Device: &openrtb.Device{UA: ua},
		Source: &openrtb.Source{TID: "t1", SChain: sc},
	}
}

const human = "Mozilla/5.0 (Macintosh) Gazzetta lab"

func TestParseAdsTxtTieneSoloLeRigheValideENormalizza(t *testing.T) {
	a := ParseAdsTxt(gazzettaAds)
	if len(a) != 3 {
		t.Fatalf("righe valide = %d, attese 3: %+v", len(a), a)
	}
	if rel, ok := a.Lookup("ssp-b.example", "pub-gz-b"); !ok || rel != Direct {
		t.Fatalf("ssp-b con maiuscole e spazi: rel=%q ok=%v, atteso DIRECT", rel, ok)
	}
	if !a.HasDirect() {
		t.Fatal("ci sono venditori DIRECT")
	}
	if ParseAdsTxt("ssp-c.example, res-77, RESELLER").HasDirect() {
		t.Fatal("solo RESELLER: HasDirect deve essere falso")
	}
}

func TestFilieraAutorizzataPassaConLaRelazioneDichiarata(t *testing.T) {
	v := dir().Screen(request("gazzetta.local", human, chain("ssp-a.example", "pub-gz-a", "exchange-a.example", "ssp-a")), false)
	if !v.OK || v.Relationship != Direct {
		t.Fatalf("verdetto %+v, atteso OK DIRECT", v)
	}
	v = dir().Screen(request("gazzetta.local", human, chain("ssp-c.example", "res-77", "exchange-c.example", "ssp-c")), false)
	if !v.OK || v.Relationship != Reseller {
		t.Fatalf("verdetto %+v, atteso OK RESELLER", v)
	}
}

func TestSpoofingVenditoreNonInAdsTxt(t *testing.T) {
	v := dir().Screen(request("gazzetta.local", human, chain("ssp-x.example", "pub-gz-x", "exchange-a.example", "ssp-x")), false)
	if v.OK || v.Reason != NotAuthorized {
		t.Fatalf("verdetto %+v, atteso %s: sellers.json di ssp-x si dichiara editore, ma l'editore non lo autorizza", v, NotAuthorized)
	}
}

func TestCatenaMancanteIncompletaONodoNonVerificabile(t *testing.T) {
	cases := []struct {
		name string
		req  openrtb.BidRequest
		want string
	}{
		{"senza schain", request("gazzetta.local", human, nil), NoChain},
		{"complete=0", request("gazzetta.local", human, &openrtb.SChain{Complete: 0, Nodes: chain("ssp-a.example", "pub-gz-a").Nodes}), Incomplete},
		{"sito senza ads.txt", request("altro.local", human, chain("ssp-a.example", "pub-gz-a")), NoAdsTxt},
		{"exchange sconosciuto", request("gazzetta.local", human, chain("ssp-a.example", "pub-gz-a", "exchange-z.example", "ssp-a")), Unverifiable},
		{"sid assente da sellers.json", request("gazzetta.local", human, chain("ssp-a.example", "pub-gz-a", "exchange-c.example", "ssp-a")), Unverifiable},
	}
	for _, c := range cases {
		if v := dir().Screen(c.req, false); v.OK || v.Reason != c.want {
			t.Errorf("%s: verdetto %+v, atteso %s", c.name, v, c.want)
		}
	}
}

func TestGIVTBotDichiaratiFermatiPrimaDiTutto(t *testing.T) {
	for _, ua := range []string{"Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)", "AhrefsBot/7.0", "Baiduspider", "SomeCrawler/1.0"} {
		if !GIVT(ua) {
			t.Errorf("%q è un bot dichiarato", ua)
		}
	}
	for _, ua := range []string{human, "", "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) Mobile/15E148"} {
		if GIVT(ua) {
			t.Errorf("%q non è un bot dichiarato", ua)
		}
	}
	v := dir().Screen(request("gazzetta.local", "Googlebot/2.1", chain("ssp-a.example", "pub-gz-a", "exchange-a.example", "ssp-a")), false)
	if v.OK || v.Reason != InvalidTraffic {
		t.Fatalf("verdetto %+v, atteso %s anche su filiera valida", v, InvalidTraffic)
	}
}

func TestSPOScartaIlRivenditoreSeLEditoreHaVenditoriDiretti(t *testing.T) {
	reseller := request("gazzetta.local", human, chain("ssp-c.example", "res-77", "exchange-c.example", "ssp-c"))
	if v := dir().Screen(reseller, true); v.OK || v.Reason != SupplyPath {
		t.Fatalf("SPO attiva: verdetto %+v, atteso %s", v, SupplyPath)
	}
	direct := request("gazzetta.local", human, chain("ssp-a.example", "pub-gz-a", "exchange-a.example", "ssp-a"))
	if v := dir().Screen(direct, true); !v.OK {
		t.Fatalf("SPO attiva sul percorso diretto: verdetto %+v, atteso OK", v)
	}
	d := dir()
	d.AdsTxt["gazzetta.local"] = ParseAdsTxt("ssp-c.example, res-77, RESELLER")
	if v := d.Screen(reseller, true); !v.OK {
		t.Fatalf("senza venditori diretti il rivenditore resta l'unico percorso: verdetto %+v", v)
	}
}
