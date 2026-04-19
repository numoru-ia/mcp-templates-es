// Package idempotency guarantees that a tool invocation with the same
// operation_id returns the same result without re-executing the side effect.
package idempotency

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// Get returns the cached result if an operation with that ID has already run.
// Returns nil, nil if not found.
func (s *Store) Get(ctx context.Context, tenantID, opID string) (json.RawMessage, error) {
	var raw json.RawMessage
	err := s.pool.QueryRow(ctx, `
		SELECT result_json FROM mcp_operations
		WHERE tenant_id = $1 AND operation_id = $2
	`, tenantID, opID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return raw, err
}

// Save stores the result of a tool invocation. Safe to call idempotently.
func (s *Store) Save(ctx context.Context, tenantID, opID, tool string, result any) error {
	b, err := json.Marshal(result)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO mcp_operations (tenant_id, operation_id, tool, result_json)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (tenant_id, operation_id) DO NOTHING
	`, tenantID, opID, tool, b)
	return err
}

// Run is a convenience wrapper: if the operation already ran, return the cached result;
// otherwise execute fn, save its output, and return it.
func Run[T any](ctx context.Context, s *Store, tenantID, opID, tool string, fn func() (T, error)) (T, error) {
	var zero T
	if cached, err := s.Get(ctx, tenantID, opID); err != nil {
		return zero, err
	} else if cached != nil {
		var out T
		if err := json.Unmarshal(cached, &out); err != nil {
			return zero, err
		}
		return out, nil
	}
	out, err := fn()
	if err != nil {
		return zero, err
	}
	if err := s.Save(ctx, tenantID, opID, tool, out); err != nil {
		return zero, err
	}
	return out, nil
}
