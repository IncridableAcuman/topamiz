// Package rekey re-encrypts stored ciphertexts under the active data key
// (key rotation). Each value is opened with the key it names, sealed under
// the active key, verified to open again, and written only if the stored
// value is still the one that was read. It never decrypts to logs or output,
// and a value that does not open is reported, not overwritten.
package rekey

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/topamiz/topamiz/backend/internal/claims"
	"github.com/topamiz/topamiz/backend/internal/listings"
	"github.com/topamiz/topamiz/backend/internal/messaging"
	"github.com/topamiz/topamiz/backend/internal/platform/secretbox"
)

// Result counts per kind of ciphertext.
type Result struct {
	Kind              string
	Checked, Resealed int
	Failed            int // did not open: left untouched, needs investigation
}

type row struct {
	id  uuid.UUID
	pos int16
	enc []byte
}

type kind struct {
	name   string
	query  string // rows after ($1 id, $2 pos), keyset ordered
	update string // $1 new, $2 id, $3 pos, $4 old
	ad     func(r row) []byte
}

var kinds = []kind{
	{"listing_private",
		`SELECT id, 0::smallint, private_details_enc FROM listings WHERE private_details_enc IS NOT NULL AND (id, 0::smallint) > ($1, $2) ORDER BY id LIMIT 500`,
		`UPDATE listings SET private_details_enc = $1 WHERE id = $2 AND $3::smallint = 0 AND private_details_enc = $4`,
		func(r row) []byte { return listings.PrivateAD(r.id) }},
	{"claim_proof",
		`SELECT id, 0::smallint, proof_enc FROM claims WHERE (id, 0::smallint) > ($1, $2) ORDER BY id LIMIT 500`,
		`UPDATE claims SET proof_enc = $1 WHERE id = $2 AND $3::smallint = 0 AND proof_enc = $4`,
		func(r row) []byte { return claims.ProofAD(r.id) }},
	{"claim_answer",
		`SELECT claim_id, position, answer_enc FROM claim_answers WHERE answer_enc IS NOT NULL AND (claim_id, position) > ($1, $2) ORDER BY claim_id, position LIMIT 500`,
		`UPDATE claim_answers SET answer_enc = $1 WHERE claim_id = $2 AND position = $3 AND answer_enc = $4`,
		func(r row) []byte { return claims.AnswerAD(r.id, r.pos) }},
	{"handover_code",
		`SELECT id, 0::smallint, code_enc FROM handovers WHERE code_enc IS NOT NULL AND (id, 0::smallint) > ($1, $2) ORDER BY id LIMIT 500`,
		`UPDATE handovers SET code_enc = $1 WHERE id = $2 AND $3::smallint = 0 AND code_enc = $4`,
		func(r row) []byte { return messaging.CodeAD(r.id) }},
}

// Run reseals every ciphertext not under the active key. With dryRun it
// only counts (and still verifies each value opens).
func Run(ctx context.Context, pool *pgxpool.Pool, box *secretbox.Box, dryRun bool) ([]Result, error) {
	var out []Result
	for _, k := range kinds {
		res := Result{Kind: k.name}
		after := row{}
		for {
			rows, err := pool.Query(ctx, k.query, after.id, after.pos)
			if err != nil {
				return out, fmt.Errorf("%s: %w", k.name, err)
			}
			var batch []row
			for rows.Next() {
				var r row
				if err := rows.Scan(&r.id, &r.pos, &r.enc); err != nil {
					rows.Close()
					return out, err
				}
				batch = append(batch, r)
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				return out, err
			}
			if len(batch) == 0 {
				break
			}
			for _, r := range batch {
				res.Checked++
				if !box.Stale(r.enc) {
					continue
				}
				fresh, err := box.Reseal(r.enc, k.ad(r))
				if err != nil {
					res.Failed++ // key missing or data damaged: never overwrite
					continue
				}
				if dryRun {
					res.Resealed++
					continue
				}
				tag, err := pool.Exec(ctx, k.update, fresh, r.id, r.pos, r.enc)
				if err != nil {
					return append(out, res), fmt.Errorf("%s: %w", k.name, err)
				}
				res.Resealed += int(tag.RowsAffected()) // 0: changed meanwhile, next run picks it up
			}
			after = batch[len(batch)-1]
		}
		out = append(out, res)
	}
	return out, nil
}
