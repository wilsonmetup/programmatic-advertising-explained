package supply

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestCacheCaricaIFilePubbliciETieneIlVecchioSeLaFonteCade(t *testing.T) {
	var down atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() {
			http.Error(w, "giù", http.StatusBadGateway)
			return
		}
		switch r.URL.Path {
		case "/ads.txt":
			w.Write([]byte("ssp-a.example, pub-gz-a, DIRECT\n"))
		case "/ssp-a/sellers.json":
			w.Write([]byte(`{"version":"1.0","sellers":[{"seller_id":"pub-gz-a","seller_type":"PUBLISHER","domain":"gazzetta.local"}]}`))
		case "/exchange-a/sellers.json":
			w.Write([]byte(`{"version":"1.0","sellers":[{"seller_id":"ssp-a","seller_type":"INTERMEDIARY"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewCache(
		map[string]string{"gazzetta.local": srv.URL + "/ads.txt"},
		map[string]string{"ssp-a.example": srv.URL + "/ssp-a/sellers.json", "exchange-a.example": srv.URL + "/exchange-a/sellers.json"},
	)
	req := request("gazzetta.local", human, chain("ssp-a.example", "pub-gz-a", "exchange-a.example", "ssp-a"))
	if v := c.Directory().Screen(req, false); v.OK {
		t.Fatalf("prima del primo caricamento non si verifica niente: verdetto %+v", v)
	}
	if missing := c.Refresh(context.Background()); missing != 0 {
		t.Fatalf("fonti mancanti dopo il caricamento = %d, attese 0", missing)
	}
	if v := c.Directory().Screen(req, false); !v.OK {
		t.Fatalf("dopo il caricamento: verdetto %+v, atteso OK", v)
	}
	if st := c.Status(); st.Missing != 0 || st.Updated.IsZero() || len(st.AdsTxt["gazzetta.local"]) != 1 || len(st.Sellers) != 2 {
		t.Fatalf("stato dopo il caricamento: %+v", st)
	}
	ok := c.Status().Updated
	down.Store(true)
	if missing := c.Refresh(context.Background()); missing != 3 {
		t.Fatalf("fonti mancanti con il server giù = %d, attese 3", missing)
	}
	if v := c.Directory().Screen(req, false); !v.OK {
		t.Fatalf("fonte caduta: la cache deve tenere l'ultima copia buona, verdetto %+v", v)
	}
	if st := c.Status(); st.Missing != 3 || !st.Updated.Equal(ok) {
		t.Fatalf("con le fonti giù: mancanti %d (attese 3), aggiornata %v (attesa l'ultima buona %v)", st.Missing, st.Updated, ok)
	}
}
