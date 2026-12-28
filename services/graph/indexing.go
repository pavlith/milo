package graph

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

// Checkpoints are independent of resource rows and survive host restarts.
// Only the active owner can advance its own feed.
const indexingSchema = `
CREATE TABLE index_checkpoints (
 owner TEXT PRIMARY KEY,
 epoch TEXT NOT NULL,
 sequence INTEGER NOT NULL CHECK(sequence>=0)
);
`

const indexInterval = 3 * time.Second

type IndexChangesResolver func(context.Context, protocol.IndexChangesRequest) (protocol.IndexChangesPage, error)

// AttachIndexChanges opts one authenticated activation into automatic
// metadata and search-content indexing. The provider owns the durable feed.
func (o *Owner) AttachIndexChanges(resolve IndexChangesResolver) error {
	s := o.service
	s.mu.Lock()
	defer s.mu.Unlock()
	if !o.active() || resolve == nil || o.indexChanges != nil {
		return ErrInvalid
	}
	o.indexChanges = resolve
	go o.runIndexing(resolve)
	return nil
}

func (o *Owner) runIndexing(resolve IndexChangesResolver) {
	ticker := time.NewTicker(indexInterval)
	defer ticker.Stop()
	for {
		select {
		case <-o.ctx.Done():
			return
		case <-ticker.C:
		}
		// Global concurrency bound across all provider activations. One
		// bounded page per turn; durable failures retry on a later tick.
		select {
		case o.service.indexSlots <- struct{}{}:
		case <-o.ctx.Done():
			return
		}
		if o.ctx.Err() == nil {
			_ = o.indexPage(o.ctx, resolve)
		}
		<-o.service.indexSlots
	}
}

func (o *Owner) indexPage(parent context.Context, resolve IndexChangesResolver) error {
	var req protocol.IndexChangesRequest
	err := o.withStore(parent, func(ctx context.Context, db *store) error {
		err := db.db.QueryRowContext(ctx, "SELECT epoch,sequence FROM index_checkpoints WHERE owner=?", o.id).
			Scan(&req.Epoch, &req.After)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	})
	if err != nil {
		return err
	}
	ctx, cancel := o.operation(parent)
	page, err := resolve(ctx, req)
	cancel()
	if err != nil {
		return err
	}
	if !page.ValidFor(o.id, req) {
		return ErrInvalid
	}
	// A changed generation is a new feed. Old index candidates remain
	// subject to live verification, never trusted based on a checkpoint.
	if page.Epoch != req.Epoch {
		if err := o.saveIndexCheckpoint(parent, page.Epoch, 0); err != nil {
			return err
		}
	}
	for _, item := range page.Items {
		if err := parent.Err(); err != nil {
			return err
		}
		// No arbitrary traversal or cross-owner content grants. The
		// provider explicitly selected these own-resource references.
		_, err := o.service.RefreshSearchContent(parent, item.Ref, func(ref protocol.ResourceRef) bool {
			return ref == item.Ref
		})
		// Authoritative deletion has already removed the cached resource
		// and cascaded through relations and FTS. Other errors retry.
		if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		if err := o.saveIndexCheckpoint(parent, page.Epoch, item.Sequence); err != nil {
			return err
		}
	}
	return nil
}

func (o *Owner) saveIndexCheckpoint(parent context.Context, epoch string, sequence int64) error {
	return o.withStore(parent, func(ctx context.Context, db *store) error {
		return db.db.Mutate(ctx, nil, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO index_checkpoints(owner,epoch,sequence) VALUES(?,?,?)
 ON CONFLICT(owner) DO UPDATE SET epoch=excluded.epoch,sequence=excluded.sequence`, o.id, epoch, sequence)
			return err
		})
	})
}
