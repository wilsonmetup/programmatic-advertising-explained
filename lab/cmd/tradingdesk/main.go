// Trading Desk: regole d'acquisto (target, prezzo massimo, budget, pacing) che le DSP eseguono, e i risultati che tornano dai pixel.
package main

import (
	"math"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/httpx"
)

type Campaign struct {
	ID         string   `json:"id"`
	Advertiser string   `json:"advertiser"`
	DSP        string   `json:"dsp"`
	Segments   []string `json:"segments"`
	Categories []string `json:"categories,omitempty"`
	Sizes      []string `json:"sizes"`
	BaseCPM    float64  `json:"base_cpm"`
	MaxCPM     float64  `json:"max_cpm"`
	Budget     float64  `json:"budget"`
	Spent      float64  `json:"spent"`
	Wins       int      `json:"wins"`
	Creative   string   `json:"creative"`
	Color      string   `json:"color,omitempty"`
	Deals      []string `json:"deals,omitempty"`
	FreqCap    int      `json:"freq_cap,omitempty"`
	FreqWindow int      `json:"freq_window_s,omitempty"`
	Excluded   []string `json:"categorie_escluse,omitempty"`

	Pacing        string    `json:"pacing,omitempty"`
	FlightSeconds int       `json:"flight_s,omitempty"`
	Start         time.Time `json:"start"`
	Clicks        int       `json:"visite"`
	Conversions   int       `json:"conversioni"`
	Revenue       float64   `json:"ricavi_eur"`
	OrderValue    float64   `json:"valore_ordine,omitempty"`
}

type pixel struct {
	CampaignID string  `json:"campaign_id"`
	TID        string  `json:"tid"`
	Event      string  `json:"event"`
	Value      float64 `json:"value"`
}

type spend struct {
	CampaignID string  `json:"campaign_id"`
	PriceCPM   float64 `json:"price_cpm"`
}

type desk struct {
	mu        sync.RWMutex
	campaigns map[string]*Campaign
}

func (d *desk) seed() {
	for _, c := range []Campaign{
		{ID: "cmp-maglie", Advertiser: "Store Ufficiale Calcio", DSP: "alfa", Color: "#0b3d91",
			Segments: []string{"tifoso-calcio", "eta-18-24", "eta-25-34"}, Categories: []string{"sport", "calcio"}, FreqCap: 3, FreqWindow: 120,
			Sizes: []string{"300x250", "728x90", "320x50"}, BaseCPM: 2.40, MaxCPM: 6.50, Budget: 40,
			Creative: "Le maglie 2026/27 sono arrivate", Deals: []string{"PMP-SPORT-A"}},
		{ID: "cmp-scarpe", Advertiser: "Corri Veloce", DSP: "alfa", Color: "#c2410c",
			Segments: []string{"runner", "acquirente-sportivo"}, Categories: []string{"sport"}, Excluded: []string{"motori"},
			Sizes: []string{"300x250", "728x90"}, BaseCPM: 2.20, MaxCPM: 6.00, Budget: 30,
			Creative: "Scarpe da corsa: -20% solo oggi"},
		{ID: "cmp-auto", Advertiser: "Auto Italia", DSP: "alfa", Color: "#334155",
			Segments: []string{"in-mercato-auto", "appassionato-motori", "eta-35-54"}, Categories: []string{"motori"}, FreqCap: 2, FreqWindow: 120,
			Sizes:    []string{"300x250", "728x90", "320x50"}, BaseCPM: 3.00, MaxCPM: 8.00, Budget: 40,
			Creative: "Prova la nuova ibrida: test drive gratuito"},
		{ID: "cmp-casco", Advertiser: "Casco Pro", DSP: "beta", Color: "#991b1b",
			Segments: []string{"appassionato-motori"}, Categories: []string{"motori"}, Sizes: []string{"300x250", "320x50"},
			BaseCPM: 2.60, MaxCPM: 7.00, Budget: 30, Creative: "Il casco dei campioni, in 24 rate", Deals: []string{"PD-CASCO-B"}},
		{ID: "cmp-phone", Advertiser: "Telefonia Smart", DSP: "beta", Color: "#4338ca",
			Segments: []string{"tech-enthusiast", "acquirente-tech", "eta-18-24"},
			Sizes:    []string{"300x250", "728x90", "320x50"}, BaseCPM: 2.80, MaxCPM: 7.50, Budget: 30,
			Creative: "Partite in 4K sul nuovo smartphone 5G", Deals: []string{"PMP-SPORT-A"}, Pacing: "even", FlightSeconds: 1800},
		{ID: "cmp-brand", Advertiser: "Bibita Fresca", DSP: "beta", Color: "#0f766e",
			Segments: nil, Sizes: []string{"300x250", "728x90", "320x50"}, BaseCPM: 0.80, MaxCPM: 1.50, Budget: 20,
			Creative: "Bibita Fresca: la sete dello sport"},
		{ID: "cmp-racchetta", Advertiser: "Racchette Ace", DSP: "lenta", Color: "#166534",
			Segments: []string{"appassionato-tennis"}, Categories: []string{"sport", "tennis"},
			Sizes: []string{"300x250", "728x90"}, BaseCPM: 3.20, MaxCPM: 9.00, Budget: 30,
			Creative: "La racchetta delle Finals"},
		{ID: "cmp-banca", Advertiser: "Banca Futura", DSP: "lenta", Color: "#1e3a8a",
			Segments: []string{"investitore", "eta-55-plus", "cliente-esistente"},
			Sizes:    []string{"300x250", "728x90"}, BaseCPM: 4.00, MaxCPM: 12.00, Budget: 50,
			Creative: "Conto deposito al 3%", Pacing: "even", FlightSeconds: 1800},
	} {
		c := c
		c.Start = time.Now()
		if c.OrderValue == 0 {
			c.OrderValue = 60
		}
		d.campaigns[c.ID] = &c
	}
}

