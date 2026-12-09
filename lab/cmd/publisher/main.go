// Publisher: simula utenti che aprono pagine degli editori, poi stampa esiti, prezzi e latenze delle aste.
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

var users = []string{"u-001", "u-002", "u-003", "u-004", "u-005", "u-006", "u-007", "u-sconosciuto-1", "u-sconosciuto-2", ""}

func main() {
	ssp := httpx.Env("SSP_URL", "http://localhost:8081")
	exchange := httpx.Env("EXCHANGE_URL", "http://localhost:8080")
	td := httpx.Env("TD_URL", "http://localhost:8086")
	n := httpx.EnvInt("REQUESTS", 300)
	conc := httpx.EnvInt("CONCURRENCY", 16)
	show := httpx.EnvInt("SHOW", 8)
	rng := rand.New(rand.NewSource(int64(httpx.EnvInt("SEED", 42))))

	waitReady(ssp + "/healthz")
	if rate := httpx.EnvInt("RATE", 0); rate > 0 {
		continuous(ssp, rate, rng)
		return
	}

	type job struct{ site, slot, user string }
	jobs := make([]job, n)
	for i := range jobs {
		p := pages[rng.Intn(len(pages))]
		jobs[i] = job{p.site, p.slot, users[rng.Intn(len(users))]}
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
			u := fmt.Sprintf("%s/ad?site=%s&slot=%s&user=%s", ssp, url.QueryEscape(j.site), url.QueryEscape(j.slot), url.QueryEscape(j.user))
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if _, err := httpx.GetJSON(ctx, u, &results[i]); err != nil {
				mu.Lock()
				errs++
				mu.Unlock()
			}
		}(i, j)
	}
	wg.Wait()
	wall := time.Since(start)

	fmt.Printf("\n=== Prime %d aste (una per impression) ===\n\n", show)
	for _, r := range results[:min(show, n)] {
		user := r.Utente
		if user == "" {
			user = "(anonimo)"
		}
		if r.Venduto {
			fmt.Printf("%-14s %-7s utente %-16s floor %.2f -> VENDUTA a %-6s campagna %-11s %.2f € CPM in %.1f ms\n   %s\n",
				r.Sito, r.Slot, user, r.FloorCPM, r.DSP, r.Campagna, r.PrezzoCPM, r.AstaMs, strip(r.Annuncio))
		} else {
			fmt.Printf("%-14s %-7s utente %-16s floor %.2f -> invenduta, annuncio della casa (%.1f ms)\n",
				r.Sito, r.Slot, user, r.FloorCPM, r.AstaMs)
		}
	}

	sold, revenue := 0, 0.0
	byDSP := map[string]int{}
	var lats []float64
	for _, r := range results {
		if r.Sito == "" {
			continue
		}
		lats = append(lats, r.AstaMs)
		if r.Venduto {
			sold++
			revenue += r.PrezzoCPM / 1000
			byDSP[r.DSP]++
		}
	}
	sort.Float64s(lats)
	q := func(p float64) float64 {
		if len(lats) == 0 {
			return 0
		}
		return lats[int(float64(len(lats)-1)*p)]
	}

	fmt.Printf("\n=== Riepilogo lato editore ===\n\n")
	fmt.Printf("impression richieste: %d in %s (%d in parallelo), errori: %d\n", n, wall.Round(time.Millisecond), conc, errs)
	fmt.Printf("vendute: %d (%.0f%%), ricavo editore: %.4f €, eCPM: %.2f €\n", sold, 100*float64(sold)/float64(max(n, 1)), revenue, ecpm(revenue, sold))
	fmt.Printf("vittorie per DSP: %v\n", byDSP)
	fmt.Printf("latenza asta vista dalla SSP (ms): p50 %.1f  p95 %.1f  p99 %.1f  max %.1f\n", q(.50), q(.95), q(.99), q(1))

	fmt.Printf("\n=== Ad Exchange /stats ===\n\n")
	printJSON(exchange + "/stats")
	fmt.Printf("\n=== Trading Desk /report (lato investitori) ===\n\n")
	var report []map[string]any
	if _, err := httpx.GetJSON(context.Background(), td+"/report", &report); err == nil {
		tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "CAMPAGNA\tINVESTITORE\tDSP\tVINTE\tSPESO €\tBUDGET €\teCPM €")
		for _, r := range report {
			fmt.Fprintf(tw, "%v\t%v\t%v\t%v\t%.4f\t%.2f\t%v\n", r["campagna"], r["investitore"], r["dsp"], r["impression_vinte"], r["speso_eur"], r["budget_eur"], r["ecpm_eur"])
		}
		tw.Flush()
	}
	if errs > 0 {
		os.Exit(1)
	}
}

func continuous(ssp string, rate int, rng *rand.Rand) {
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
			u := fmt.Sprintf("%s/ad?site=%s&slot=%s&user=%s", ssp, url.QueryEscape(p.site), url.QueryEscape(p.slot),
				url.QueryEscape(users[rng.Intn(len(users))]))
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
	fmt.Fprintln(os.Stderr, "la SSP non risponde su", u)
	os.Exit(1)
}
