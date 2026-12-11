// Publisher: simula lettori (e qualche bot) sulle pagine dell'editore e una SSP che lo contraffà, poi stampa esiti, prezzi netti, latenze e scarti di filiera.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/httpx"
)

type adResult struct {
	ID        string  `json:"id"`
	Filtrato  string  `json:"filtrato"`
	Modalita  string  `json:"modalita"`
	SSP       string  `json:"ssp"`
	NettoCPM  float64 `json:"netto_cpm"`
	Venduto   bool    `json:"venduto"`
	Sito      string  `json:"sito"`
	Slot      string  `json:"slot"`
	Utente    string  `json:"utente"`
	FloorCPM  float64 `json:"floor_cpm"`
	DSP       string  `json:"dsp"`
	Campagna  string  `json:"campagna"`
	PrezzoCPM float64 `json:"prezzo_cpm"`
	Annuncio  string  `json:"annuncio"`
	AstaMs    float64 `json:"asta_ms"`
	TotaleMs  float64 `json:"totale_ms"`
}

var pages = []struct{ site, slot string }{
	{"gazzetta.local", "top"}, {"gazzetta.local", "box"}, {"gazzetta.local", "box2"}, {"gazzetta.local", "mobile"},
}

var sections = []string{"", "", "calcio", "motori", "tennis", "ciclismo", "basket"}

const (
	humanUA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 15_0) Gazzetta lab"
	botUA   = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"
)

var farmUsers = []string{"u-farm-1", "u-farm-2"}

var users = []string{"u-001", "u-002", "u-003", "u-004", "u-005", "u-006", "u-007", "u-sconosciuto-1", "u-sconosciuto-2", ""}

