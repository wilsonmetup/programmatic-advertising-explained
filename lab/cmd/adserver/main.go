// Ad server dell'editore, alla Prebid Server: scarta i bot dichiarati, interroga le SSP (header bidding o waterfall), sceglie l'annuncio e ne raccoglie gli eventi.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/auction"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/bus"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/httpx"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/inventory"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/ledger"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/mediation"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/supply"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/openrtb"
)

const (
	ModeHeaderBidding = "header_bidding"
	ModeWaterfall     = "waterfall"
)

type sspAnswer struct {
	TID       string               `json:"tid"`
	SSP       string               `json:"ssp"`
	Venduto   bool                 `json:"venduto"`
	DSP       string               `json:"dsp,omitempty"`
	Campagna  string               `json:"campagna,omitempty"`
	Deal      string               `json:"deal,omitempty"`
	PrezzoCPM float64              `json:"prezzo_cpm,omitempty"`
	NettoCPM  float64              `json:"netto_cpm,omitempty"`
	Fee       float64              `json:"fee"`
	BURL      string               `json:"burl,omitempty"`
	Annuncio  string               `json:"annuncio"`
	IDUtente  string               `json:"id_utente,omitempty"`
	Sync      bool                 `json:"sincronizzato"`
	Asta      *openrtb.ResponseExt `json:"asta,omitempty"`
}

type sspBidder struct {
	name, endpoint string
	query          url.Values
	answers        *sync.Map
}

func (b sspBidder) Seat() string { return b.name }

func (b sspBidder) Bid(ctx context.Context) ([]auction.Candidate, error) {
	var a sspAnswer
	if _, err := httpx.GetJSON(ctx, b.endpoint+"/ad?"+b.query.Encode(), &a); err != nil {
		return nil, err
	}
	b.answers.Store(b.name, a)
	if !a.Venduto || a.NettoCPM <= 0 {
		return nil, nil
	}
	return []auction.Candidate{{Seat: b.name, Price: a.NettoCPM, AdM: a.Annuncio, BURL: a.BURL, CID: a.Campagna, DealID: a.Deal}}, nil
}

type sspView struct {
	SSP       string               `json:"ssp"`
	Esito     string               `json:"esito"`
	NettoCPM  float64              `json:"netto_cpm,omitempty"`
	PrezzoCPM float64              `json:"prezzo_cpm,omitempty"`
	Fee       float64              `json:"fee"`
	DSP       string               `json:"dsp,omitempty"`
	Deal      string               `json:"deal,omitempty"`
	IDUtente  string               `json:"id_utente,omitempty"`
	Sync      bool                 `json:"sincronizzato"`
	LatencyMs float64              `json:"latency_ms"`
	Asta      *openrtb.ResponseExt `json:"asta,omitempty"`
}

type decision struct {
	Filtrato  string    `json:"filtrato,omitempty"`
	ID        string    `json:"id"`
	Modalita  string    `json:"modalita"`
	Venduto   bool      `json:"venduto"`
	Sito      string    `json:"sito"`
	Slot      string    `json:"slot"`
	Formato   string    `json:"formato"`
	Utente    string    `json:"utente"`
	Consenso  bool      `json:"consenso"`
	Sezione   string    `json:"sezione,omitempty"`
	FloorCPM  float64   `json:"floor_cpm"`
	SSP       string    `json:"ssp,omitempty"`
	DSP       string    `json:"dsp,omitempty"`
	Campagna  string    `json:"campagna,omitempty"`
	Deal      string    `json:"deal,omitempty"`
	PrezzoCPM float64   `json:"prezzo_cpm,omitempty"`
	NettoCPM  float64   `json:"netto_cpm,omitempty"`
	Annuncio  string    `json:"annuncio"`
	TotaleMs  float64   `json:"totale_ms"`
	SSPs      []sspView `json:"ssps"`
}

type metrics struct {
	mu        sync.Mutex
	byMode    map[string]*modeStats
	latencies map[string][]time.Duration
}

type modeStats struct {
	Opportunita int            `json:"opportunita"`
	Vendute     int            `json:"vendute"`
	RicavoEUR   float64        `json:"ricavo_netto_eur"`
	VinteDaSSP  map[string]int `json:"vinte_per_ssp"`
}

