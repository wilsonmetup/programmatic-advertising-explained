// DSP: verifica la filiera (ads.txt, sellers.json, schain, bot, SPO) da una cache, profila solo col consenso, applica campagne, deal e cap; spende alla billing notice.
package main

import (
	"context"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/httpx"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/openrtb"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/supply"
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
	Deals      []string `json:"deals,omitempty"`
	FreqCap    int      `json:"freq_cap,omitempty"`
	FreqWindow int      `json:"freq_window_s,omitempty"`
	Excluded   []string `json:"categorie_escluse,omitempty"`

	Pacing        string    `json:"pacing,omitempty"`
	FlightSeconds int       `json:"flight_s,omitempty"`
	Start         time.Time `json:"start"`
}

func (c campaign) window() time.Duration {
	if c.FreqWindow <= 0 {
		return 2 * time.Minute
	}
	return time.Duration(c.FreqWindow) * time.Second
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
	wins       atomic.Int64
	billed     atomic.Int64
	freq       *frequency
	dups       *duplicates

	supply   *supply.Cache
	check    bool
	spo      bool
	requests atomic.Int64
	rejected sync.Map
}

func (d *dsp) reject(reason string) {
	n, _ := d.rejected.LoadOrStore(reason, new(atomic.Int64))
	n.(*atomic.Int64).Add(1)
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

func (d *dsp) bid(w http.ResponseWriter, r *http.Request) {
	var req openrtb.BidRequest
	if err := httpx.ReadJSON(r, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	d.requests.Add(1)
	d.dups.observe(req.TID(), req.LastSeller(), time.Now())
	if d.latency > 0 {
		time.Sleep(d.latency)
	}
	if d.check {
		if v := d.supply.Directory().Screen(req, d.spo); !v.OK {
			d.reject(v.Reason)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	var uid string
	if req.User != nil && req.Personalised() {
		uid = req.User.BuyerUID
	}
	segs := d.segments(r.Context(), uid)
	cats := req.ContextCategories()
	now := time.Now()
	capped := func(c campaign) bool {
		if !paced(c, c.Spent+d.localSpend[c.ID], now) {
			return true
		}
		return uid != "" && c.FreqCap > 0 && d.freq.count(uid, c.ID, now, c.window()) >= c.FreqCap
	}

	d.mu.RLock()
	defer d.mu.RUnlock()
	var bids []openrtb.Bid
	for _, imp := range req.Imp {
		ch, ok := pick(d.name, d.campaigns, d.localSpend, capped, imp, segs, cats, req.AT)
		if !ok {
			continue
		}
		q := "cmp=" + url.QueryEscape(ch.c.ID) + "&uid=" + url.QueryEscape(uid) + "&price=" + openrtb.AuctionPriceMacro
		bids = append(bids, openrtb.Bid{
			ID:     fmt.Sprintf("%s-%s-%s", d.name, req.ID, imp.ID),
			ImpID:  imp.ID,
			Price:  ch.price,
			CID:    ch.c.ID,
			CrID:   ch.c.ID + "-cr1",
			DealID: ch.dealID,
			AdM:    creative(d.name, &ch.c, ch.why, imp.Banner.W, imp.Banner.H),
			NURL:   d.publicURL + "/win?" + q,
			BURL:   d.publicURL + "/bill?" + q,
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

func (d *dsp) win(w http.ResponseWriter, _ *http.Request) {
	d.wins.Add(1)
	w.WriteHeader(http.StatusNoContent)
}

func (d *dsp) bill(w http.ResponseWriter, r *http.Request) {
	cmp := r.URL.Query().Get("cmp")
	price, err := strconv.ParseFloat(r.URL.Query().Get("price"), 64)
	if cmp == "" || err != nil {
		http.Error(w, "billing notice non valida", http.StatusBadRequest)
		return
	}
	d.billed.Add(1)
	if uid := r.URL.Query().Get("uid"); uid != "" {
		d.freq.add(uid, cmp, time.Now())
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
		freq:      newFrequency(),
		dups:      newDuplicates(time.Minute),
		supply:    supply.NewCache(urls("ADS_TXT_URLS"), urls("SELLERS_URLS")),
		check:     httpx.Env("SUPPLY_CHECK", "1") == "1",
		spo:       httpx.Env("SPO", "1") == "1",
	}
	d.refresh()
	go d.refreshSupply(time.Duration(httpx.EnvInt("SUPPLY_REFRESH_S", 30)) * time.Second)
	go func() {
		for range time.Tick(time.Second) {
			d.refresh()
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /bid", d.bid)
	mux.HandleFunc("GET /win", d.win)
	mux.HandleFunc("GET /bill", d.bill)
	mux.HandleFunc("GET /stats", func(w http.ResponseWriter, _ *http.Request) {
		rejected := map[string]int64{}
		d.rejected.Range(func(k, v any) bool {
			rejected[k.(string)] = v.(*atomic.Int64).Load()
			return true
		})
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"richieste": d.requests.Load(), "rifiutate": rejected, "verifica_filiera": d.check, "spo": d.spo,
			"aste_interne_vinte": d.wins.Load(), "impression_fatturate": d.billed.Load(), "duplicazione": d.dups.stats(),
		})
	})
	mux.HandleFunc("GET /supply", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, d.supply.Status())
	})
	mux.HandleFunc("GET /campaigns", func(w http.ResponseWriter, _ *http.Request) {
		d.mu.RLock()
		defer d.mu.RUnlock()
		httpx.WriteJSON(w, http.StatusOK, d.campaigns)
	})
	httpx.Serve("dsp-"+d.name, httpx.Env("ADDR", ":8090"), mux)
}

func (d *dsp) refreshSupply(every time.Duration) {
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		missing := d.supply.Refresh(ctx)
		cancel()
		if missing > 0 {
			log.Printf("[dsp-%s] filiera: %d file pubblici non raggiungibili, riprovo fra 5 s", d.name, missing)
			time.Sleep(5 * time.Second)
			continue
		}
		time.Sleep(every)
	}
}

func urls(key string) map[string]string {
	_, m := httpx.Pairs(httpx.Env(key, ""))
	return m
}
