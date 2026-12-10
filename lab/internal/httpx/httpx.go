// Utilità condivise: un client HTTP con connessioni riusate (in un'asta da pochi ms l'handshake TCP pesa) e JSON.
package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

var Client = &http.Client{
	Transport: &http.Transport{
		DialContext:         (&net.Dialer{Timeout: 50 * time.Millisecond, KeepAlive: 30 * time.Second}).DialContext,
		MaxIdleConns:        512,
		MaxIdleConnsPerHost: 128,
		IdleConnTimeout:     90 * time.Second,
	},
}

func Env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func EnvInt(key string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return v
	}
	return def
}

func Pairs(spec string) ([]string, map[string]string) {
	var order []string
	out := map[string]string{}
	for _, part := range strings.Split(spec, ",") {
		if k, v, ok := strings.Cut(strings.TrimSpace(part), "="); ok {
			order = append(order, k)
			out[k] = v
		}
	}
	return order, out
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func ReadJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func PostJSON(ctx context.Context, url string, in, out any) (int, error) {
	body, err := json.Marshal(in)
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	return do(req, out)
}

func GetJSON(ctx context.Context, url string, out any) (int, error) {
	return GetJSONAs(ctx, url, "", out)
}

func GetJSONAs(ctx context.Context, url, userAgent string, out any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	if userAgent != "" {
		req.Header.Set("User-Agent", userAgent)
	}
	return do(req, out)
}

func do(req *http.Request, out any) (int, error) {
	resp, err := Client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNoContent || out == nil {
		return resp.StatusCode, nil
	}
	if resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("%s %s: HTTP %d", req.Method, req.URL, resp.StatusCode)
	}
	return resp.StatusCode, json.NewDecoder(resp.Body).Decode(out)
}

func Notify(url, what string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	status, err := GetJSON(ctx, url, nil)
	if err == nil && status >= 300 {
		err = fmt.Errorf("HTTP %d", status)
	}
	if err != nil {
		log.Printf("%s fallita: %v", what, err)
	}
}

func Serve(name, addr string, h http.Handler) {
	mux := http.NewServeMux()
	mux.Handle("/", h)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	log.Printf("[%s] in ascolto su %s", name, addr)
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 2 * time.Second}
	log.Fatal(srv.ListenAndServe())
}

func Ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
