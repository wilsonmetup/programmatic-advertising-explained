// Lettori simulati dopo la vittoria: rendering, viewability per posizione, clic, visita e acquisto, decisi dal seme.
package main

import (
	"context"
	"fmt"
	"math/rand"
	"net/url"
	"sync"
	"time"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/httpx"
)

var viewRate = map[string]float64{"top": 0.55, "box": 0.70, "box2": 0.40, "mobile": 0.80}

const (
	renderRate     = 0.97
	measurableRate = 0.90
	clickRate      = 0.02
	visitRate      = 0.90
	purchaseRate   = 0.25
)

type funnel struct {
	Won, Impressions, Measurable, Viewable, Clicks, Visits, Purchases int
}

type action struct {
	tid, campaign, slot                          string
	render, measurable, view, click, visit, buy bool
}

func plan(results []adResult, farm []bool, rng *rand.Rand) []action {
	var out []action
	for i, r := range results {
		if !r.Venduto || r.ID == "" {
			continue
		}
		a := action{tid: r.ID, campaign: r.Campagna, slot: r.Slot}
		if farm[i] {
			a.render, a.measurable, a.click = true, true, true
			out = append(out, a)
			continue
		}
		a.render = rng.Float64() < renderRate
		a.measurable = a.render && rng.Float64() < measurableRate
		a.view = a.measurable && rng.Float64() < viewRate[r.Slot]
		a.click = a.render && rng.Float64() < clickRate
		a.visit = a.click && rng.Float64() < visitRate
		a.buy = a.visit && rng.Float64() < purchaseRate
		out = append(out, a)
	}
	return out
}

func behave(adURL, td string, acts []action, conc int) funnel {
	var f funnel
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, conc)
	event := func(tid, typ string, measurable bool) {
		m := "1"
		if !measurable {
			m = "0"
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		httpx.GetJSON(ctx, fmt.Sprintf("%s/event?tid=%s&type=%s&m=%s", adURL, url.QueryEscape(tid), typ, m), nil)
	}
	pixel := func(cmp, tid, ev string) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		httpx.PostJSON(ctx, td+"/pixel", map[string]string{"campaign_id": cmp, "tid": tid, "event": ev}, nil)
	}
	for _, a := range acts {
		wg.Add(1)
		sem <- struct{}{}
		go func(a action) {
			defer wg.Done()
			defer func() { <-sem }()
			if a.render {
				event(a.tid, "imp", a.measurable)
			}
			if a.view {
				event(a.tid, "view", true)
			}
			if a.click {
				event(a.tid, "click", a.measurable)
			}
			if a.visit {
				pixel(a.campaign, a.tid, "visit")
			}
			if a.buy {
				pixel(a.campaign, a.tid, "purchase")
			}
			mu.Lock()
			defer mu.Unlock()
			f.Won++
			for _, x := range []struct {
				ok bool
				n  *int
			}{{a.render, &f.Impressions}, {a.measurable, &f.Measurable}, {a.view, &f.Viewable}, {a.click, &f.Clicks}, {a.visit, &f.Visits}, {a.buy, &f.Purchases}} {
				if x.ok {
					*x.n++
				}
			}
		}(a)
	}
	wg.Wait()
	return f
}
