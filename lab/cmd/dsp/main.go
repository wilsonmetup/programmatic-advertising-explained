// DSP: per ogni bid request chiede i segmenti alla DMP, applica le campagne del Trading Desk e risponde con un'offerta entro tmax.
package main

import (
	"context"
	"fmt"
	"html"
	"log"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/httpx"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/openrtb"
)

type campaign struct {
	ID         string   `json:"id"`
	Advertiser string   `json:"advertiser"`
	Segments   []string `json:"segments"`
	Categories []string `json:"categories"`
	Sizes      []string `json:"sizes"`
	BaseCPM    float64  `json:"base_cpm"`
	MaxCPM     float64  `json:"max_cpm"`
	Budget     float64  `json:"budget"`
	Spent      float64  `json:"spent"`
	Creative   string   `json:"creative"`
	Color      string   `json:"color"`
}

type dsp struct {
	name      string
	publicURL string
	dmpURL    string
	tdURL     string
	latency   time.Duration
	dmpBudget time.Duration

	mu         sync.RWMutex
	campaigns  []campaign
	localSpend map[string]float64
}

func (d *dsp) refresh() {
	var cs []campaign
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := httpx.GetJSON(ctx, d.tdURL+"/campaigns?dsp="+url.QueryEscape(d.name), &cs); err != nil {
		log.Printf("[dsp-%s] trading desk non raggiungibile: %v", d.name, err)
		return
	}
	d.mu.Lock()
	d.campaigns = cs
	d.localSpend = map[string]float64{}
	d.mu.Unlock()
}

func (d *dsp) segments(ctx context.Context, userID string) []string {
	if userID == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, d.dmpBudget)
	defer cancel()
	var out struct {
		Segments []string `json:"segments"`
	}
	if _, err := httpx.GetJSON(ctx, d.dmpURL+"/users/"+url.PathEscape(userID)+"/segments", &out); err != nil {
		return nil
	}
	return out.Segments
}

func overlap(a, b []string) int {
	n := 0
	for _, x := range a {
		for _, y := range b {
			if x == y {
				n++
			}
		}
	}
	return n
}

func contains(xs []string, v string) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func (d *dsp) price(c campaign, segs, cats []string, at int) (float64, string) {
	audience := overlap(c.Segments, segs)
	contextual := overlap(c.Categories, cats)
	if len(c.Segments) > 0 && audience == 0 && contextual == 0 {
		return 0, ""
	}
	bid := math.Min(c.BaseCPM*(1+0.35*float64(audience)+0.20*float64(contextual)), c.MaxCPM)
	if at == 1 {
		bid *= 0.85
	}
	why := fmt.Sprintf("audience=%d contesto=%d", audience, contextual)
	return math.Round(bid*100) / 100, why
}

func (d *dsp) bid(w http.ResponseWriter, r *http.Request) {
	var req openrtb.BidRequest
	if err := httpx.ReadJSON(r, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if d.latency > 0 {
		time.Sleep(d.latency)
	}
	var userID string
	if req.User != nil {
		userID = req.User.ID
	}
	segs := d.segments(r.Context(), userID)
	var cats []string
	if req.Site != nil {
		cats = req.Site.Cat
	}

	d.mu.RLock()
	defer d.mu.RUnlock()
	var bids []openrtb.Bid
	for _, imp := range req.Imp {
		if imp.Banner == nil {
			continue
		}
		size := fmt.Sprintf("%dx%d", imp.Banner.W, imp.Banner.H)
		var best *campaign
		var bestPrice float64
		var bestWhy string
		for i := range d.campaigns {
			c := d.campaigns[i]
			if !contains(c.Sizes, size) {
				continue
			}
			p, why := d.price(c, segs, cats, req.AT)
			if p <= 0 || p < imp.BidFloor {
				continue
			}
			if c.Budget-c.Spent-d.localSpend[c.ID] < p/1000 {
				continue
			}
			if p > bestPrice {
				best, bestPrice, bestWhy = &d.campaigns[i], p, why
			}
		}
		if best == nil {
			continue
		}
		bids = append(bids, openrtb.Bid{
			ID:    fmt.Sprintf("%s-%s-%s", d.name, req.ID, imp.ID),
			ImpID: imp.ID,
			Price: bestPrice,
			CID:   best.ID,
			CrID:  best.ID + "-cr1",
			AdM:   creative(d.name, best, bestWhy, imp.Banner.W, imp.Banner.H),
			NURL:  fmt.Sprintf("%s/win?cmp=%s&price=%s", d.publicURL, url.QueryEscape(best.ID), openrtb.AuctionPriceMacro),
		})
	}
	if len(bids) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, openrtb.BidResponse{
		ID: req.ID, Cur: "EUR", SeatBid: []openrtb.SeatBid{{Seat: d.name, Bid: bids}},
	})
}

