package db

import (
	"context"
	"errors"
	"fmt"
)

// ErrSavepointRoto: no se pudo deshacer lo hecho dentro del savepoint; el llamador tiene que abortar la transacción.
var ErrSavepointRoto = errors.New("no se pudo deshacer el savepoint")

// EnSavepoint corre fn dentro de un SAVEPOINT de la transacción del llamador: si falla, deshace solo lo de fn y
// devuelve el error sin abortar el resto. nombre es una constante del código, nunca un dato de afuera.
func EnSavepoint(ctx context.Context, tx Ejecutor, nombre string, fn func() error) error {
	if _, err := tx.ExecContext(ctx, "SAVEPOINT "+nombre); err != nil {
		return err
	}
	if err := fn(); err != nil {
		if _, errRb := tx.ExecContext(ctx, "ROLLBACK TO "+nombre); errRb != nil {
			return fmt.Errorf("%w: %v", ErrSavepointRoto, errRb)
		}
		_, _ = tx.ExecContext(ctx, "RELEASE "+nombre)
		return err
	}
	_, err := tx.ExecContext(ctx, "RELEASE "+nombre)
	return err
}
