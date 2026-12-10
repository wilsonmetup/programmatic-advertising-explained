// SSP: trasforma la pagina vista in una bid request (floor, deal, primo nodo della schain), la porta al suo Ad Exchange e trattiene la commissione.
package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/httpx"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/inventory"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/openrtb"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/supply"
)

var deals = map[string]map[string]*openrtb.PMP{
	"ssp-a": {"box": {Deals: []openrtb.Deal{{ID: "PMP-SPORT-A", BidFloor: 3.50, BidFloorCur: "EUR", AT: 2, WSeat: []string{"alfa", "beta"}}}}},
	"ssp-b": {"mobile": {Deals: []openrtb.Deal{{ID: "PD-CASCO-B", BidFloor: 2.00, BidFloorCur: "EUR", AT: openrtb.DealFixedPrice, WSeat: []string{"beta"}}}}},
}

var accounts = map[string]supply.Seller{
	"ssp-a": {SellerID: "pub-gz-a", SellerType: "PUBLISHER", Name: "Gazzetta Locale", Domain: "gazzetta.local"},
	"ssp-b": {SellerID: "pub-gz-b", SellerType: "PUBLISHER", Name: "Gazzetta Locale", Domain: "gazzetta.local"},
	"ssp-c": {SellerID: "res-77", SellerType: "INTERMEDIARY", Name: "Rete Sport Rivendite", Domain: "retesport.example"},
	"ssp-x": {SellerID: "pub-gz-x", SellerType: "PUBLISHER", Name: "Gazzetta Locale", Domain: "gazzetta.local"},
}

type adResult struct {
	ID        string               `json:"id"`
	TID       string               `json:"tid"`
	SSP       string               `json:"ssp"`
	Venduto   bool                 `json:"venduto"`
	Sito      string               `json:"sito"`
	Slot      string               `json:"slot"`
	Formato   string               `json:"formato"`
	Utente    string               `json:"utente"`
	Consenso  bool                 `json:"consenso"`
	Sezione   string               `json:"sezione,omitempty"`
	IDUtente  string               `json:"id_utente,omitempty"`
	Sync      bool                 `json:"sincronizzato"`
	FloorCPM  float64              `json:"floor_cpm"`
	DSP       string               `json:"dsp,omitempty"`
	Campagna  string               `json:"campagna,omitempty"`
	Deal      string               `json:"deal,omitempty"`
	PrezzoCPM float64              `json:"prezzo_cpm,omitempty"`
	NettoCPM  float64              `json:"netto_cpm,omitempty"`
	Fee       float64              `json:"fee"`
	BURL      string               `json:"burl,omitempty"`
	Annuncio  string               `json:"annuncio"`
	AstaMs    float64              `json:"asta_ms"`
	TotaleMs  float64              `json:"totale_ms"`
	Asta      *openrtb.ResponseExt `json:"asta,omitempty"`
}