func (d *desk) list(dsp string) []Campaign {
	d.mu.RLock()
	defer d.mu.RUnlock()
	out := []Campaign{}
	for _, c := range d.campaigns {
		if dsp == "" || c.DSP == dsp {
			out = append(out, *c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func main() {
	d := &desk{campaigns: map[string]*Campaign{}}
	d.seed()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /campaigns", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, d.list(r.URL.Query().Get("dsp")))
	})
	mux.HandleFunc("POST /campaigns", func(w http.ResponseWriter, r *http.Request) {
		var c Campaign
		if err := httpx.ReadJSON(r, &c); err != nil || c.ID == "" || c.DSP == "" || c.MaxCPM <= 0 {
			http.Error(w, "campagna non valida: servono id, dsp e max_cpm > 0", http.StatusBadRequest)
			return
		}
		if c.BaseCPM <= 0 || c.BaseCPM > c.MaxCPM {
			c.BaseCPM = c.MaxCPM
		}
		c.Spent, c.Wins, c.Clicks, c.Conversions, c.Revenue, c.Start = 0, 0, 0, 0, 0, time.Now()
		if c.OrderValue <= 0 {
			c.OrderValue = 60
		}
		d.mu.Lock()
		d.campaigns[c.ID] = &c
		d.mu.Unlock()
		httpx.WriteJSON(w, http.StatusCreated, c)
	})
	mux.HandleFunc("POST /spend", func(w http.ResponseWriter, r *http.Request) {
		var s spend
		if err := httpx.ReadJSON(r, &s); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		d.mu.Lock()
		defer d.mu.Unlock()
		c := d.campaigns[s.CampaignID]
		if c == nil {
			http.Error(w, "campagna sconosciuta", http.StatusNotFound)
			return
		}
		c.Spent = math.Round((c.Spent+s.PriceCPM/1000)*1e6) / 1e6
		c.Wins++
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /pixel", func(w http.ResponseWriter, r *http.Request) {
		var p pixel
		if err := httpx.ReadJSON(r, &p); err != nil || (p.Event != "visit" && p.Event != "purchase") {
			http.Error(w, "pixel non valido: event visit o purchase", http.StatusBadRequest)
			return
		}
		d.mu.Lock()
		defer d.mu.Unlock()
		c := d.campaigns[p.CampaignID]
		if c == nil {
			http.Error(w, "campagna sconosciuta", http.StatusNotFound)
			return
		}
		if p.Event == "visit" {
			c.Clicks++
		} else {
			if p.Value <= 0 {
				p.Value = c.OrderValue
			}
			c.Conversions++
			c.Revenue = math.Round((c.Revenue+p.Value)*100) / 100
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /report", func(w http.ResponseWriter, _ *http.Request) {
		now := time.Now()
		rows := []row{}
		for _, c := range d.list("") {
			rows = append(rows, reportRow(c, now))
		}
		httpx.WriteJSON(w, http.StatusOK, rows)
	})
	httpx.Serve("trading-desk", httpx.Env("ADDR", ":8086"), mux)
}