func creative(dspName string, c *campaign, why string, w, h int) string {
	color := c.Color
	if color == "" {
		color = "#1f2a44"
	}
	big := "20px"
	if h < 100 {
		big = "15px"
	}
	return fmt.Sprintf(`<div class="ad" data-dsp="%s" data-campagna="%s" data-prezzo="%s" style="box-sizing:border-box;width:%dpx;height:%dpx;background:%s;color:#fff;font:14px/1.25 system-ui,sans-serif;padding:10px 12px;display:flex;flex-direction:column;justify-content:center;overflow:hidden">`+
		`<strong style="font-size:%s">%s</strong><span>%s</span><small style="opacity:.75;margin-top:4px">%s · %s</small></div>`,
		html.EscapeString(dspName), html.EscapeString(c.ID), openrtb.AuctionPriceMacro, w, h, html.EscapeString(color),
		big, html.EscapeString(c.Advertiser), html.EscapeString(c.Creative), html.EscapeString(c.ID), html.EscapeString(why))
}

func (d *dsp) win(w http.ResponseWriter, r *http.Request) {
	cmp := r.URL.Query().Get("cmp")
	price, err := strconv.ParseFloat(r.URL.Query().Get("price"), 64)
	if cmp == "" || err != nil {
		http.Error(w, "win notice non valida", http.StatusBadRequest)
		return
	}
	d.mu.Lock()
	if d.localSpend == nil {
		d.localSpend = map[string]float64{}
	}
	d.localSpend[cmp] += price / 1000
	d.mu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if _, err := httpx.PostJSON(ctx, d.tdURL+"/spend", map[string]any{"campaign_id": cmp, "price_cpm": price}, nil); err != nil {
			log.Printf("[dsp-%s] spesa non registrata sul trading desk: %v", d.name, err)
		}
	}()
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	d := &dsp{
		name:      httpx.Env("DSP_NAME", "alfa"),
		publicURL: httpx.Env("PUBLIC_URL", "http://localhost:8090"),
		dmpURL:    httpx.Env("DMP_URL", "http://localhost:8085"),
		tdURL:     httpx.Env("TD_URL", "http://localhost:8086"),
		latency:   time.Duration(httpx.EnvInt("LATENCY_MS", 0)) * time.Millisecond,
		dmpBudget: time.Duration(httpx.EnvInt("DMP_TIMEOUT_MS", 15)) * time.Millisecond,
	}
	d.refresh()
	go func() {
		for range time.Tick(time.Second) {
			d.refresh()
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /bid", d.bid)
	mux.HandleFunc("GET /win", d.win)
	mux.HandleFunc("GET /campaigns", func(w http.ResponseWriter, _ *http.Request) {
		d.mu.RLock()
		defer d.mu.RUnlock()
		httpx.WriteJSON(w, http.StatusOK, d.campaigns)
	})
	httpx.Serve("dsp-"+d.name, httpx.Env("ADDR", ":8090"), mux)
}
