// Inventario dell'editore: spazi, formati e floor; lo leggono l'ad server dell'editore e le SSP a cui lo affida.
package inventory

import "fmt"

type Slot struct {
	W, H  int
	Floor float64
}

func (s Slot) Size() string { return fmt.Sprintf("%dx%d", s.W, s.H) }

type Site struct {
	Domain string
	Cat    []string
	Slots  map[string]Slot
}

var Sites = map[string]Site{
	"gazzetta.local": {"gazzetta.local", []string{"sport"}, map[string]Slot{
		"top":    {728, 90, 1.00},
		"box":    {300, 250, 3.00},
		"box2":   {300, 250, 1.20},
		"mobile": {320, 50, 0.50},
	}},
}

var Sections = []string{"calcio", "motori", "tennis", "ciclismo", "basket", "volley"}

func Section(s string) string {
	for _, x := range Sections {
		if x == s {
			return x
		}
	}
	return ""
}

func Lookup(site, slot string) (Site, Slot, error) {
	st, ok := Sites[site]
	if !ok {
		return Site{}, Slot{}, fmt.Errorf("sito non in inventario")
	}
	sl, ok := st.Slots[slot]
	if !ok {
		return Site{}, Slot{}, fmt.Errorf("slot non in inventario")
	}
	return st, sl, nil
}

func HouseAd(s Slot) string {
	return fmt.Sprintf(`<div class="ad house" style="box-sizing:border-box;width:%dpx;height:%dpx;background:#f4c9d6;color:#16161a;font:14px/1.3 Georgia,serif;padding:10px 12px;display:flex;flex-direction:column;justify-content:center">`+
		`<strong>Gazzetta Locale</strong><span>Abbonati: tutto lo sport, senza pubblicità</span><small style="font-family:system-ui;opacity:.7">annuncio della casa · impression invenduta</small></div>`, s.W, s.H)
}
