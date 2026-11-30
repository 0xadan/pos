package db

import (
	"context"
	"database/sql"
	"errors"
)

// Ejecutor es lo común a *sql.DB, *sql.Conn y *sql.Tx: permite componer
// repositorios dentro de la transacción de quien llama.
type Ejecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// EnTransaccion corre fn en una transacción de escritura: commit si fn
// devuelve nil; rollback si devuelve error o entra en pánico (y lo relanza).
// Las transacciones tienen que ser cortas: nada de red, impresora ni ARCA adentro.
func (b *Base) EnTransaccion(ctx context.Context, fn func(tx Ejecutor) error) (err error) {
	return enTransaccion(ctx, b.escritor, fn)
}

func enTransaccion(ctx context.Context, escritor *sql.DB, fn func(tx Ejecutor) error) (err error) {
	tx, err := escritor.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	terminada := false
	defer func() {
		if !terminada {
			_ = tx.Rollback()
		}
	}()

	if err := fn(tx); err != nil {
		terminada = true
		if errRB := tx.Rollback(); errRB != nil && !errors.Is(errRB, sql.ErrTxDone) {
			return errors.Join(err, errRB)
		}
		return err
	}
	terminada = true
	return tx.Commit()
}
