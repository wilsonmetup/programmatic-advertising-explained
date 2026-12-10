// Verifiche di filiera lato compratore: ads.txt dell'editore, sellers.json dei sistemi, schain della richiesta, bot dichiarati, SPO.
package supply

import (
	"strings"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/openrtb"
)

const (
	Direct   = "DIRECT"
	Reseller = "RESELLER"

	NoChain        = "schain_assente"
	Incomplete     = "catena_incompleta"
	NoAdsTxt       = "ads_txt_assente"
	NotAuthorized  = "non_autorizzato"
	Unverifiable   = "nodo_non_verificabile"
	InvalidTraffic = "givt"
	SupplyPath     = "spo"
)

type Line struct {
	Domain       string `json:"dominio"`
	SellerID     string `json:"account"`
	Relationship string `json:"relazione"`
}

type AdsTxt []Line

type Seller struct {
	SellerID   string `json:"seller_id"`
	SellerType string `json:"seller_type"`
	Name       string `json:"name,omitempty"`
	Domain     string `json:"domain,omitempty"`
}

type SellersJSON struct {
	Version string   `json:"version"`
	Sellers []Seller `json:"sellers"`
}

type Directory struct {
	AdsTxt  map[string]AdsTxt
	Sellers map[string]SellersJSON
}

type Verdict struct {
	OK           bool   `json:"ok"`
	Reason       string `json:"motivo,omitempty"`
	Relationship string `json:"relazione,omitempty"`
}

func ParseAdsTxt(text string) AdsTxt {
	var out AdsTxt
	for _, raw := range strings.Split(text, "\n") {
		line, _, _ := strings.Cut(raw, "#")
		f := strings.Split(line, ",")
		if len(f) < 3 {
			continue
		}
		rel := strings.ToUpper(strings.TrimSpace(f[2]))
		if rel != Direct && rel != Reseller {
			continue
		}
		out = append(out, Line{Domain: strings.ToLower(strings.TrimSpace(f[0])), SellerID: strings.TrimSpace(f[1]), Relationship: rel})
	}
	return out
}

func (a AdsTxt) Lookup(asi, sid string) (string, bool) {
	for _, l := range a {
		if l.Domain == strings.ToLower(asi) && l.SellerID == sid {
			return l.Relationship, true
		}
	}
	return "", false
}

func (a AdsTxt) HasDirect() bool {
	for _, l := range a {
		if l.Relationship == Direct {
			return true
		}
	}
	return false
}

func (s SellersJSON) Has(sid string) bool {
	for _, x := range s.Sellers {
		if x.SellerID == sid {
			return true
		}
	}
	return false
}

var bots = []string{"bot", "crawler", "spider", "slurp"}

func GIVT(ua string) bool {
	ua = strings.ToLower(ua)
	for _, b := range bots {
		if strings.Contains(ua, b) {
			return true
		}
	}
	return false
}

func (d Directory) Screen(req openrtb.BidRequest, spo bool) Verdict {
	if req.Device != nil && GIVT(req.Device.UA) {
		return Verdict{Reason: InvalidTraffic}
	}
	if req.Source == nil || req.Source.SChain == nil || len(req.Source.SChain.Nodes) == 0 {
		return Verdict{Reason: NoChain}
	}
	sc := req.Source.SChain
	if sc.Complete != 1 {
		return Verdict{Reason: Incomplete}
	}
	domain := ""
	if req.Site != nil {
		domain = strings.ToLower(req.Site.Domain)
	}
	ads, ok := d.AdsTxt[domain]
	if !ok {
		return Verdict{Reason: NoAdsTxt}
	}
	rel, ok := ads.Lookup(sc.Nodes[0].ASI, sc.Nodes[0].SID)
	if !ok {
		return Verdict{Reason: NotAuthorized}
	}
	for _, n := range sc.Nodes {
		if s, ok := d.Sellers[strings.ToLower(n.ASI)]; !ok || !s.Has(n.SID) {
			return Verdict{Reason: Unverifiable, Relationship: rel}
		}
	}
	if spo && rel == Reseller && ads.HasDirect() {
		return Verdict{Reason: SupplyPath, Relationship: rel}
	}
	return Verdict{OK: true, Relationship: rel}
}
