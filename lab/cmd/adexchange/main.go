// Ad Exchange: riceve l'impression dalla SSP, la mette all'asta (deal, poi open market) fra le DSP entro tmax e notifica il vincitore.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/auction"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/bus"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/httpx"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/ledger"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/openrtb"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/supply"
)

type remoteDSP struct {
	seat     string
	endpoint string
	req      *openrtb.BidRequest
}

func (r remoteDSP) Seat() string { return r.seat }

func (r remoteDSP) Bid(ctx context.Context) ([]auction.Candidate, error) {
	var resp openrtb.BidResponse
	status, err := httpx.PostJSON(ctx, r.endpoint, r.req, &resp)
	if err != nil {
		return nil, err
	}
	if status == http.StatusNoContent {
		return nil, nil
	}
	var out []auction.Candidate
	for _, sb := range resp.SeatBid {
		for _, b := range sb.Bid {
			out = append(out, auction.Candidate{
				Seat: r.seat, ImpID: b.ImpID, Price: b.Price, AdM: b.AdM, NURL: b.NURL, BURL: b.BURL, CID: b.CID, DealID: b.DealID,
			})
		}
	}
	return out, nil
}

type metrics struct {
	mu        sync.Mutex
	auctions  int
	sold      int
	timeouts  map[string]int
	wins      map[string]int
	latencies []time.Duration
}

func (m *metrics) record(lat time.Duration, sold bool, winner string, late []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.auctions++
	m.latencies = append(m.latencies, lat)
	if len(m.latencies) > 20000 {
		m.latencies = append(m.latencies[:0], m.latencies[len(m.latencies)-10000:]...)
	}
	if sold {
		m.sold++
		m.wins[winner]++
	}
	for _, s := range late {
		m.timeouts[s]++
	}
}

func pct(sorted []time.Duration, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	i := int(float64(len(sorted)-1) * p)
	return httpx.Ms(sorted[i])
}

func marketFor(imp openrtb.Imp, at auction.Type) auction.Market {
	m := auction.Market{Floor: imp.BidFloor, Type: at}
	if imp.PMP == nil {
		return m
	}
	m.PrivateOnly = imp.PMP.PrivateAuction == 1
	for _, d := range imp.PMP.Deals {
		deal := auction.Deal{ID: d.ID, Price: d.BidFloor, Kind: auction.PrivateAuction, Type: auction.Type(d.AT)}
		if d.AT == openrtb.DealFixedPrice {
			deal.Kind, deal.Type = auction.PreferredDeal, 0
		}
		m.Deals = append(m.Deals, deal)
	}
	return m
}

