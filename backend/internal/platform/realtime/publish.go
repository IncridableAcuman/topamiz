// Package realtime pushes small events to signed-in browsers over WebSocket.
//
// Events are published with pg_notify inside the caller's transaction, so
// they go out only if it commits, and every API instance LISTENing on the
// channel delivers them to its own connections. Events are hints ("a message
// arrived in conversation X"): clients fetch the data through the REST API,
// which checks access again, so an event never carries private content.
package realtime

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
)

// Channel is the PostgreSQL NOTIFY channel.
const Channel = "topamiz_events"

// maxPayload stays well below PostgreSQL's 8000-byte NOTIFY limit.
const maxPayload = 4000

// Event types.
const (
	TypeHello        = "hello"            // sent on connect
	TypeResync       = "resync"           // events may have been missed: refetch
	TypeNotification = "notification.new" // a new in-app notification
	TypeMessage      = "message.new"      // {conversation_id, message_id}
	TypeRead         = "conversation.read"
	TypeConversation = "conversation.updated"
	TypeHandover     = "handover.updated" // {claim_id}
)

// envelope is the NOTIFY payload: recipients and the event for them.
type envelope struct {
	To   []uuid.UUID     `json:"to"`
	Type string          `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

// Event is what a browser receives.
type Event struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

type notifier interface {
	NotifyEvent(ctx context.Context, arg sqlc.NotifyEventParams) error
}

// Publish queues an event for users using q, so it is sent when q's
// transaction commits (immediately outside a transaction). data must not
// carry private information.
func Publish(ctx context.Context, q notifier, to []uuid.UUID, typ string, data any) error {
	if len(to) == 0 {
		return nil
	}
	env := envelope{To: to, Type: typ}
	if data != nil {
		b, err := json.Marshal(data)
		if err != nil {
			return err
		}
		env.Data = b
	}
	b, err := json.Marshal(env)
	if err != nil {
		return err
	}
	if len(b) > maxPayload {
		return fmt.Errorf("realtime: %s payload too large (%d bytes)", typ, len(b))
	}
	return q.NotifyEvent(ctx, sqlc.NotifyEventParams{Channel: Channel, Payload: string(b)})
}
