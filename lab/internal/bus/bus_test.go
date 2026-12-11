package bus

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type produced struct {
	path, contentType string
	body              struct {
		Records []struct {
			Key   string         `json:"key"`
			Value map[string]any `json:"value"`
		} `json:"records"`
	}
}

func proxy(t *testing.T, reply string) (*httptest.Server, func() []produced) {
	var mu sync.Mutex
	var got []produced
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p produced
		p.path, p.contentType = r.URL.Path, r.Header.Get("Content-Type")
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &p.body); err != nil {
			t.Errorf("corpo non JSON: %v (%s)", err, raw)
		}
		mu.Lock()
		got = append(got, p)
		mu.Unlock()
		w.Write([]byte(reply))
	}))
	t.Cleanup(srv.Close)
	return srv, func() []produced { mu.Lock(); defer mu.Unlock(); return append([]produced(nil), got...) }
}

func waitFor(t *testing.T, cond func() bool) {
	deadline := time.Now().Add(3 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("condizione non raggiunta entro 3 s")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestPublishesKeyedRecordsToTheTopicThroughTheHTTPProxy(t *testing.T) {
	srv, got := proxy(t, `{"offsets":[{"partition":0,"offset":0}]}`)
	p := New(srv.URL)
	p.Publish("auction.events", "tid-1", map[string]any{"sold": true})
	p.Publish("auction.events", "tid-2", map[string]any{"sold": false})

	waitFor(t, func() bool { return p.Published.Load() == 2 })
	calls := got()
	if len(calls) != 1 {
		t.Fatalf("attesa una sola chiamata a lotto, avute %d", len(calls))
	}
	c := calls[0]
	if c.path != "/topics/auction.events" {
		t.Errorf("path %q", c.path)
	}
	if c.contentType != "application/vnd.kafka.json.v2+json" {
		t.Errorf("content-type %q", c.contentType)
	}
	if len(c.body.Records) != 2 || c.body.Records[0].Key != "tid-1" || c.body.Records[1].Value["sold"] != false {
		t.Errorf("record %+v", c.body.Records)
	}
}

func TestSeparatesTopicsIntoTheirOwnRequests(t *testing.T) {
	srv, got := proxy(t, `{"offsets":[{"partition":0,"offset":0}]}`)
	p := New(srv.URL)
	p.Publish("ad.decisions", "a", map[string]any{})
	p.Publish("ad.events", "a", map[string]any{})

	waitFor(t, func() bool { return p.Published.Load() == 2 })
	paths := map[string]bool{}
	for _, c := range got() {
		paths[c.path] = true
	}
	if !paths["/topics/ad.decisions"] || !paths["/topics/ad.events"] {
		t.Errorf("path visti %v", paths)
	}
}

func TestCountsARejectedPartitionAsDropped(t *testing.T) {
	srv, _ := proxy(t, `{"offsets":[{"partition":0,"offset":-1,"error_code":3,"error":"unknown topic"}]}`)
	p := New(srv.URL)
	p.retryDelay = time.Millisecond
	p.Publish("auction.events", "tid", map[string]any{})

	waitFor(t, func() bool { return p.Dropped.Load() == 1 })
	if p.Published.Load() != 0 {
		t.Errorf("pubblicati %d con la partizione che rifiuta", p.Published.Load())
	}
}

func TestNeverBlocksTheCallerWhenTheQueueIsFull(t *testing.T) {
	p := &Publisher{url: "http://127.0.0.1:1", queue: make(chan message, 1)}
	p.Publish("t", "k", 1)
	done := make(chan struct{})
	go func() { p.Publish("t", "k", 2); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Publish si è bloccato con la coda piena")
	}
	if p.Dropped.Load() != 1 {
		t.Errorf("scartati %d, attesi 1", p.Dropped.Load())
	}
}

func TestNilPublisherIsANoOp(t *testing.T) {
	var p *Publisher
	p.Publish("t", "k", 1)
	if s := p.Stats(); s != nil {
		t.Errorf("stats di un publisher spento: %v", s)
	}
}