func main() {
	name := httpx.Env("EXCHANGE_NAME", "ad-exchange")
	_, dsps := httpx.Pairs(httpx.Env("DSP_ENDPOINTS", "alfa=http://localhost:8090/bid"))
	auctionType := auction.Type(httpx.EnvInt("AUCTION_TYPE", 2))
	maxTMax := httpx.EnvInt("MAX_TMAX_MS", 120)
	m := &metrics{timeouts: map[string]int{}, wins: map[string]int{}}

	var book *ledger.Writer
	if dsn := httpx.Env("LEDGER_DSN", ""); dsn != "" {
		var err error
		if book, err = ledger.New(dsn); err != nil {
			log.Fatalf("[%s] registro MySQL non configurabile: %v", name, err)
		}
		log.Printf("[%s] transazioni registrate su MySQL, a lotti e fuori dal percorso dell'asta", name)
	}
	var stream *bus.Publisher
	if url := httpx.Env("BUS_URL", ""); url != "" {
		stream = bus.New(url)
		log.Printf("[%s] aste pubblicate su Redpanda (%s, topic auction.events), fuori dal percorso dell'asta", name, url)
	}

	seats := make([]string, 0, len(dsps))
	for s := range dsps {
		seats = append(seats, s)
	}
	sort.Strings(seats)
	log.Printf("[%s] DSP collegate: %v, asta di tipo %d (1=primo prezzo, 2=secondo prezzo)", name, seats, auctionType)

	mux := http.NewServeMux()
	sellers := supply.SellersJSON{Version: "1.0"}
	for _, s := range strings.Split(httpx.Env("SELLERS", ""), ",") {
		if s = strings.TrimSpace(s); s != "" {
			sellers.Sellers = append(sellers.Sellers, supply.Seller{SellerID: s, SellerType: "INTERMEDIARY", Name: s, Domain: s + ".example"})
		}
	}
	mux.HandleFunc("GET /sellers.json", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, sellers)
	})
	mux.HandleFunc("POST /openrtb2/auction", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		var req openrtb.BidRequest
		if err := httpx.ReadJSON(r, &req); err != nil || len(req.Imp) == 0 {
			http.Error(w, "bid request non valida", http.StatusBadRequest)
			return
		}
		if req.TMax <= 0 || req.TMax > maxTMax {
			req.TMax = maxTMax
		}
		req.AT = int(auctionType)
		if req.Source != nil && req.Source.SChain != nil && len(req.Source.SChain.Nodes) > 0 {
			seller := strings.TrimSuffix(req.Source.SChain.Nodes[0].ASI, ".example")
			req.Source.SChain.Nodes = append(req.Source.SChain.Nodes, openrtb.SChainNode{ASI: name + ".example", SID: seller, HP: 1})
		}
		budget := time.Duration(req.TMax)*time.Millisecond - 10*time.Millisecond

		bidders := make([]auction.Bidder, 0, len(seats))
		for _, s := range seats {
			bidders = append(bidders, remoteDSP{seat: s, endpoint: dsps[s], req: &req})
		}
		cands, stats := auction.Collect(r.Context(), bidders, budget)

		imp := req.Imp[0]
		var forImp []auction.Candidate
		for _, c := range cands {
			if c.ImpID == imp.ID {
				forImp = append(forImp, c)
			}
		}
		market := marketFor(imp, auctionType)
		res := market.Resolve(forImp)
		outcomes := market.Outcomes(stats, forImp, res)
		lat := time.Since(start)

		resp := openrtb.BidResponse{ID: req.ID, Cur: "EUR", Ext: &openrtb.ResponseExt{
			Exchange: name, AuctionType: int(auctionType), TMax: req.TMax, Floor: imp.BidFloor, Sold: res.Sold,
			ClearingPrice: res.ClearingPrice, DealID: res.DealID, LatencyMs: httpx.Ms(lat),
		}}
		for _, o := range outcomes {
			resp.Ext.Seats = append(resp.Ext.Seats, openrtb.SeatExt{
				Seat: o.Seat, Outcome: o.Outcome, Price: o.Price, Campaign: o.Campaign, DealID: o.DealID, LatencyMs: httpx.Ms(o.Latency),
			})
		}
		if res.Sold {
			price := fmt.Sprintf("%.2f", res.ClearingPrice)
			if res.Winner.NURL != "" {
				go notifyWin(strings.ReplaceAll(res.Winner.NURL, openrtb.AuctionPriceMacro, price))
			}
			resp.SeatBid = []openrtb.SeatBid{{Seat: res.Winner.Seat, Bid: []openrtb.Bid{{
				ID: req.ID + "-" + imp.ID, ImpID: imp.ID, Price: res.ClearingPrice, CID: res.Winner.CID, DealID: res.DealID,
				AdM:  strings.ReplaceAll(res.Winner.AdM, openrtb.AuctionPriceMacro, price),
				BURL: strings.ReplaceAll(res.Winner.BURL, openrtb.AuctionPriceMacro, price),
			}}}}
			log.Printf("[%s] asta %s: %d offerte, %d sotto floor %.2f, vince %s (%s) paga %s CPM%s, DSP che hanno risposto %d/%d, in ritardo %v",
				name, req.ID, res.Considered, res.Discarded, imp.BidFloor, res.Winner.Seat, res.Winner.CID, price,
				dealNote(res.DealID), stats.Answered, stats.Asked, stats.LateSeats)
		}
		m.record(lat, res.Sold, res.Winner.Seat, stats.LateSeats)

		rec := toLedger(name, req, imp, res, outcomes, stats, lat, start)
		if book != nil {
			book.Record(rec)
		}
		stream.Publish("auction.events", rec.RequestID, rec)
		w.Header().Set("X-Auction-Ms", fmt.Sprintf("%.3f", httpx.Ms(lat)))
		httpx.WriteJSON(w, http.StatusOK, resp)
	})
	mux.HandleFunc("GET /stats", func(w http.ResponseWriter, _ *http.Request) {
		m.mu.Lock()
		lats := append([]time.Duration(nil), m.latencies...)
		out := map[string]any{
			"aste": m.auctions, "vendute": m.sold, "vittorie_per_dsp": m.wins, "dsp_in_timeout": m.timeouts,
		}
		m.mu.Unlock()
		sort.Slice(lats, func(i, j int) bool { return lats[i] < lats[j] })
		out["latenza_ms"] = map[string]float64{"p50": pct(lats, .50), "p95": pct(lats, .95), "p99": pct(lats, .99), "max": pct(lats, 1)}
		if book != nil {
			out["registro_mysql"] = map[string]int64{"scritte": book.Written.Load(), "scartate": book.Dropped.Load()}
		}
		if s := stream.Stats(); s != nil {
			out["bus_redpanda"] = s
		}
		httpx.WriteJSON(w, http.StatusOK, out)
	})
	httpx.Serve(name, httpx.Env("ADDR", ":8080"), mux)
}

func dealNote(id string) string {
	if id == "" {
		return ""
	}
	return " sul deal " + id
}

func toLedger(exchange string, req openrtb.BidRequest, imp openrtb.Imp, res auction.Result, outs []auction.SeatOutcome,
	stats auction.Stats, lat time.Duration, at time.Time) ledger.Auction {
	a := ledger.Auction{
		RequestID: req.ID, Floor: imp.BidFloor, AuctionType: req.AT, TMax: req.TMax, Sold: res.Sold,
		ClearingPrice: res.ClearingPrice, LatencyMs: httpx.Ms(lat), Asked: stats.Asked,
		Answered: stats.Answered, Late: stats.TimedOut, At: at, Exchange: exchange, DealID: res.DealID,
	}
	if req.Source != nil {
		a.TID = req.Source.TID
	}
	if req.Site != nil {
		a.Site = req.Site.Domain
	}
	if _, slot, ok := strings.Cut(imp.TagID, "/"); ok {
		a.Slot = slot
	} else {
		a.Slot = imp.TagID
	}
	if imp.Banner != nil {
		a.Size = fmt.Sprintf("%dx%d", imp.Banner.W, imp.Banner.H)
	}
	if req.User != nil {
		a.UserID = req.User.ID
	}
	if res.Sold {
		a.WinnerDSP, a.WinnerCampaign = res.Winner.Seat, res.Winner.CID
	}
	for _, o := range outs {
		a.Bids = append(a.Bids, ledger.Bid{DSP: o.Seat, Campaign: o.Campaign, Price: o.Price,
			LatencyMs: httpx.Ms(o.Latency), Outcome: o.Outcome, DealID: o.DealID})
	}
	return a
}

func notifyWin(u string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return
	}
	resp, err := httpx.Client.Do(req)
	if err != nil {
		log.Printf("win notice fallita: %v", err)
		return
	}
	resp.Body.Close()
}
