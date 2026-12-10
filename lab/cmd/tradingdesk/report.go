// Report dell'investitore: impression fatturate, visite arrivate, conversioni e ritmo di spesa rispetto al bersaglio lineare.
package main

import (
	"fmt"
	"math"
	"time"
)

type row struct {
	Campaign    string  `json:"campagna"`
	Advertiser  string  `json:"investitore"`
	DSP         string  `json:"dsp"`
	Wins        int     `json:"impression_vinte"`
	Spent       float64 `json:"speso_eur"`
	Budget      float64 `json:"budget_eur"`
	ECPM        string  `json:"ecpm_eur"`
	Clicks      int     `json:"visite"`
	CTR         string  `json:"ctr_pct"`
	Conversions int     `json:"conversioni"`
	Revenue     float64 `json:"ricavi_eur"`
	CPA         string  `json:"cpa_eur"`
	ROAS        string  `json:"roas"`
	Pacing      string  `json:"pacing"`
	Expected    float64 `json:"atteso_eur"`
	Rhythm      string  `json:"ritmo"`
}

func ratio(num, den float64, scale float64) string {
	if den <= 0 || num <= 0 {
		return "-"
	}
	return fmt.Sprintf("%.2f", num/den*scale)
}

func reportRow(c Campaign, now time.Time) row {
	r := row{Campaign: c.ID, Advertiser: c.Advertiser, DSP: c.DSP, Wins: c.Wins, Spent: c.Spent, Budget: c.Budget,
		Clicks: c.Clicks, Conversions: c.Conversions, Revenue: c.Revenue, Pacing: c.Pacing, Rhythm: "-",
		ECPM: ratio(c.Spent, float64(c.Wins), 1000), CTR: ratio(float64(c.Clicks), float64(c.Wins), 100),
		CPA: ratio(c.Spent, float64(c.Conversions), 1), ROAS: ratio(c.Revenue, c.Spent, 1)}
	if c.Pacing == "even" && c.FlightSeconds > 0 && !c.Start.IsZero() {
		frac := math.Min(math.Max(now.Sub(c.Start).Seconds()/float64(c.FlightSeconds), 0), 1)
		r.Expected = math.Round(c.Budget*frac*1e4) / 1e4
		switch {
		case c.Spent > r.Expected+c.Budget*0.01:
			r.Rhythm = "overpacing"
		case c.Spent < r.Expected*0.8:
			r.Rhythm = "underpacing"
		default:
			r.Rhythm = "in linea"
		}
	}
	return r
}
