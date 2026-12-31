package listings

import (
	"time"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/catalog"
	"github.com/topamiz/topamiz/backend/internal/users"
)

type CategoryRef struct {
	ID        int16         `json:"id"`
	Slug      string        `json:"slug"`
	Icon      string        `json:"icon"`
	Name      string        `json:"name"`
	Names     catalog.Names `json:"names"`
	Sensitive bool          `json:"sensitive"`
}

type RegionRef struct {
	ID    int16         `json:"id"`
	Slug  string        `json:"slug"`
	Name  string        `json:"name"`
	Names catalog.Names `json:"names"`
}

type Image struct {
	ID       uuid.UUID `json:"id"`
	URL      string    `json:"url"`
	ThumbURL string    `json:"thumb_url"`
	Width    int       `json:"width"`
	Height   int       `json:"height"`
}

// Listing is the API view of a listing. Fields after IsOwner are filled
// only for the owner: private verification details never reach anyone else.
type Listing struct {
	ID           uuid.UUID            `json:"id"`
	Kind         string               `json:"kind"`
	Status       string               `json:"status"`
	Expired      bool                 `json:"expired"`
	Title        string               `json:"title"`
	Description  string               `json:"description"`
	Category     CategoryRef          `json:"category"`
	Region       RegionRef            `json:"region"`
	Place        string               `json:"place"`
	OccurredOn   string               `json:"occurred_on"`
	Color        *string              `json:"color"`
	Brand        *string              `json:"brand"`
	Images       []Image              `json:"images"`
	ImagesHidden bool                 `json:"images_hidden"`
	Owner        *users.PublicProfile `json:"owner"`
	CreatedAt    time.Time            `json:"created_at"`
	UpdatedAt    time.Time            `json:"updated_at"`
	ExpiresAt    time.Time            `json:"expires_at"`
	IsOwner      bool                 `json:"is_owner"`
	Private      *string              `json:"private_details,omitempty"`
	CloseReason  *string              `json:"close_reason,omitempty"`
	ClosedAt     *time.Time           `json:"closed_at,omitempty"`
	// Removal by a moderator: shown to the owner and staff only.
	RemovedReason *string    `json:"removed_reason,omitempty"`
	RemovedNote   *string    `json:"removed_note,omitempty"`
	RemovedAt     *time.Time `json:"removed_at,omitempty"`
}

type Page struct {
	Items   []Listing `json:"items"`
	Page    int       `json:"page"`
	HasMore bool      `json:"has_more"`
}
