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
	DSP       string
	Campaign  string
	Price     float64
	LatencyMs float64
	Outcome   string
}

type Auction struct {
	RequestID      string
	Site           string
	Slot           string
	Size           string
	UserID         string
	Floor          float64
	AuctionType    int
	TMax           int
	Sold           bool
	WinnerDSP      string
	WinnerCampaign string
	ClearingPrice  float64
	LatencyMs      float64
	Asked          int
	Answered       int
	Late           int
	At             time.Time
	Bids           []Bid
}

type Writer struct {
	db      *sql.DB
	queue   chan Auction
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
	w := &Writer{db: db, queue: make(chan Auction, 20000)}
	go w.loop()
	return w, nil
}

func (w *Writer) Record(a Auction) {
	select {
	case w.queue <- a:
	default:
		w.Dropped.Add(1)
	}
}

func (w *Writer) loop() {
	t := time.NewTicker(flushEvery)
	defer t.Stop()
	batch := make([]Auction, 0, batchSize)
	for {
		select {
		case a := <-w.queue:
			batch = append(batch, a)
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

func (w *Writer) flushWithRetry(batch []Auction) {
	for i := 1; i <= retries; i++ {
		err := w.flush(batch)
		if err == nil {
			w.Written.Add(int64(len(batch)))
			return
		}
		log.Printf("[ledger] scrittura di %d aste fallita (tentativo %d/%d): %v", len(batch), i, retries, err)
		time.Sleep(time.Duration(i) * time.Second)
	}
	w.Dropped.Add(int64(len(batch)))
}

func (w *Writer) flush(batch []Auction) error {
	tx, err := w.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	const ac = "(request_id,site,slot,size,user_id,floor,auction_type,tmax,sold,winner_dsp,winner_campaign,clearing_price,latency_ms,dsp_asked,dsp_answered,dsp_late,created_at)"
	rows := make([]string, 0, len(batch))
	args := make([]any, 0, len(batch)*17)
	var bidRows []string
	var bidArgs []any
	for _, a := range batch {
		rows = append(rows, "(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)")
		args = append(args, a.RequestID, a.Site, a.Slot, a.Size, nullable(a.UserID), a.Floor, a.AuctionType, a.TMax,
			a.Sold, nullable(a.WinnerDSP), nullable(a.WinnerCampaign), nullableF(a.Sold, a.ClearingPrice),
			a.LatencyMs, a.Asked, a.Answered, a.Late, a.At.UTC())
		for _, b := range a.Bids {
			bidRows = append(bidRows, "(?,?,?,?,?,?,?)")
			bidArgs = append(bidArgs, a.RequestID, b.DSP, nullable(b.Campaign), nullableF(b.Price > 0, b.Price),
				b.LatencyMs, b.Outcome, a.At.UTC())
		}
	}
	if _, err := tx.Exec("INSERT IGNORE INTO auctions "+ac+" VALUES "+strings.Join(rows, ","), args...); err != nil {
		return err
	}
	if len(bidRows) > 0 {
		if _, err := tx.Exec("INSERT INTO auction_bids (request_id,dsp,campaign,price,latency_ms,outcome,created_at) VALUES "+
			strings.Join(bidRows, ","), bidArgs...); err != nil {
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
