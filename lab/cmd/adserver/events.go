// Eventi dopo la decisione: impression (fa partire la billing notice), viewable e clic, uno per tipo e per opportunità.
package main

import (
	"sync"
	"time"
)

const (
	EventImpression = "imp"
	EventView       = "view"
	EventClick      = "click"
)

type served struct {
	burl, ssp, dsp, campaign, slot, user string
	gross                          float64
}

type entry struct {
	s    served
	at   time.Time
	seen map[string]bool
}

type events struct {
	mu  sync.Mutex
	ttl time.Duration
	m   map[string]*entry
	n   int
}

func newEvents(ttl time.Duration) *events { return &events{ttl: ttl, m: map[string]*entry{}} }

func (e *events) served(tid string, s served, at time.Time) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.m[tid] = &entry{s: s, at: at, seen: map[string]bool{}}
	if e.n++; e.n%1000 == 0 {
		for k, v := range e.m {
			if at.Sub(v.at) > e.ttl {
				delete(e.m, k)
			}
		}
	}
}

func (e *events) accept(tid, typ string, now time.Time) (served, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	en := e.m[tid]
	if en == nil || now.Sub(en.at) > e.ttl || en.seen[typ] || (typ != EventImpression && !en.seen[EventImpression]) {
		return served{}, false
	}
	en.seen[typ] = true
	return en.s, true
}