func main() {
	name := httpx.Env("SSP_NAME", "ssp-a")
	exchange := httpx.Env("EXCHANGE_URL", "http://localhost:8080") + "/openrtb2/auction"
	tmax := httpx.EnvInt("TMAX_MS", 100)
	syncRate := httpx.EnvInt("SYNC_RATE", 100)
	fee, err := strconv.ParseFloat(httpx.Env("FEE", "0.10"), 64)
	if err != nil || fee < 0 || fee >= 1 {
		log.Fatalf("[%s] FEE deve essere una frazione fra 0 e 1, ricevuto %q", name, httpx.Env("FEE", ""))
	}
	var seq atomic.Int64
	prefix := fmt.Sprintf("%s-%05x", name, time.Now().Unix()%0xfffff)
	log.Printf("[%s] exchange %s, commissione %.0f%%, cookie sync %d%%, deal %v", name, exchange, fee*100, syncRate, deals[name])

	mux := http.NewServeMux()
	account, ok := accounts[name]
	if !ok {
		log.Fatalf("[%s] nessun account venditore per questa SSP", name)
	}
	mux.HandleFunc("GET /sellers.json", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, supply.SellersJSON{Version: "1.0", Sellers: []supply.Seller{account}})
	})
	mux.HandleFunc("GET /ad", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		q := r.URL.Query()
		st, sl, err := inventory.Lookup(q.Get("site"), q.Get("slot"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		id := fmt.Sprintf("%s-%06d", prefix, seq.Add(1))
		reader, consent, section := q.Get("user"), q.Get("consent") != "0", inventory.Section(q.Get("section"))
		user := &openrtb.User{Consent: openrtb.ConsentDenied}
		if consent {
			user = &openrtb.User{ID: localUserID(name, reader), Consent: openrtb.ConsentGranted}
			if synced(name, reader, syncRate) {
				user.BuyerUID = reader
			}
		}
		site := &openrtb.Site{ID: st.Domain, Domain: st.Domain, Cat: st.Cat, Page: "http://" + st.Domain + "/"}
		if section != "" {
			site.Page += "?sezione=" + section
			site.Content = &openrtb.Content{Title: "Gazzetta Locale · " + section, Cat: []string{section}, Keywords: section}
		}
		tid, finalDecision := q.Get("tid"), q.Get("tid") == ""
		if finalDecision {
			tid = id
		}
		req := openrtb.BidRequest{
			ID:     id,
			TMax:   tmax,
			Cur:    []string{"EUR"},
			Source: &openrtb.Source{TID: tid, SChain: &openrtb.SChain{Ver: "1.0", Complete: 1,
				Nodes: []openrtb.SChainNode{{ASI: name + ".example", SID: account.SellerID, HP: 1}}}},
			Imp: []openrtb.Imp{{
				ID: "1", TagID: st.Domain + "/" + q.Get("slot"), PMP: deals[name][q.Get("slot")],
				Banner: &openrtb.Banner{W: sl.W, H: sl.H}, BidFloor: sl.Floor, BidFloorCur: "EUR",
			}},
			Site:   site,
			User:   user,
			Regs:   &openrtb.Regs{GDPR: 1},
			Device: &openrtb.Device{UA: userAgent(r), Geo: &openrtb.Geo{Country: "ITA"}},
		}

		ctx, cancel := context.WithTimeout(r.Context(), time.Duration(tmax+30)*time.Millisecond)
		defer cancel()
		var resp openrtb.BidResponse
		out := adResult{ID: id, TID: tid, SSP: name, Sito: st.Domain, Slot: q.Get("slot"), Formato: sl.Size(),
			Utente: reader, Consenso: consent, Sezione: section, IDUtente: user.ID, Sync: user.BuyerUID != "", FloorCPM: sl.Floor, Fee: fee}
		auctionStart := time.Now()
		status, err := httpx.PostJSON(ctx, exchange, req, &resp)
		out.AstaMs = httpx.Ms(time.Since(auctionStart))
		if err == nil && status == http.StatusOK {
			out.Asta = resp.Ext
		}
		if err == nil && status == http.StatusOK && len(resp.SeatBid) > 0 && len(resp.SeatBid[0].Bid) > 0 {
			b := resp.SeatBid[0].Bid[0]
			out.Venduto, out.DSP, out.Campagna, out.Deal, out.PrezzoCPM, out.Annuncio = true, resp.SeatBid[0].Seat, b.CID, b.DealID, b.Price, b.AdM
			out.NettoCPM = math.Round(b.Price*(1-fee)*100) / 100
			out.BURL = b.BURL
			if finalDecision && b.BURL != "" {
				go httpx.Notify(b.BURL, "billing notice")
			}
		} else {
			out.Annuncio = inventory.HouseAd(sl)
		}
		out.TotaleMs = httpx.Ms(time.Since(start))
		w.Header().Set("Cache-Control", "no-store")
		httpx.WriteJSON(w, http.StatusOK, out)
	})
	httpx.Serve(name, httpx.Env("ADDR", ":8081"), mux)
}

func userAgent(r *http.Request) string {
	if ua := r.URL.Query().Get("ua"); ua != "" {
		return ua
	}
	return r.UserAgent()
}
