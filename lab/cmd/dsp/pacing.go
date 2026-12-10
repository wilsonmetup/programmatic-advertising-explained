// Pacing uniforme: la spesa non deve superare la quota lineare del budget per il tempo di volo trascorso.
package main

import (
	"math"
	"time"
)

const pacingTolerance = 0.01

func paced(c campaign, spent float64, now time.Time) bool {
	if c.Pacing != "even" || c.FlightSeconds <= 0 || c.Start.IsZero() {
		return true
	}
	frac := math.Min(math.Max(now.Sub(c.Start).Seconds()/float64(c.FlightSeconds), 0), 1)
	return spent <= c.Budget*frac+c.Budget*pacingTolerance
}
