// Cache dei file pubblici di filiera: si ricarica a intervalli, mai durante l'asta; se una fonte cade resta l'ultima copia buona.
package supply

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Cache struct {
	adsURLs, sellersURLs map[string]string
	client               *http.Client

	mu      sync.RWMutex
	dir     Directory
	updated time.Time
	missing int
}

func NewCache(adsTxt, sellers map[string]string) *Cache {
	return &Cache{
		adsURLs: adsTxt, sellersURLs: sellers, client: &http.Client{Timeout: 2 * time.Second},
		dir: Directory{AdsTxt: map[string]AdsTxt{}, Sellers: map[string]SellersJSON{}},
	}
}

func (c *Cache) fetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}

func (c *Cache) Refresh(ctx context.Context) int {
	missing := 0
	ads := map[string]AdsTxt{}
	for domain, url := range c.adsURLs {
		b, err := c.fetch(ctx, url)
		if err != nil {
			missing++
			continue
		}
		ads[strings.ToLower(domain)] = ParseAdsTxt(string(b))
	}
	sellers := map[string]SellersJSON{}
	for asi, url := range c.sellersURLs {
		var s SellersJSON
		b, err := c.fetch(ctx, url)
		if err == nil {
			err = json.Unmarshal(b, &s)
		}
		if err != nil {
			missing++
			continue
		}
		sellers[strings.ToLower(asi)] = s
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range c.dir.AdsTxt {
		if _, ok := ads[k]; !ok {
			ads[k] = v
		}
	}
	for k, v := range c.dir.Sellers {
		if _, ok := sellers[k]; !ok {
			sellers[k] = v
		}
	}
	c.dir = Directory{AdsTxt: ads, Sellers: sellers}
	c.missing = missing
	if missing == 0 {
		c.updated = time.Now()
	}
	return missing
}

type Status struct {
	AdsTxt  map[string]AdsTxt      `json:"ads_txt"`
	Sellers map[string]SellersJSON `json:"sellers"`
	Updated time.Time              `json:"aggiornata"`
	Missing int                    `json:"fonti_mancanti"`
}

func (c *Cache) Status() Status {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return Status{AdsTxt: c.dir.AdsTxt, Sellers: c.dir.Sellers, Updated: c.updated, Missing: c.missing}
}

func (c *Cache) Directory() Directory {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.dir
}
