// Antifrode comportamentale (SIVT): per utente, raffica di clic in un minuto o CTR impossibile su dieci minuti; segnala ogni evento dell'utente nella finestra.
package antifrode

import "time"

const (
	RuleBurst = "raffica_clic"
	RuleCTR   = "ctr_anomalo"

	window      = 10 * time.Minute
	burstWindow = time.Minute
	burstClicks = 10
	ctrMinImps  = 5
	ctrMinRatio = 0.5
)

type Event struct {
	TID      string    `json:"tid"`
	Type     string    `json:"type"`
	UserID   string    `json:"user_id"`
	SSP      string    `json:"ssp"`
	DSP      string    `json:"dsp"`
	Campaign string    `json:"campaign"`
	Gross    float64   `json:"gross"`
	At       time.Time `json:"at"`
}

type Alert struct {
	ID         string    `json:"id"`
	Rule       string    `json:"rule"`
	UserID     string    `json:"user_id"`
	TID        string    `json:"tid"`
	Type       string    `json:"type"`
	SSP        string    `json:"ssp"`
	DSP        string    `json:"dsp"`
	Campaign   string    `json:"campaign"`
	Gross      float64   `json:"gross"`
	EventAt    time.Time `json:"event_at"`
	DetectedAt time.Time `json:"detected_at"`
}

type user struct {
	recent       []Event
	alerted      map[string]bool
	flaggedUntil time.Time
	rule         string
	latest       time.Time
}

type Detector struct {
	Now   func() time.Time
	users map[string]*user
	seen  int
}

func NewDetector() *Detector { return &Detector{Now: time.Now, users: map[string]*user{}} }

func (d *Detector) Observe(e Event) []Alert {
	if e.UserID == "" {
		return nil
	}
	u := d.users[e.UserID]
	if u == nil {
		u = &user{alerted: map[string]bool{}}
		d.users[e.UserID] = u
	}
	if id := e.TID + ":" + e.Type; u.alerted[id] {
		return nil
	}
	if e.At.After(u.latest) {
		u.latest = e.At
	}
	u.recent = append(u.recent, e)
	u.prune()
	if d.seen++; d.seen%5000 == 0 {
		d.forgetIdle()
	}

	if rule := u.evaluate(); rule != "" {
		u.rule, u.flaggedUntil = rule, u.latest.Add(window)
	}
	if !u.latest.Before(u.flaggedUntil) {
		return nil
	}
	var out []Alert
	for _, r := range u.recent {
		id := r.TID + ":" + r.Type
		if u.alerted[id] {
			continue
		}
		u.alerted[id] = true
		out = append(out, Alert{ID: id, Rule: u.rule, UserID: r.UserID, TID: r.TID, Type: r.Type, SSP: r.SSP, DSP: r.DSP,
			Campaign: r.Campaign, Gross: r.Gross, EventAt: r.At, DetectedAt: d.Now().UTC()})
	}
	return out
}

func (u *user) prune() {
	cut := u.latest.Add(-window)
	keep := u.recent[:0]
	for _, r := range u.recent {
		if r.At.After(cut) {
			keep = append(keep, r)
		} else {
			delete(u.alerted, r.TID+":"+r.Type)
		}
	}
	u.recent = keep
}

func (u *user) evaluate() string {
	imps, clicks, burst := 0, 0, 0
	burstCut := u.latest.Add(-burstWindow)
	for _, r := range u.recent {
		switch r.Type {
		case "imp":
			imps++
		case "click":
			clicks++
			if r.At.After(burstCut) {
				burst++
			}
		}
	}
	switch {
	case burst >= burstClicks:
		return RuleBurst
	case imps >= ctrMinImps && float64(clicks) >= ctrMinRatio*float64(imps):
		return RuleCTR
	}
	return ""
}

func (d *Detector) forgetIdle() {
	var latest time.Time
	for _, u := range d.users {
		if u.latest.After(latest) {
			latest = u.latest
		}
	}
	for id, u := range d.users {
		if u.latest.Before(latest.Add(-window)) {
			delete(d.users, id)
		}
	}
}
