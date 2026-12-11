// Bus degli eventi su Redpanda via HTTP proxy: coda in memoria, lotti per topic, mai nel percorso dell'asta.
package bus

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

const (
	contentType = "application/vnd.kafka.json.v2+json"
	batchSize   = 200
	flushEvery  = 250 * time.Millisecond
	retries     = 3
)

type message struct {
	topic, key string
	value      any
}

type Publisher struct {
	url        string
	client     *http.Client
	queue      chan message
	retryDelay time.Duration
	Published  atomic.Int64
	Dropped    atomic.Int64
}

func New(url string) *Publisher {
	p := &Publisher{url: url, client: &http.Client{Timeout: 2 * time.Second}, queue: make(chan message, 20000), retryDelay: time.Second}
	go p.loop()
	return p
}

func (p *Publisher) Publish(topic, key string, value any) {
	if p == nil {
		return
	}
	select {
	case p.queue <- message{topic, key, value}:
	default:
		p.Dropped.Add(1)
	}
}

func (p *Publisher) Stats() map[string]int64 {
	if p == nil {
		return nil
	}
	return map[string]int64{"pubblicati": p.Published.Load(), "scartati": p.Dropped.Load()}
}

func (p *Publisher) loop() {
	t := time.NewTicker(flushEvery)
	defer t.Stop()
	pending, n := map[string][]message{}, 0
	for {
		select {
		case m := <-p.queue:
			pending[m.topic] = append(pending[m.topic], m)
			if n++; n < batchSize {
				continue
			}
		case <-t.C:
			if n == 0 {
				continue
			}
		}
		for topic, batch := range pending {
			p.sendWithRetry(topic, batch)
		}
		pending, n = map[string][]message{}, 0
	}
}

func (p *Publisher) sendWithRetry(topic string, batch []message) {
	for i := 1; i <= retries; i++ {
		err := p.send(topic, batch)
		if err == nil {
			p.Published.Add(int64(len(batch)))
			return
		}
		log.Printf("[bus] %d messaggi su %s non pubblicati (tentativo %d/%d): %v", len(batch), topic, i, retries, err)
		time.Sleep(time.Duration(i) * p.retryDelay)
	}
	p.Dropped.Add(int64(len(batch)))
}

type record struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

func (p *Publisher) send(topic string, batch []message) error {
	recs := make([]record, len(batch))
	for i, m := range batch {
		recs[i] = record{m.key, m.value}
	}
	body, err := json.Marshal(map[string][]record{"records": recs})
	if err != nil {
		return err
	}
	resp, err := p.client.Post(p.url+"/topics/"+topic, contentType, bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("il proxy risponde %d: %s", resp.StatusCode, msg)
	}
	var out struct {
		Offsets []struct {
			Partition int32  `json:"partition"`
			ErrorCode int32  `json:"error_code"`
			Error     string `json:"error"`
		} `json:"offsets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return fmt.Errorf("risposta del proxy illeggibile: %w", err)
	}
	for _, o := range out.Offsets {
		if o.ErrorCode != 0 {
			return fmt.Errorf("la partizione %d rifiuta il lotto: %d %s", o.Partition, o.ErrorCode, o.Error)
		}
	}
	return nil
}
