package messaging

import (
	"context"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/auth"
	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/users"
)

type ListingRef struct {
	ID     uuid.UUID `json:"id"`
	Kind   string    `json:"kind"`
	Title  string    `json:"title"`
	Status string    `json:"status"`
}

type MessageView struct {
	ID             int64     `json:"id"`
	ConversationID uuid.UUID `json:"conversation_id"`
	Kind           string    `json:"kind"`
	Body           string    `json:"body"`
	// SenderRole is "owner" or "finder"; null for system messages.
	SenderRole *string `json:"sender_role"`
	Mine       bool    `json:"mine"`
	ClientID   *string `json:"client_id,omitempty"`
	// ContactWarning names an off-platform contact found in the text
	// (telegram, instagram, whatsapp, email, link); both sides see it.
	ContactWarning *string   `json:"contact_warning,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// ConversationView is one participant's view. Contact details are never
// part of it: the other party appears only as a public profile.
type ConversationView struct {
	ID             uuid.UUID            `json:"id"`
	ClaimID        uuid.UUID            `json:"claim_id"`
	Role           string               `json:"role"`
	Status         string               `json:"status"`
	Listing        *ListingRef          `json:"listing"`
	Other          *users.PublicProfile `json:"other"`
	LastMessage    *MessageView         `json:"last_message"`
	Unread         int                  `json:"unread"`
	OtherReadID    int64                `json:"other_read_id"`
	LastMessageAt  time.Time            `json:"last_message_at"`
	HandoverStatus string               `json:"handover_status,omitempty"`
}

type Page struct {
	Items   []ConversationView `json:"items"`
	Page    int                `json:"page"`
	HasMore bool               `json:"has_more"`
}

type MessagePage struct {
	Items   []MessageView `json:"items"`
	HasMore bool          `json:"has_more"`
}

func messageView(m sqlc.Message, c sqlc.Conversation, viewer uuid.UUID) MessageView {
	v := MessageView{ID: m.ID, ConversationID: m.ConversationID, Kind: m.Kind, Body: m.Body, ContactWarning: m.ContactFlag, CreatedAt: m.CreatedAt}
	if m.SenderID != nil {
		if r := roleIn(c, *m.SenderID); r != "" {
			v.SenderRole = &r
		}
		v.Mine = *m.SenderID == viewer
		if v.Mine && m.ClientID != nil {
			id := m.ClientID.String()
			v.ClientID = &id
		}
	}
	return v
}

func (s *Service) views(ctx context.Context, p auth.Principal, rows []sqlc.Conversation) ([]ConversationView, error) {
	out := make([]ConversationView, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	ids := make([]uuid.UUID, len(rows))
	listingIDs := make([]uuid.UUID, len(rows))
	others := make([]uuid.UUID, len(rows))
	for i, c := range rows {
		ids[i], listingIDs[i] = c.ID, c.ListingID
		others[i] = otherParty(c, roleIn(c, p.UserID))
	}
	ls, err := s.Listings.Views(ctx, &p, listingIDs)
	if err != nil {
		return nil, err
	}
	profiles, err := s.Profiles.PublicProfiles(ctx, others)
	if err != nil {
		return nil, err
	}
	last, err := s.q.LastMessages(ctx, ids)
	if err != nil {
		return nil, err
	}
	lastBy := make(map[uuid.UUID]sqlc.Message, len(last))
	for _, m := range last {
		lastBy[m.ConversationID] = m
	}
	unread, err := s.q.UnreadByConversation(ctx, sqlc.UnreadByConversationParams{UserID: p.UserID, Ids: ids})
	if err != nil {
		return nil, err
	}
	unreadBy := make(map[uuid.UUID]int, len(unread))
	for _, u := range unread {
		unreadBy[u.ID] = int(u.Unread)
	}
	for i, c := range rows {
		role := roleIn(c, p.UserID)
		v := ConversationView{ID: c.ID, ClaimID: c.ClaimID, Role: role, Status: c.Status, Unread: unreadBy[c.ID], LastMessageAt: c.LastMessageAt}
		v.OtherReadID = c.FinderReadID
		if role == RoleFinder {
			v.OtherReadID = c.OwnerReadID
		}
		if l, ok := ls[c.ListingID]; ok {
			v.Listing = &ListingRef{ID: l.ID, Kind: l.Kind, Title: l.Title, Status: l.Status}
		}
		if pr, ok := profiles[others[i]]; ok {
			v.Other = &pr
		}
		if m, ok := lastBy[c.ID]; ok {
			mv := messageView(m, c, p.UserID)
			v.LastMessage = &mv
		}
		out[i] = v
	}
	return out, nil
}

func formatID(id int64) string { return strconv.FormatInt(id, 10) }
