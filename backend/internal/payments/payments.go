// Package payments is the provider-neutral side of taking payments: a
// Provider builds the checkout link, and each provider's adapter reports
// the outcome to a Ledger from its own authenticated callback. A payment is
// never marked paid on the word of the browser.
package payments

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
)

// Checkout describes one payment to start at a provider.
type Checkout struct {
	PaymentID uuid.UUID
	Amount    int64 // tiyin
	ReturnURL string
	Lang      string
}

// Provider is one payment provider (Payme now; Click and Uzum later).
type Provider interface {
	Name() string
	// Sandbox reports a test cabinet: no real money is taken.
	Sandbox() bool
	// CheckoutURL is where the payer is sent to pay.
	CheckoutURL(c Checkout) (string, error)
}

// Ledger records provider outcomes on the platform's payments. Every method
// runs in the adapter's transaction (q) and locks the payment row.
type Ledger interface {
	// Payable reports the amount still to be paid; ErrUnknownPayment or
	// ErrNotPayable otherwise.
	Payable(ctx context.Context, q *sqlc.Queries, paymentID uuid.UUID) (int64, error)
	// Paid: the provider confirmed the money was taken.
	Paid(ctx context.Context, q *sqlc.Queries, paymentID uuid.UUID, provider string, at time.Time) error
	// Cancelled: the provider cancelled before taking money (timeout, payer).
	Cancelled(ctx context.Context, q *sqlc.Queries, paymentID uuid.UUID, provider string, at time.Time) error
	// Refunded: the provider returned taken money; ErrNotRefundable when the
	// finder's share has already been paid out.
	Refunded(ctx context.Context, q *sqlc.Queries, paymentID uuid.UUID, provider string, at time.Time) error
	// Receipt records the fiscal receipt link (https) of a taken payment.
	Receipt(ctx context.Context, q *sqlc.Queries, paymentID uuid.UUID, url string) error
}

var (
	ErrUnknownPayment = errors.New("payments: unknown payment")
	ErrNotPayable     = errors.New("payments: payment is not awaiting money")
	ErrNotRefundable  = errors.New("payments: payment cannot be refunded")
)