func (m *metrics) record(d decision, lat time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.byMode[d.Modalita]
	if s == nil {
		s = &modeStats{VinteDaSSP: map[string]int{}}
		m.byMode[d.Modalita] = s
	}
	s.Opportunita++
	if d.Venduto {
		s.Vendute++
		s.RicavoEUR += d.NettoCPM / 1000
		s.VinteDaSSP[d.SSP]++
	}
	l := append(m.latencies[d.Modalita], lat)
	if len(l) > 20000 {
		l = append(l[:0], l[len(l)-10000:]...)
	}
	m.latencies[d.Modalita] = l
}

func main() {
	order, endpoints := httpx.Pairs(httpx.Env("SSP_ENDPOINTS", "ssp-a=http://localhost:8081"))
	if w := httpx.Env("WATERFALL_ORDER", ""); w != "" {
		order = strings.Split(w, ",")
	}
	defaultMode := httpx.Env("MODE", ModeHeaderBidding)
	hbTimeout := time.Duration(httpx.EnvInt("HB_TIMEOUT_MS", 160)) * time.Millisecond
	wfBudget := time.Duration(httpx.EnvInt("WATERFALL_BUDGET_MS", 600)) * time.Millisecond
	var seq atomic.Int64
	prefix := fmt.Sprintf("opp-%05x", time.Now().Unix()%0xfffff)
	m := &metrics{byMode: map[string]*modeStats{}, latencies: map[string][]time.Duration{}}
	ev := newEvents(10 * time.Minute)
	var counted sync.Map
	var givt atomic.Int64

	var book *ledger.Writer
	if dsn := httpx.Env("LEDGER_DSN", ""); dsn != "" {
		var err error
		if book, err = ledger.New(dsn); err != nil {
			log.Fatalf("[adserver] registro MySQL non configurabile: %v", err)
		}
	}
	var stream *bus.Publisher
	if url := httpx.Env("BUS_URL", ""); url != "" {
		stream = bus.New(url)
		log.Printf("[adserver] decisioni ed eventi pubblicati su Redpanda (%s, topic ad.decisions e ad.events)", url)
	}
	log.Printf("[adserver] SSP %v, cascata %v, header bidding entro %v, cascata entro %v", endpoints, order, hbTimeout, wfBudget)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ad", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		q := r.URL.Query()
		st, sl, err := inventory.Lookup(q.Get("site"), q.Get("slot"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		mode := q.Get("mode")
		if mode == "" {
			mode = defaultMode
		}
		if mode != ModeHeaderBidding && mode != ModeWaterfall {
			http.Error(w, "mode: header_bidding o waterfall", http.StatusBadRequest)
			return
		}
		if supply.GIVT(r.UserAgent()) {
			givt.Add(1)
			w.Header().Set("Cache-Control", "no-store")
			httpx.WriteJSON(w, http.StatusOK, decision{Filtrato: supply.InvalidTraffic, Modalita: mode, Sito: st.Domain, Slot: q.Get("slot"),
				Formato: sl.Size(), FloorCPM: sl.Floor, Annuncio: inventory.HouseAd(sl)})
			return
		}
		tid := fmt.Sprintf("%s-%06d", prefix, seq.Add(1))
		consent, section := q.Get("consent") != "0", inventory.Section(q.Get("section"))
		sspQuery := url.Values{"site": {st.Domain}, "slot": {q.Get("slot")}, "user": {q.Get("user")}, "tid": {tid},
			"consent": {map[bool]string{true: "1", false: "0"}[consent]}, "section": {section}, "ua": {r.UserAgent()}}

		answers := &sync.Map{}
		bidders := make([]auction.Bidder, 0, len(order))
		for _, name := range order {
			bidders = append(bidders, sspBidder{name: name, endpoint: endpoints[name], query: sspQuery, answers: answers})
		}
		var o mediation.Outcome
		if mode == ModeWaterfall {
			o = mediation.Waterfall(r.Context(), bidders, wfBudget)
		} else {
			o = mediation.HeaderBidding(r.Context(), bidders, hbTimeout)
		}

		d := decision{ID: tid, Modalita: mode, Venduto: o.Sold, Sito: st.Domain, Slot: q.Get("slot"), Formato: sl.Size(),
			Utente: q.Get("user"), Consenso: consent, Sezione: section, FloorCPM: sl.Floor, Annuncio: inventory.HouseAd(sl)}
		for _, s := range o.Steps {
			v := sspView{SSP: s.Seat, Esito: s.Status, LatencyMs: httpx.Ms(s.Latency)}
			if raw, ok := answers.Load(s.Seat); ok {
				a := raw.(sspAnswer)
				v.NettoCPM, v.PrezzoCPM, v.Fee, v.DSP, v.Deal, v.Asta = a.NettoCPM, a.PrezzoCPM, a.Fee, a.DSP, a.Deal, a.Asta
				v.IDUtente, v.Sync = a.IDUtente, a.Sync
				if s.Status == mediation.StepWon {
					d.SSP, d.DSP, d.Campagna, d.Deal, d.PrezzoCPM, d.NettoCPM, d.Annuncio =
						a.SSP, a.DSP, a.Campagna, a.Deal, a.PrezzoCPM, a.NettoCPM, a.Annuncio
					ev.served(tid, served{burl: a.BURL, ssp: a.SSP, dsp: a.DSP, campaign: a.Campagna, slot: d.Slot, user: d.Utente, gross: a.PrezzoCPM}, start)
				}
			}
			d.SSPs = append(d.SSPs, v)
		}
		lat := time.Since(start)
		d.TotaleMs = httpx.Ms(lat)
		m.record(d, lat)
		rec := toLedger(d, start)
		if book != nil {
			book.RecordDecision(rec)
		}
		stream.Publish("ad.decisions", rec.TID, rec)
		w.Header().Set("Cache-Control", "no-store")
		httpx.WriteJSON(w, http.StatusOK, d)
	})
	mux.HandleFunc("GET /event", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		typ, tid := q.Get("type"), q.Get("tid")
		if typ != EventImpression && typ != EventView && typ != EventClick {
			http.Error(w, "type: imp, view o click", http.StatusBadRequest)
			return
		}
		now := time.Now()
		s, ok := ev.accept(tid, typ, now)
		w.Header().Set("Cache-Control", "no-store")
		if !ok {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if typ == EventImpression && s.burl != "" {
			go httpx.Notify(s.burl, "billing notice")
		}
		n, _ := counted.LoadOrStore(typ, new(atomic.Int64))
		n.(*atomic.Int64).Add(1)
		rec := ledger.Event{TID: tid, Type: typ, UserID: s.user, Measurable: q.Get("m") != "0", SSP: s.ssp, DSP: s.dsp,
			Campaign: s.campaign, Slot: s.slot, Gross: s.gross, At: now}
		if book != nil {
			book.RecordEvent(rec)
		}
		stream.Publish("ad.events", tid, rec)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /stats", func(w http.ResponseWriter, _ *http.Request) {
		m.mu.Lock()
		out := map[string]any{}
		evs := map[string]int64{}
		counted.Range(func(k, v any) bool { evs[k.(string)] = v.(*atomic.Int64).Load(); return true })
		out["eventi"] = evs
		out["givt_filtrate"] = givt.Load()
		for mode, s := range m.byMode {
			lats := append([]time.Duration(nil), m.latencies[mode]...)
			sort.Slice(lats, func(i, j int) bool { return lats[i] < lats[j] })
			p := func(q float64) float64 { return httpx.Ms(lats[int(float64(len(lats)-1)*q)]) }
			out[mode] = map[string]any{"opportunita": s.Opportunita, "vendute": s.Vendute, "ricavo_netto_eur": s.RicavoEUR,
				"vinte_per_ssp": s.VinteDaSSP, "latenza_ms": map[string]float64{"p50": p(.5), "p95": p(.95), "max": p(1)}}
		}
		m.mu.Unlock()
		if book != nil {
			out["registro_mysql"] = map[string]int64{"scritte": book.Written.Load(), "scartate": book.Dropped.Load()}
		}
		if s := stream.Stats(); s != nil {
			out["bus_redpanda"] = s
		}
		httpx.WriteJSON(w, http.StatusOK, out)
	})
	httpx.Serve("adserver", httpx.Env("ADDR", ":8082"), mux)
}

func toLedger(d decision, at time.Time) ledger.Decision {
	out := ledger.Decision{TID: d.ID, Mode: d.Modalita, Site: d.Sito, Slot: d.Slot, Size: d.Formato, UserID: d.Utente,
		Consent: d.Consenso, Section: d.Sezione, Sold: d.Venduto, WinnerSSP: d.SSP, WinnerDSP: d.DSP, WinnerCampaign: d.Campagna, DealID: d.Deal,
		NetPrice: d.NettoCPM, GrossPrice: d.PrezzoCPM, LatencyMs: d.TotaleMs, At: at}
	for _, s := range d.SSPs {
		out.SSPs = append(out.SSPs, ledger.SSPResult{SSP: s.SSP, Status: s.Esito, Net: s.NettoCPM, Gross: s.PrezzoCPM, LatencyMs: s.LatencyMs})
	}
	return out
}
