// Frequency cap: quante impression fatturate ha già visto un lettore per campagna, in una finestra mobile.
package main

import (
	"sync"
	"time"
)

type frequency struct {
	mu   sync.Mutex
	seen map[string][]time.Time
}

func newFrequency() *frequency { return &frequency{seen: map[string][]time.Time{}} }

func (f *frequency) add(uid, cmp string, at time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	k := uid + "|" + cmp
	f.seen[k] = append(f.seen[k], at)
}

func (f *frequency) count(uid, cmp string, now time.Time, window time.Duration) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	k := uid + "|" + cmp
	kept := f.seen[k][:0]
	for _, t := range f.seen[k] {
		if now.Sub(t) < window {
			kept = append(kept, t)
		}
	}
	f.seen[k] = kept
	return len(kept)
}
