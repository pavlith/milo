package data

import (
	"context"
	"database/sql"
	"github.com/pavlith/milo/sdk/go/local"
	"time"
)

// transaction emits an invalidation only after a successful durable commit.
// The callback uses the host's existing event transport and must not reenter
// this service synchronously. Reads and rolled-back previews never notify.
func (s *Service) transaction(ctx context.Context, run func(*sql.Tx) error) error {
	if s.packageTx != nil {
		return run(s.packageTx)
	}
	changed := false
	err := local.Transaction(ctx, s.db, func(tx *sql.Tx) error {
		var before, after int64
		if err := tx.QueryRowContext(ctx, "SELECT COALESCE(max(sequence),0) FROM data_changes").Scan(&before); err != nil {
			return err
		}
		if err := run(tx); err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx, "SELECT COALESCE(max(sequence),0) FROM data_changes").Scan(&after); err != nil {
			return err
		}
		changed = after > before
		return nil
	})
	if err == nil && changed && s.changed != nil {
		s.changed()
	}
	return err
}

// AcknowledgeChanges persists a monotonic consumer cursor for restart recovery.
// A new consumer must rebuild projections if ListChanges reports a retention gap.
func (s *Service) AcknowledgeChanges(ctx context.Context, owner, id string, sequence int64) error {
	if !validOwner(owner) || !validOwner(id) || sequence < 0 {
		return ErrInvalid
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return ErrUnavailable
	}
	return local.Transaction(ctx, s.db, func(tx *sql.Tx) error {
		var latest int64
		if err := tx.QueryRowContext(ctx, "SELECT max(COALESCE((SELECT max(sequence) FROM data_changes WHERE owner=?),0),COALESCE((SELECT pruned_through FROM data_retention WHERE owner=?),0))", owner, owner).Scan(&latest); err != nil {
			return err
		}
		if sequence > latest {
			return ErrInvalid
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO data_consumers(owner,id,sequence,updated) VALUES(?,?,?,?) ON CONFLICT(owner,id) DO UPDATE SET sequence=max(sequence,excluded.sequence),updated=excluded.updated", owner, id, sequence, time.Now().UnixMilli())
		return err
	})
}

func (s *Service) ConsumerCursor(ctx context.Context, owner, id string) (int64, error) {
	if !validOwner(owner) || !validOwner(id) {
		return 0, ErrInvalid
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return 0, ErrUnavailable
	}
	var sequence int64
	err := s.db.QueryRowContext(ctx, "SELECT COALESCE((SELECT sequence FROM data_consumers WHERE owner=? AND id=?),0)", owner, id).Scan(&sequence)
	return sequence, err
}

// PruneChanges respects every registered consumer and only removes an old
// contiguous prefix. The durable floor makes data loss detectable to new or
// offline consumers. Retention never erases live records or tombstones.
func (s *Service) PruneChanges(ctx context.Context, owner string, before int64) (int64, error) {
	if !validOwner(owner) || before < 0 || before > time.Now().UnixMilli() {
		return 0, ErrInvalid
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return 0, ErrUnavailable
	}
	var removed int64
	err := local.Transaction(ctx, s.db, func(tx *sql.Tx) error {
		var through int64
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(max(sequence),0) FROM data_changes WHERE owner=? AND at<?
 AND sequence<=COALESCE((SELECT min(sequence) FROM data_consumers WHERE owner=?),9223372036854775807)
 AND sequence<COALESCE((SELECT min(sequence) FROM data_changes WHERE owner=? AND at>=?),9223372036854775807)`, owner, before, owner, owner, before).Scan(&through); err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, "DELETE FROM data_changes WHERE owner=? AND sequence<=?", owner, through)
		if err != nil {
			return err
		}
		removed, err = result.RowsAffected()
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO data_retention(owner,pruned_through) VALUES(?,?) ON CONFLICT(owner) DO UPDATE SET pruned_through=max(pruned_through,excluded.pruned_through)", owner, through)
		return err
	})
	return removed, err
}
