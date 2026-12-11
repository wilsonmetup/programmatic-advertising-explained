// Antifrode: consumer group Kafka su ad.events, regole SIVT per utente, allarmi pubblicati su fraud.alerts.
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/antifrode"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/bus"
	"github.com/wilsonmetup/programmatic-advertising-explained/lab/internal/httpx"
)

func main() {
	brokers := strings.Split(httpx.Env("KAFKA_BROKERS", "redpanda:9092"), ",")
	group := httpx.Env("GROUP", "antifrode")
	in, out := httpx.Env("TOPIC_IN", "ad.events"), httpx.Env("TOPIC_OUT", "fraud.alerts")
	alerts := bus.New(httpx.Env("BUS_URL", "http://redpanda:8082"))

	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.ConsumerGroup(group),
		kgo.ConsumeTopics(in),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
	)
	if err != nil {
		log.Fatalf("[antifrode] client Kafka: %v", err)
	}
	log.Printf("[antifrode] consumer group %q su %s, allarmi su %s", group, in, out)

	var mu sync.Mutex
	var read, invalid, flagged atomic.Int64
	byRule := map[string]int64{}
	users := map[string]bool{}
	det := antifrode.NewDetector()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /stats", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		rules := map[string]int64{}
		for k, v := range byRule {
			rules[k] = v
		}
		flaggedUsers := make([]string, 0, len(users))
		for u := range users {
			flaggedUsers = append(flaggedUsers, u)
		}
		mu.Unlock()
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"eventi_letti": read.Load(), "messaggi_illeggibili": invalid.Load(), "allarmi": flagged.Load(),
			"allarmi_per_regola": rules, "utenti_segnalati": flaggedUsers, "bus_redpanda": alerts.Stats(),
		})
	})
	go httpx.Serve("antifrode", httpx.Env("ADDR", ":8089"), mux)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	for ctx.Err() == nil {
		fetches := client.PollFetches(ctx)
		fetches.EachError(func(t string, p int32, err error) {
			if ctx.Err() == nil {
				log.Printf("[antifrode] lettura di %s/%d: %v", t, p, err)
			}
		})
		fetches.EachRecord(func(r *kgo.Record) {
			read.Add(1)
			var e antifrode.Event
			if err := json.Unmarshal(r.Value, &e); err != nil {
				invalid.Add(1)
				return
			}
			found := det.Observe(e)
			if len(found) == 0 {
				return
			}
			mu.Lock()
			for _, a := range found {
				byRule[a.Rule]++
				users[a.UserID] = true
			}
			mu.Unlock()
			for _, a := range found {
				alerts.Publish(out, a.ID, a)
				flagged.Add(1)
			}
			log.Printf("[antifrode] %s: utente %s, %d eventi segnalati", found[0].Rule, found[0].UserID, len(found))
		})
	}
	client.Close()
}
