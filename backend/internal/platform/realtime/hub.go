package realtime

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	sendBuffer  = 32 // events queued per connection before it is dropped as too slow
	MaxPerUser  = 8  // tabs / devices per user on one instance
	maxBackoff  = 30 * time.Second
	listenRetry = time.Second
)

// client is one WebSocket connection.
type client struct {
	user uuid.UUID
	send chan []byte
	once sync.Once
	gone chan struct{} // closed when the hub drops the client
}

func (c *client) drop() { c.once.Do(func() { close(c.gone) }) }

// Hub keeps this instance's connections and delivers NOTIFY payloads to them.
type Hub struct {
	log   *slog.Logger
	mu    sync.RWMutex
	conns map[uuid.UUID]map[*client]struct{}
	done  chan struct{}
	stop  sync.Once
}

func NewHub(log *slog.Logger) *Hub {
	return &Hub{log: log, conns: map[uuid.UUID]map[*client]struct{}{}, done: make(chan struct{})}
}

func (h *Hub) add(user uuid.UUID) (*client, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	set := h.conns[user]
	if len(set) >= MaxPerUser {
		return nil, false
	}
	if set == nil {
		set = map[*client]struct{}{}
		h.conns[user] = set
	}
	c := &client{user: user, send: make(chan []byte, sendBuffer), gone: make(chan struct{})}
	set[c] = struct{}{}
	return c, true
}

func (h *Hub) remove(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set := h.conns[c.user]; set != nil {
		delete(set, c)
		if len(set) == 0 {
			delete(h.conns, c.user)
		}
	}
	c.drop()
}

// Online is the number of this instance's connections for user.
func (h *Hub) Online(user uuid.UUID) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.conns[user])
}

// Deliver sends a NOTIFY payload to the recipients connected here.
func (h *Hub) Deliver(payload string) {
	var env envelope
	if err := json.Unmarshal([]byte(payload), &env); err != nil {
		h.log.Warn("realtime: bad payload", "err", err)
		return
	}
	msg, err := json.Marshal(Event{Type: env.Type, Data: env.Data})
	if err != nil {
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, u := range env.To {
		for c := range h.conns[u] {
			h.push(c, msg)
		}
	}
}

func (h *Hub) broadcast(msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, set := range h.conns {
		for c := range set {
			h.push(c, msg)
		}
	}
}

// push never blocks: a client that cannot keep up is disconnected and
// resynchronises when it reconnects.
func (h *Hub) push(c *client, msg []byte) {
	select {
	case c.send <- msg:
	default:
		c.drop()
	}
}

// Run LISTENs for events until ctx ends, reconnecting with backoff, then
// closes every connection. After a reconnect clients are told to resync,
// because notifications sent while nobody listened are lost.
func (h *Hub) Run(ctx context.Context, pool *pgxpool.Pool) {
	defer h.stop.Do(func() { close(h.done) })
	backoff := listenRetry
	first := true
	for ctx.Err() == nil {
		err := h.listen(ctx, pool, func() {
			if !first {
				msg, _ := json.Marshal(Event{Type: TypeResync})
				h.broadcast(msg)
			}
			first = false
			backoff = listenRetry
		})
		if ctx.Err() != nil {
			return
		}
		h.log.Warn("realtime: listener stopped, retrying", "err", err, "in", backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, maxBackoff)
	}
}

func (h *Hub) listen(ctx context.Context, pool *pgxpool.Pool, ready func()) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	// LISTEN state belongs to this connection: never return it to the pool.
	pc := conn.Hijack()
	defer pc.Close(context.Background())
	if _, err := pc.Exec(ctx, "LISTEN "+Channel); err != nil {
		return err
	}
	ready()
	for {
		n, err := pc.WaitForNotification(ctx)
		if err != nil {
			return err
		}
		h.Deliver(n.Payload)
	}
}