func main() {
	ssp := httpx.Env("AD_URL", httpx.Env("SSP_URL", "http://localhost:8081"))
	mode := httpx.Env("MODE", "")
	consentRate := httpx.EnvInt("CONSENT_RATE", 100)
	exchange := httpx.Env("EXCHANGE_URL", "http://localhost:8080")
	td := httpx.Env("TD_URL", "http://localhost:8086")
	n := httpx.EnvInt("REQUESTS", 300)
	conc := httpx.EnvInt("CONCURRENCY", 16)
	show := httpx.EnvInt("SHOW", 8)
	botRate := httpx.EnvInt("BOT_RATE", 0)
	spoofRate := httpx.EnvInt("SPOOF_RATE", 0)
	spoofURL := httpx.Env("SPOOF_URL", "")
	farmRate := httpx.EnvInt("CLICKFARM_RATE", 0)
	_, dspStats := httpx.Pairs(httpx.Env("DSP_STATS", "alfa=http://dsp-alfa:8090,beta=http://dsp-beta:8090,lenta=http://dsp-lenta:8090"))
	rng := rand.New(rand.NewSource(int64(httpx.EnvInt("SEED", 42))))

	waitReady(ssp + "/healthz")
	if rate := httpx.EnvInt("RATE", 0); rate > 0 {
		continuous(ssp, mode, consentRate, rate, rng)
		return
	}

	type job struct {
		site, slot, user, section string
		consent, bot              bool
	}
	jobs := make([]job, n)
	for i := range jobs {
		p := pages[rng.Intn(len(pages))]
		jobs[i] = job{p.site, p.slot, users[rng.Intn(len(users))], sections[rng.Intn(len(sections))], rng.Intn(100) < consentRate, rng.Intn(100) < botRate}
	}
	farm := make([]bool, n)
	farmRng := rand.New(rand.NewSource(int64(httpx.EnvInt("SEED", 42)) + 1))
	for i := range jobs {
		if farm[i] = farmRng.Intn(100) < farmRate; farm[i] {
			jobs[i].user, jobs[i].consent, jobs[i].bot = farmUsers[farmRng.Intn(len(farmUsers))], true, false
		}
	}

	results := make([]adResult, n)
	errs := 0
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, conc)
	start := time.Now()
	for i, j := range jobs {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, j job) {
			defer wg.Done()
			defer func() { <-sem }()
			u := adURL(ssp, mode, j.site, j.slot, j.user, j.section, j.consent)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			ua := humanUA
			if j.bot {
				ua = botUA
			}
			if _, err := httpx.GetJSONAs(ctx, u, ua, &results[i]); err != nil {
				mu.Lock()
				errs++
				mu.Unlock()
			}
		}(i, j)
	}
	wg.Wait()
	wall := time.Since(start)
	spoofed, spoofSold := spoof(spoofURL, n*spoofRate/100, rng)
	f := behave(ssp, td, plan(results, farm, rng), conc)

	fmt.Printf("\n=== Prime %d aste (una per impression) ===\n\n", show)
	for _, r := range results[:min(show, n)] {
		user := r.Utente
		if user == "" {
			user = "(anonimo)"
		}
		if r.Venduto {
			fmt.Printf("%-14s %-7s utente %-16s floor %.2f -> VENDUTA via %-5s a %-6s campagna %-11s lordo %.2f netto %.2f € CPM in %.1f ms\n   %s\n",
				r.Sito, r.Slot, user, r.FloorCPM, r.SSP, r.DSP, r.Campagna, r.PrezzoCPM, r.NettoCPM, r.TotaleMs, strip(r.Annuncio))
		} else {
			fmt.Printf("%-14s %-7s utente %-16s floor %.2f -> invenduta, annuncio della casa (%.1f ms)\n",
				r.Sito, r.Slot, user, r.FloorCPM, r.TotaleMs)
		}
	}

	sold, revenue, givt := 0, 0.0, 0
	byDSP, bySSP := map[string]int{}, map[string]int{}
	var lats []float64
	for _, r := range results {
		if r.Sito == "" {
			continue
		}
		if r.Filtrato != "" {
			givt++
			continue
		}
		lats = append(lats, r.TotaleMs)
		if r.Venduto {
			sold++
			revenue += r.NettoCPM / 1000
			byDSP[r.DSP]++
			bySSP[r.SSP]++
		}
	}
	sort.Float64s(lats)
	q := func(p float64) float64 {
		if len(lats) == 0 {
			return 0
		}
		return lats[int(float64(len(lats)-1)*p)]
	}

	fmt.Printf("\n=== Riepilogo lato editore (%s) ===\n\n", results[0].Modalita)
	fmt.Printf("impression richieste: %d in %s (%d in parallelo), errori: %d\n", n, wall.Round(time.Millisecond), conc, errs)
	fmt.Printf("vendute: %d (%.0f%%), ricavo netto editore: %.4f €, eCPM netto: %.2f €\n", sold, 100*float64(sold)/float64(max(n, 1)), revenue, ecpm(revenue, sold))
	fmt.Printf("vittorie per SSP: %v, per DSP: %v\n", bySSP, byDSP)
	fmt.Printf("dopo la vittoria: impression %d, misurabili %d, viewable %d (%.0f%% delle misurabili), clic %d, visite %d, acquisti %d\n",
		f.Impressions, f.Measurable, f.Viewable, 100*float64(f.Viewable)/float64(max(f.Measurable, 1)), f.Clicks, f.Visits, f.Purchases)
	fmt.Printf("traffico non valido (GIVT): %d richieste da bot dichiarati, scartate prima dell'asta e mai fatturate\n", givt)
	if farmed := count(farm); farmed > 0 {
		fmt.Printf("click-farm (SIVT): %d richieste con user agent umano, passano il filtro GIVT: le segnala l'antifrode sul bus (fraud.alerts)\n", farmed)
	}
	fmt.Printf("SSP contraffatta (ssp-x si spaccia per gazzetta.local): %d richieste, vendute %d\n", spoofed, spoofSold)
	fmt.Printf("latenza vista dall'editore (ms): p50 %.1f  p95 %.1f  p99 %.1f  max %.1f\n", q(.50), q(.95), q(.99), q(1))

	fmt.Printf("\n=== DSP: richieste rifiutate dalla verifica di filiera ===\n\n")
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "DSP\tRICHIESTE\tGIVT\tNON AUTORIZZATE\tNODO NON VERIFICABILE\tSPO\tALTRO")
	for _, name := range []string{"alfa", "beta", "lenta"} {
		var st struct {
			Richieste int64            `json:"richieste"`
			Rifiutate map[string]int64 `json:"rifiutate"`
		}
		if _, err := httpx.GetJSON(context.Background(), dspStats[name]+"/stats", &st); err != nil {
			continue
		}
		r := st.Rifiutate
		other := r["schain_assente"] + r["catena_incompleta"] + r["ads_txt_assente"]
		fmt.Fprintf(tw, "%s\t%d\t%d\t%d\t%d\t%d\t%d\n", name, st.Richieste, r["givt"], r["non_autorizzato"], r["nodo_non_verificabile"], r["spo"], other)
	}
	tw.Flush()

	fmt.Printf("\n=== Ad server /stats ===\n\n")
	printJSON(ssp + "/stats")
	fmt.Printf("\n=== Ad Exchange A /stats ===\n\n")
	printJSON(exchange + "/stats")
	fmt.Printf("\n=== Trading Desk /report (lato investitori) ===\n\n")
	var report []map[string]any
	if _, err := httpx.GetJSON(context.Background(), td+"/report", &report); err == nil {
		tw = tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "CAMPAGNA\tDSP\tFATTURATE\tSPESO €\teCPM €\tVISITE\tCONV.\tCPA €\tROAS\tPACING\tRITMO")
		for _, r := range report {
			fmt.Fprintf(tw, "%v\t%v\t%v\t%.4f\t%v\t%v\t%v\t%v\t%v\t%v\t%v\n", r["campagna"], r["dsp"], r["impression_vinte"], r["speso_eur"],
				r["ecpm_eur"], r["visite"], r["conversioni"], r["cpa_eur"], r["roas"], r["pacing"], r["ritmo"])
		}
		tw.Flush()
	}
	if errs > 0 {
		os.Exit(1)
	}
}

