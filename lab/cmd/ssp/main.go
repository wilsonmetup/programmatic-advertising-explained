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
	"corriamo.it":   {"corriamo.it", []string{"sport"}, map[string]slot{"top": {728, 90, 1.00}, "box": {300, 250, 1.50}}},
	"motorinews.it": {"motorinews.it", []string{"motori"}, map[string]slot{"top": {728, 90, 1.20}, "box": {300, 250, 1.80}}},
	"partiamo.it":   {"partiamo.it", []string{"viaggi"}, map[string]slot{"box": {300, 250, 1.20}, "mobile": {320, 50, 0.60}}},
	"techlab.it":    {"techlab.it", []string{"tech"}, map[string]slot{"top": {728, 90, 1.00}, "mobile": {320, 50, 0.50}}},
	"borsaoggi.it":  {"borsaoggi.it", []string{"finanza"}, map[string]slot{"top": {728, 90, 2.00}, "box": {300, 250, 2.50}}},
	"quotidiano.it": {"quotidiano.it", nil, map[string]slot{"top": {728, 90, 0.70}, "box": {300, 250, 0.90}, "mobile": {320, 50, 0.40}}},
}

type adResult struct {
	Venduto   bool    `json:"venduto"`
	Sito      string  `json:"sito"`
	Slot      string  `json:"slot"`
	Utente    string  `json:"utente"`
	FloorCPM  float64 `json:"floor_cpm"`
	DSP       string  `json:"dsp,omitempty"`
	Campagna  string  `json:"campagna,omitempty"`
	PrezzoCPM float64 `json:"prezzo_cpm,omitempty"`
	Annuncio  string  `json:"annuncio"`
	AstaMs    float64 `json:"asta_ms"`
	TotaleMs  float64 `json:"totale_ms"`
}

func main() {
	exchange := httpx.Env("EXCHANGE_URL", "http://localhost:8080") + "/openrtb2/auction"
	tmax := httpx.EnvInt("TMAX_MS", 100)
	var seq atomic.Int64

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
		id := fmt.Sprintf("req-%06d", seq.Add(1))
		req := openrtb.BidRequest{
			ID:   id,
			TMax: tmax,
			Cur:  []string{"EUR"},
			Imp: []openrtb.Imp{{
				ID: "1", TagID: st.Domain + "/" + q.Get("slot"),
				Banner: &openrtb.Banner{W: sl.W, H: sl.H}, BidFloor: sl.Floor, BidFloorCur: "EUR",
			}},
			Site:   &openrtb.Site{ID: st.Domain, Domain: st.Domain, Cat: st.Cat, Page: "https://" + st.Domain + "/"},
			User:   &openrtb.User{ID: q.Get("user")},
			Device: &openrtb.Device{Geo: &openrtb.Geo{Country: "ITA"}},
		}

		ctx, cancel := context.WithTimeout(r.Context(), time.Duration(tmax+30)*time.Millisecond)
		defer cancel()
		var resp openrtb.BidResponse
		out := adResult{Sito: st.Domain, Slot: q.Get("slot"), Utente: q.Get("user"), FloorCPM: sl.Floor}
		auctionStart := time.Now()
		status, err := httpx.PostJSON(ctx, exchange, req, &resp)
		out.AstaMs = httpx.Ms(time.Since(auctionStart))
		if err == nil && status == http.StatusOK && len(resp.SeatBid) > 0 && len(resp.SeatBid[0].Bid) > 0 {
			b := resp.SeatBid[0].Bid[0]
			out.Venduto, out.DSP, out.Campagna, out.PrezzoCPM, out.Annuncio = true, resp.SeatBid[0].Seat, b.CID, b.Price, b.AdM
		} else {
			out.Annuncio = `<div class="ad house">Annuncio della casa: abbonati a ` + st.Domain + `</div>`
		}
		out.TotaleMs = httpx.Ms(time.Since(start))
		httpx.WriteJSON(w, http.StatusOK, out)
	})
	httpx.Serve("ssp", httpx.Env("ADDR", ":8081"), mux)
}
