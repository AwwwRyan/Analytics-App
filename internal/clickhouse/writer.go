package clickhouse

import (
	"context"
	"log"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"

	"analyticsapp/internal/events"
)

const (
	flushInterval = 2 * time.Second
	flushSize     = 500
	queueSize     = 10000
)

// Writer buffers events in memory and flushes them to ClickHouse in batches.
// ClickHouse is optimized for large batch inserts, not per-row inserts, so
// single-event writes would fall over well before real traffic arrives.
type Writer struct {
	conn    driver.Conn
	queue   chan events.Event
	done    chan struct{}
	stopped chan struct{}
}

func NewWriter(ctx context.Context, addr, database, user, password string) (*Writer, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{addr},
		Auth: clickhouse.Auth{
			Database: database,
			Username: user,
			Password: password,
		},
	})
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(ctx); err != nil {
		return nil, err
	}

	w := &Writer{
		conn:    conn,
		queue:   make(chan events.Event, queueSize),
		done:    make(chan struct{}),
		stopped: make(chan struct{}),
	}
	go w.run()
	return w, nil
}

// Enqueue adds an event to the write buffer. It never blocks on ClickHouse
// itself, so a slow or momentarily unavailable database doesn't stall
// incoming requests.
func (w *Writer) Enqueue(e events.Event) {
	select {
	case w.queue <- e:
	default:
		log.Println("clickhouse writer: queue full, dropping event")
	}
}

func (w *Writer) run() {
	defer close(w.stopped)
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	batch := make([]events.Event, 0, flushSize)
	for {
		select {
		case e := <-w.queue:
			batch = append(batch, e)
			if len(batch) >= flushSize {
				w.flush(batch)
				batch = make([]events.Event, 0, flushSize)
			}
		case <-ticker.C:
			if len(batch) > 0 {
				w.flush(batch)
				batch = make([]events.Event, 0, flushSize)
			}
		case <-w.done:
			if len(batch) > 0 {
				w.flush(batch)
			}
			return
		}
	}
}

func (w *Writer) flush(batch []events.Event) {
	ctx := context.Background()
	chBatch, err := w.conn.PrepareBatch(ctx, `
		INSERT INTO events (
			project_id, event_name, timestamp, anonymous_id, user_id,
			url, referrer, user_agent, properties
		)
	`)
	if err != nil {
		log.Printf("clickhouse writer: prepare batch failed: %v", err)
		return
	}

	for _, e := range batch {
		props, err := e.PropertiesJSON()
		if err != nil {
			log.Printf("clickhouse writer: skipping event, bad properties: %v", err)
			continue
		}
		err = chBatch.Append(
			e.ProjectID, e.Name, e.Timestamp, e.AnonymousID, e.UserID,
			e.URL, e.Referrer, e.UserAgent, props,
		)
		if err != nil {
			log.Printf("clickhouse writer: append failed: %v", err)
		}
	}

	if err := chBatch.Send(); err != nil {
		log.Printf("clickhouse writer: batch send failed: %v", err)
	}
}

// Close flushes any buffered events and closes the connection. Call this on
// shutdown so in-flight events aren't lost.
func (w *Writer) Close() {
	close(w.done)
	<-w.stopped
	_ = w.conn.Close()
}