func adURL(base, mode, site, slot, user, section string, consent bool) string {
	u := fmt.Sprintf("%s/ad?site=%s&slot=%s&user=%s&section=%s", base, url.QueryEscape(site), url.QueryEscape(slot),
		url.QueryEscape(user), url.QueryEscape(section))
	if !consent {
		u += "&consent=0"
	}
	if mode != "" {
		u += "&mode=" + url.QueryEscape(mode)
	}
	return u
}

func continuous(ssp, mode string, consentRate, rate int, rng *rand.Rand) {
	fmt.Printf("traffico continuo verso %s: %d impression al secondo (Ctrl+C per fermare)\n", ssp, rate)
	var sent, sold, errs int64
	var mu sync.Mutex
	tick := time.NewTicker(time.Second / time.Duration(rate))
	report := time.NewTicker(10 * time.Second)
	for {
		select {
		case <-report.C:
			mu.Lock()
			fmt.Printf("%s inviate %d, vendute %d, errori %d\n", time.Now().Format("15:04:05"), sent, sold, errs)
			mu.Unlock()
		case <-tick.C:
			p := pages[rng.Intn(len(pages))]
			u := adURL(ssp, mode, p.site, p.slot, users[rng.Intn(len(users))], sections[rng.Intn(len(sections))], rng.Intn(100) < consentRate)
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				var r adResult
				_, err := httpx.GetJSON(ctx, u, &r)
				mu.Lock()
				defer mu.Unlock()
				sent++
				if err != nil {
					errs++
				} else if r.Venduto {
					sold++
				}
			}()
		}
	}
}

func count(flags []bool) int {
	n := 0
	for _, f := range flags {
		if f {
			n++
		}
	}
	return n
}

func ecpm(revenue float64, sold int) float64 {
	if sold == 0 {
		return 0
	}
	return revenue / float64(sold) * 1000
}

func strip(html string) string {
	if i := strings.Index(html, ">"); i >= 0 {
		html = html[i+1:]
	}
	return strings.TrimSuffix(html, "</div>")
}

func printJSON(u string) {
	var v any
	if _, err := httpx.GetJSON(context.Background(), u, &v); err != nil {
		fmt.Println("non disponibile:", err)
		return
	}
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}

func waitReady(u string) {
	for i := 0; i < 50; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		status, err := httpx.GetJSON(ctx, u, nil)
		cancel()
		if err == nil && status == 200 {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Fprintln(os.Stderr, "l'ad server non risponde su", u)
	os.Exit(1)
}

func spoof(base string, n int, rng *rand.Rand) (sent, sold int) {
	if base == "" {
		return 0, 0
	}
	for i := 0; i < n; i++ {
		p := pages[rng.Intn(len(pages))]
		u := fmt.Sprintf("%s/ad?site=%s&slot=%s&user=%s", base, url.QueryEscape(p.site), url.QueryEscape(p.slot), url.QueryEscape(users[rng.Intn(len(users))]))
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		var r adResult
		_, err := httpx.GetJSONAs(ctx, u, humanUA, &r)
		cancel()
		if err != nil {
			continue
		}
		sent++
		if r.Venduto {
			sold++
		}
	}
	return sent, sold
}
