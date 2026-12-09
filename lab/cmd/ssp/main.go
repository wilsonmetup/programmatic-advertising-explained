// SSP: trasforma la pagina vista da un utente in una bid request con il floor dell'editore e la porta all'Ad Exchange.
package main

import (
	"context"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/httpx"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/openrtb"
)

type slot struct {
	W, H  int
	Floor float64
}

type site struct {
	Domain string
	Cat    []string
	Slots  map[string]slot
}

var inventory = map[string]site{
	"gazzetta.local": {"gazzetta.local", []string{"sport"}, map[string]slot{
		"top":    {728, 90, 1.00},
		"box":    {300, 250, 3.00},
		"box2":   {300, 250, 1.20},
		"mobile": {320, 50, 0.50},
	}},
}

type adResult struct {
	ID        string               `json:"id"`
	Venduto   bool                 `json:"venduto"`
	Sito      string               `json:"sito"`
	Slot      string               `json:"slot"`
	Formato   string               `json:"formato"`
	Utente    string               `json:"utente"`
	FloorCPM  float64              `json:"floor_cpm"`
	DSP       string               `json:"dsp,omitempty"`
	Campagna  string               `json:"campagna,omitempty"`
	PrezzoCPM float64              `json:"prezzo_cpm,omitempty"`
	Annuncio  string               `json:"annuncio"`
	AstaMs    float64              `json:"asta_ms"`
	TotaleMs  float64              `json:"totale_ms"`
	Asta      *openrtb.ResponseExt `json:"asta,omitempty"`
}

func main() {
	exchange := httpx.Env("EXCHANGE_URL", "http://localhost:8080") + "/openrtb2/auction"
	tmax := httpx.EnvInt("TMAX_MS", 100)
	var seq atomic.Int64
	prefix := fmt.Sprintf("req-%05x", time.Now().Unix()%0xfffff)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ad", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		q := r.URL.Query()
		st, ok := inventory[q.Get("site")]
		if !ok {
			http.Error(w, "sito non in inventario", http.StatusNotFound)
			return
		}
		sl, ok := st.Slots[q.Get("slot")]
		if !ok {
			http.Error(w, "slot non in inventario", http.StatusNotFound)
			return
		}
		id := fmt.Sprintf("%s-%06d", prefix, seq.Add(1))
		req := openrtb.BidRequest{
			ID:   id,
			TMax: tmax,
			Cur:  []string{"EUR"},
			Imp: []openrtb.Imp{{
				ID: "1", TagID: st.Domain + "/" + q.Get("slot"),
				Banner: &openrtb.Banner{W: sl.W, H: sl.H}, BidFloor: sl.Floor, BidFloorCur: "EUR",
			}},
			Site:   &openrtb.Site{ID: st.Domain, Domain: st.Domain, Cat: st.Cat, Page: "http://" + st.Domain + "/"},
			User:   &openrtb.User{ID: q.Get("user")},
			Device: &openrtb.Device{Geo: &openrtb.Geo{Country: "ITA"}},
		}

		ctx, cancel := context.WithTimeout(r.Context(), time.Duration(tmax+30)*time.Millisecond)
		defer cancel()
		var resp openrtb.BidResponse
		out := adResult{ID: id, Sito: st.Domain, Slot: q.Get("slot"), Formato: fmt.Sprintf("%dx%d", sl.W, sl.H),
			Utente: q.Get("user"), FloorCPM: sl.Floor}
		auctionStart := time.Now()
		status, err := httpx.PostJSON(ctx, exchange, req, &resp)
		out.AstaMs = httpx.Ms(time.Since(auctionStart))
		if err == nil && status == http.StatusOK {
			out.Asta = resp.Ext
		}
		if err == nil && status == http.StatusOK && len(resp.SeatBid) > 0 && len(resp.SeatBid[0].Bid) > 0 {
			b := resp.SeatBid[0].Bid[0]
			out.Venduto, out.DSP, out.Campagna, out.PrezzoCPM, out.Annuncio = true, resp.SeatBid[0].Seat, b.CID, b.Price, b.AdM
		} else {
			out.Annuncio = fmt.Sprintf(`<div class="ad house" style="box-sizing:border-box;width:%dpx;height:%dpx;background:#f4c9d6;color:#16161a;font:14px/1.3 Georgia,serif;padding:10px 12px;display:flex;flex-direction:column;justify-content:center">`+
				`<strong>Gazzetta Locale</strong><span>Abbonati: tutto lo sport, senza pubblicità</span><small style="font-family:system-ui;opacity:.7">annuncio della casa · impression invenduta</small></div>`, sl.W, sl.H)
		}
		out.TotaleMs = httpx.Ms(time.Since(start))
		w.Header().Set("Cache-Control", "no-store")
		httpx.WriteJSON(w, http.StatusOK, out)
	})
	httpx.Serve("ssp", httpx.Env("ADDR", ":8081"), mux)
}
