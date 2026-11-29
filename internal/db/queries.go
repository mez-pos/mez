package db

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/mez-pos/mez/internal/db/gen"
)

// Queries is the generated query set bound to the read pool.
//
// It cannot write: the pool is opened mode=ro, so a statement that tries fails
// in SQLite rather than racing the writer. Reach for WriteTx to change
// anything.
func (d *DB) Queries() *gen.Queries {
	return gen.New(d.read)
}

// ReadTx runs fn inside one read-only transaction on the read pool, with the
// generated query set bound to it. Every read fn makes sees the database as
// it stood at the first of them: a write committed in between is seen whole
// or not at all, never half (EC-18, ADR-700). Under WAL a read blocks no
// writer; it holds its moment until it ends, so keep it to one answer's reads.
//
// fn reads through the q it is given and nothing else: a read through
// Queries or Reader inside it sees another moment, and waits on a second
// connection while holding one, so two at once can take a small pool whole
// and wait on each other. fn's error comes back as it is, so a typed error
// still matches.
func (d *DB) ReadTx(ctx context.Context, fn func(*gen.Queries) error) error {
	tx, err := d.read.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return fmt.Errorf("db: starting a read: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(gen.New(tx)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("db: finishing a read: %w", err)
	}
	return nil
}

// WriteTx runs fn inside a write transaction with the generated query set
// bound to it.
//
// This is how every write happens. The transaction is the point: an invoice
// number allocated for an order that then fails to commit is a gap in the
// series, and docs/02-domain.md is blunt about what a gap costs.
//
//	err := database.WriteTx(ctx, func(q *gen.Queries) error {
//	    venue, err := q.CreateVenue(ctx, params)
//	    ...
//	})
//
// Use Tx directly when a write needs SQL that sqlc does not generate,
// Queries for a read, and ReadTx for reads that must agree.
func (d *DB) WriteTx(ctx context.Context, fn func(*gen.Queries) error) error {
	return d.Tx(ctx, func(tx *sql.Tx) error {
		return fn(gen.New(tx))
	})
}
