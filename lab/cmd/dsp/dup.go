// Richieste duplicate per la stessa opportunità (source.tid): variazione se arriva da un percorso nuovo, replica se dallo stesso.
package main

import (
	"sync"
	"time"
)

type dupStats struct {
	Requests      int64         `json:"richieste"`
	WithoutTID    int64         `json:"senza_tid"`
	Opportunities int64         `json:"opportunita"`
	Variations    int64         `json:"variazioni"`
	Replications  int64         `json:"repliche"`
	ByPaths       map[int]int64 `json:"opportunita_per_percorsi"`
}

type opportunity struct {
	first time.Time
	paths map[string]bool
}

type duplicates struct {
	mu  sync.Mutex
	ttl time.Duration
	m   map[string]*opportunity
	s   dupStats
}

func newDuplicates(ttl time.Duration) *duplicates {
	return &duplicates{ttl: ttl, m: map[string]*opportunity{}, s: dupStats{ByPaths: map[int]int64{}}}
}

func (d *duplicates) observe(tid, path string, at time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.s.Requests++
	if tid == "" {
		d.s.WithoutTID++
		return
	}
	o := d.m[tid]
	if o != nil && at.Sub(o.first) > d.ttl {
		o = nil
	}
	switch {
	case o == nil:
		d.m[tid] = &opportunity{first: at, paths: map[string]bool{path: true}}
		d.s.Opportunities++
		d.s.ByPaths[1]++
	case o.paths[path]:
		d.s.Replications++
	default:
		d.s.ByPaths[len(o.paths)]--
		o.paths[path] = true
		d.s.ByPaths[len(o.paths)]++
		d.s.Variations++
	}
	if d.s.Requests%5000 == 0 {
		for k, v := range d.m {
			if at.Sub(v.first) > d.ttl {
				delete(d.m, k)
			}
		}
	}
}

func (d *duplicates) stats() dupStats {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := d.s
	out.ByPaths = make(map[int]int64, len(d.s.ByPaths))
	for k, v := range d.s.ByPaths {
		if v > 0 {
			out.ByPaths[k] = v
		}
	}
	return out
}
