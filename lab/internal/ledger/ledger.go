// Registro delle transazioni su MySQL, fuori dal percorso dell'asta: coda in memoria e scritture a lotti.
package ledger

import (
	"database/sql"
	"log"
	"strings"
	"sync/atomic"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type Bid struct {
	DSP       string  `json:"dsp"`
	Campaign  string  `json:"campaign"`
	Price     float64 `json:"price"`
	LatencyMs float64 `json:"latency_ms"`
	Outcome   string  `json:"outcome"`
	DealID    string  `json:"deal_id"`
}

type Auction struct {
	RequestID      string    `json:"request_id"`
	TID            string    `json:"tid"`
	Exchange       string    `json:"exchange"`
	Site           string    `json:"site"`
	Slot           string    `json:"slot"`
	Size           string    `json:"size"`
	UserID         string    `json:"user_id"`
	Floor          float64   `json:"floor"`
	AuctionType    int       `json:"auction_type"`
	TMax           int       `json:"t_max"`
	Sold           bool      `json:"sold"`
	WinnerDSP      string    `json:"winner_dsp"`
	WinnerCampaign string    `json:"winner_campaign"`
	DealID         string    `json:"deal_id"`
	ClearingPrice  float64   `json:"clearing_price"`
	LatencyMs      float64   `json:"latency_ms"`
	Asked          int       `json:"asked"`
	Answered       int       `json:"answered"`
	Late           int       `json:"late"`
	At             time.Time `json:"at"`
	Bids           []Bid     `json:"bids"`
}

type SSPResult struct {
	SSP       string  `json:"ssp"`
	Status    string  `json:"status"`
	Net       float64 `json:"net"`
	Gross     float64 `json:"gross"`
	LatencyMs float64 `json:"latency_ms"`
}

type Decision struct {
	TID            string      `json:"tid"`
	Mode           string      `json:"mode"`
	Site           string      `json:"site"`
	Slot           string      `json:"slot"`
	Size           string      `json:"size"`
	UserID         string      `json:"user_id"`
	Consent        bool        `json:"consent"`
	Section        string      `json:"section"`
	Sold           bool        `json:"sold"`
	WinnerSSP      string      `json:"winner_ssp"`
	WinnerDSP      string      `json:"winner_dsp"`
	WinnerCampaign string      `json:"winner_campaign"`
	DealID         string      `json:"deal_id"`
	NetPrice       float64     `json:"net_price"`
	GrossPrice     float64     `json:"gross_price"`
	LatencyMs      float64     `json:"latency_ms"`
	At             time.Time   `json:"at"`
	SSPs           []SSPResult `json:"ss_ps"`
}

type Event struct {
	TID        string    `json:"tid"`
	Type       string    `json:"type"`
	UserID     string    `json:"user_id"`
	Measurable bool      `json:"measurable"`
	SSP        string    `json:"ssp"`
	DSP        string    `json:"dsp"`
	Campaign   string    `json:"campaign"`
	Slot       string    `json:"slot"`
	Gross      float64   `json:"gross"`
	At         time.Time `json:"at"`
}

type Writer struct {
	db      *sql.DB
	queue   chan any
	Written atomic.Int64
	Dropped atomic.Int64
}

const (
	batchSize  = 200
	flushEvery = 250 * time.Millisecond
	retries    = 5
)

func New(dsn string) (*Writer, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	db.SetConnMaxLifetime(5 * time.Minute)
	w := &Writer{db: db, queue: make(chan any, 20000)}
	go w.loop()
	return w, nil
}

func (w *Writer) Record(a Auction) { w.enqueue(a) }

func (w *Writer) RecordDecision(d Decision) { w.enqueue(d) }

func (w *Writer) RecordEvent(e Event) { w.enqueue(e) }

func (w *Writer) enqueue(v any) {
	select {
	case w.queue <- v:
	default:
		w.Dropped.Add(1)
	}
}

func (w *Writer) loop() {
	t := time.NewTicker(flushEvery)
	defer t.Stop()
	batch := make([]any, 0, batchSize)
	for {
		select {
		case v := <-w.queue:
			batch = append(batch, v)
			if len(batch) < batchSize {
				continue
			}
		case <-t.C:
			if len(batch) == 0 {
				continue
			}
		}
		w.flushWithRetry(batch)
		batch = batch[:0]
	}
}

func (w *Writer) flushWithRetry(batch []any) {
	for i := 1; i <= retries; i++ {
		err := w.flush(batch)
		if err == nil {
			w.Written.Add(int64(len(batch)))
			return
		}
		log.Printf("[ledger] scrittura di %d righe fallita (tentativo %d/%d): %v", len(batch), i, retries, err)
		time.Sleep(time.Duration(i) * time.Second)
	}
	w.Dropped.Add(int64(len(batch)))
}

type insert struct {
	table, cols string
	rows        []string
	args        []any
}

func (in *insert) add(args ...any) {
	in.rows = append(in.rows, "("+strings.TrimSuffix(strings.Repeat("?,", len(args)), ",")+")")
	in.args = append(in.args, args...)
}

func (in *insert) exec(tx *sql.Tx, verb string) error {
	if len(in.rows) == 0 {
		return nil
	}
	_, err := tx.Exec(verb+" INTO "+in.table+" "+in.cols+" VALUES "+strings.Join(in.rows, ","), in.args...)
	return err
}

func (w *Writer) flush(batch []any) error {
	tx, err := w.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	auctions := &insert{table: "auctions", cols: "(request_id,tid,exchange,site,slot,size,user_id,floor,auction_type,tmax,sold," +
		"winner_dsp,winner_campaign,deal_id,clearing_price,latency_ms,dsp_asked,dsp_answered,dsp_late,created_at)"}
	bids := &insert{table: "auction_bids", cols: "(request_id,dsp,campaign,deal_id,price,latency_ms,outcome,created_at)"}
	decisions := &insert{table: "ad_decisions", cols: "(tid,mode,site,slot,size,user_id,consent,section,sold,winner_ssp,winner_dsp," +
		"winner_campaign,deal_id,net_price,gross_price,latency_ms,created_at)"}
	ssps := &insert{table: "ad_decision_ssps", cols: "(tid,ssp,status,net_price,gross_price,latency_ms,created_at)"}
	evs := &insert{table: "ad_events", cols: "(tid,type,measurable,ssp,dsp,campaign,slot,gross_price,created_at)"}

	for _, v := range batch {
		switch e := v.(type) {
		case Auction:
			at := e.At.UTC()
			auctions.add(e.RequestID, nullable(e.TID), nullable(e.Exchange), e.Site, e.Slot, e.Size, nullable(e.UserID),
				e.Floor, e.AuctionType, e.TMax, e.Sold, nullable(e.WinnerDSP), nullable(e.WinnerCampaign), nullable(e.DealID),
				nullableF(e.Sold, e.ClearingPrice), e.LatencyMs, e.Asked, e.Answered, e.Late, at)
			for _, b := range e.Bids {
				bids.add(e.RequestID, b.DSP, nullable(b.Campaign), nullable(b.DealID), nullableF(b.Price > 0, b.Price),
					b.LatencyMs, b.Outcome, at)
			}
		case Event:
			evs.add(e.TID, e.Type, e.Measurable, nullable(e.SSP), nullable(e.DSP), nullable(e.Campaign), nullable(e.Slot),
				nullableF(e.Type == "imp", e.Gross), e.At.UTC())
		case Decision:
			at := e.At.UTC()
			decisions.add(e.TID, e.Mode, e.Site, e.Slot, e.Size, nullable(e.UserID), e.Consent, nullable(e.Section), e.Sold, nullable(e.WinnerSSP),
				nullable(e.WinnerDSP), nullable(e.WinnerCampaign), nullable(e.DealID), nullableF(e.Sold, e.NetPrice),
				nullableF(e.Sold, e.GrossPrice), e.LatencyMs, at)
			for _, s := range e.SSPs {
				ssps.add(e.TID, s.SSP, s.Status, nullableF(s.Net > 0, s.Net), nullableF(s.Gross > 0, s.Gross), s.LatencyMs, at)
			}
		}
	}
	for _, step := range []struct {
		in   *insert
		verb string
	}{{auctions, "INSERT IGNORE"}, {bids, "INSERT"}, {decisions, "INSERT IGNORE"}, {ssps, "INSERT"}, {evs, "INSERT IGNORE"}} {
		if err := step.in.exec(tx, step.verb); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullableF(ok bool, v float64) any {
	if !ok {
		return nil
	}
	return v
}
