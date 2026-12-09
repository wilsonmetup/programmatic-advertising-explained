// DMP: raccoglie eventi sugli utenti (first e third party), li normalizza in segmenti e li serve alle DSP in pochi µs.
package main

import (
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/httpx"
)

type event struct {
	UserID string `json:"user_id"`
	Source string `json:"source"`
	Kind   string `json:"kind"`
	Value  string `json:"value"`
}

type profile struct {
	UserID   string          `json:"user_id"`
	Segments []string        `json:"segments"`
	Sources  map[string]int  `json:"sources"`
	Updated  time.Time       `json:"updated"`
	set      map[string]bool `json:"-"`
}

type store struct {
	mu    sync.RWMutex
	users map[string]*profile
}

var rules = map[string]map[string]string{
	"page_view": {
		"sport": "appassionato-sport", "running": "runner", "auto": "in-mercato-auto",
		"viaggi": "viaggiatore", "cucina": "foodie", "tech": "tech-enthusiast", "finanza": "investitore",
		"calcio": "tifoso-calcio", "motori": "appassionato-motori", "tennis": "appassionato-tennis",
		"basket": "appassionato-basket", "ciclismo": "ciclista", "volley": "appassionato-sport",
		"altri sport": "appassionato-sport",
	},
	"purchase": {"scarpe-running": "acquirente-sportivo", "smartphone": "acquirente-tech", "volo": "viaggiatore-frequente"},
	"crm":      {"cliente": "cliente-esistente", "newsletter": "iscritto-newsletter"},
	"geo":      {"milano": "geo-milano", "roma": "geo-roma", "napoli": "geo-napoli"},
	"age":      {"18-24": "eta-18-24", "25-34": "eta-25-34", "35-54": "eta-35-54", "55+": "eta-55-plus"},
}

func (s *store) ingest(e event) bool {
	seg, ok := rules[strings.ToLower(e.Kind)][strings.ToLower(e.Value)]
	if !ok || e.UserID == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.users[e.UserID]
	if p == nil {
		p = &profile{UserID: e.UserID, Sources: map[string]int{}, set: map[string]bool{}}
		s.users[e.UserID] = p
	}
	p.Sources[e.Source]++
	if !p.set[seg] {
		p.set[seg] = true
		p.Segments = append(p.Segments, seg)
		sort.Strings(p.Segments)
	}
	p.Updated = time.Now()
	return true
}

func (s *store) seed() {
	seed := []event{
		{"u-001", "first-party", "page_view", "running"}, {"u-001", "first-party", "purchase", "scarpe-running"},
		{"u-001", "third-party", "geo", "milano"}, {"u-001", "third-party", "age", "25-34"},
		{"u-002", "first-party", "page_view", "auto"}, {"u-002", "third-party", "geo", "roma"},
		{"u-002", "third-party", "age", "35-54"}, {"u-002", "first-party", "crm", "newsletter"},
		{"u-003", "first-party", "page_view", "viaggi"}, {"u-003", "first-party", "purchase", "volo"},
		{"u-003", "third-party", "geo", "napoli"},
		{"u-004", "first-party", "page_view", "tech"}, {"u-004", "first-party", "purchase", "smartphone"},
		{"u-004", "first-party", "crm", "cliente"}, {"u-004", "third-party", "age", "18-24"},
		{"u-005", "first-party", "page_view", "cucina"}, {"u-005", "third-party", "geo", "milano"},
		{"u-006", "first-party", "page_view", "finanza"}, {"u-006", "third-party", "age", "55+"},
		{"u-007", "first-party", "page_view", "sport"}, {"u-007", "first-party", "page_view", "running"},
		{"u-007", "third-party", "geo", "roma"},
		{"u-001", "first-party", "page_view", "calcio"}, {"u-002", "first-party", "page_view", "motori"},
		{"u-004", "first-party", "page_view", "calcio"}, {"u-006", "first-party", "page_view", "tennis"},
		{"u-007", "first-party", "page_view", "tennis"},
	}
	for _, e := range seed {
		s.ingest(e)
	}
}

func main() {
	s := &store{users: map[string]*profile{}}
	s.seed()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /events", func(w http.ResponseWriter, r *http.Request) {
		var evs []event
		if err := httpx.ReadJSON(r, &evs); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		n := 0
		for _, e := range evs {
			if s.ingest(e) {
				n++
			}
		}
		httpx.WriteJSON(w, http.StatusAccepted, map[string]int{"ricevuti": len(evs), "normalizzati": n})
	})
	mux.HandleFunc("GET /users/{id}/segments", func(w http.ResponseWriter, r *http.Request) {
		s.mu.RLock()
		p := s.users[r.PathValue("id")]
		var segs []string
		if p != nil {
			segs = append(segs, p.Segments...)
		}
		s.mu.RUnlock()
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"user_id": r.PathValue("id"), "segments": segs})
	})
	mux.HandleFunc("GET /users", func(w http.ResponseWriter, _ *http.Request) {
		s.mu.RLock()
		defer s.mu.RUnlock()
		out := make([]*profile, 0, len(s.users))
		for _, p := range s.users {
			out = append(out, p)
		}
		sort.Slice(out, func(i, j int) bool { return out[i].UserID < out[j].UserID })
		httpx.WriteJSON(w, http.StatusOK, out)
	})
	httpx.Serve("dmp", httpx.Env("ADDR", ":8085"), mux)
}
