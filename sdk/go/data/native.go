package data

import (
	"context"
	"database/sql"
)

// NativeRepository is injected into trusted, host-linked Go services.
// It has no RPC binding and exposes neither a pool nor a filesystem path.
type NativeRepository interface {
	QueryRowContext(context.Context, string, ...any) Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	BeginTx(context.Context, *sql.TxOptions) (*sql.Tx, error)
	Transaction(context.Context, func(*sql.Tx) error) error
}

type Row interface{ Scan(...any) error }

// NativeSchema describes a privately owned relational store.
type NativeSchema struct {
	Owner, Namespace    string
	Tables              []string
	Baseline            string
	Initial, Migrations []string
	LegacyFile          string
	BeforeUpgrade       func(context.Context, *sql.Tx, int) error
}
