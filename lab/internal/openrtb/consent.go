// Segnali di privacy e contesto della bid request: chi può essere profilato e di cosa parla la pagina.
package openrtb

import "slices"

type Regs struct {
	GDPR int `json:"gdpr"`
}

const (
	ConsentGranted = "lab-tcf-v1:1"
	ConsentDenied  = "lab-tcf-v1:0"
)

func (r BidRequest) Personalised() bool {
	if r.Regs == nil || r.Regs.GDPR != 1 {
		return true
	}
	return r.User != nil && r.User.Consent == ConsentGranted
}

func (r BidRequest) ContextCategories() []string {
	if r.Site == nil {
		return nil
	}
	out := slices.Clone(r.Site.Cat)
	if r.Site.Content != nil {
		for _, c := range r.Site.Content.Cat {
			if !slices.Contains(out, c) {
				out = append(out, c)
			}
		}
	}
	return out
}
