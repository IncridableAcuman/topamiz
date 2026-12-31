package listings

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/topamiz/topamiz/backend/internal/platform/database/sqlc"
	"github.com/topamiz/topamiz/backend/internal/platform/secretbox"
)

// PrivateAD binds a listing's private-details ciphertext to that listing.
func PrivateAD(id uuid.UUID) []byte { return append([]byte("listing-private:"), id[:]...) }

// sealPrivate encrypts private details; empty text is stored as NULL.
func (s *Service) sealPrivate(id uuid.UUID, plain string) ([]byte, error) {
	if plain == "" {
		return nil, nil
	}
	return s.box.Seal(plain, PrivateAD(id))
}

// openPrivate returns a listing's private details for its owner or for an
// audited investigation. Rows not yet backfilled still carry plaintext. A
// ciphertext that does not open is an error, never an empty value: showing
// "nothing" would invite the owner to overwrite data that is only locked.
func (s *Service) openPrivate(r sqlc.Listing) (string, error) {
	if r.PrivateDetailsEnc == nil {
		return r.PrivateDetails, nil
	}
	plain, err := s.box.Open(r.PrivateDetailsEnc, PrivateAD(r.ID))
	if err != nil {
		s.log.Error("listing private details do not decrypt (wrong or missing key?)", "listing_id", r.ID, "key_id", secretbox.KeyID(r.PrivateDetailsEnc))
		return "", fmt.Errorf("listing %s: %w", r.ID, err)
	}
	return plain, nil
}

// EncryptLegacyPrivate encrypts private details stored before encryption
// existed. Each row is sealed, verified to open to the same text, and only
// then is the plaintext emptied (guarded against concurrent edits). Safe to
// run repeatedly; returns how many rows it encrypted.
func (s *Service) EncryptLegacyPrivate(ctx context.Context) (int, error) {
	total := 0
	for {
		rows, err := s.q.ListingsWithPlainPrivate(ctx)
		if err != nil || len(rows) == 0 {
			return total, err
		}
		done := 0
		for _, r := range rows {
			enc, err := s.box.Seal(r.PrivateDetails, PrivateAD(r.ID))
			if err != nil {
				return total, err
			}
			if back, err := s.box.Open(enc, PrivateAD(r.ID)); err != nil || back != r.PrivateDetails {
				return total, errors.New("listings: encryption round trip failed; plaintext left in place")
			}
			n, err := s.q.EncryptListingPrivate(ctx, sqlc.EncryptListingPrivateParams{Enc: enc, ID: r.ID, Plain: r.PrivateDetails})
			if err != nil {
				return total, err
			}
			done += int(n)
		}
		total += done
		if done == 0 {
			return total, nil // rows changed under us; the next run picks them up
		}
	}
}
