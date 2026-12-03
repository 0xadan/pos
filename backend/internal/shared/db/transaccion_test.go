// RNF-14 10.1: transacciones de escritura cortas que se componen (venta + pagos +
// outbox en la misma). Commit si todo sale bien; rollback por error o pánico.
// T-PC1-03 (a).
package db_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

// 10.1: los repositorios reciben un Ejecutor; sirven la base, una conexión o una tx.
var (
	_ db.Ejecutor = (*sql.DB)(nil)
	_ db.Ejecutor = (*sql.Conn)(nil)
	_ db.Ejecutor = (*sql.Tx)(nil)
)

func insertar(ctx context.Context, tx db.Ejecutor, nombre string) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO prueba (nombre) VALUES (?)", nombre)
	return err
}

// 10.1: si fn devuelve nil, se confirma; mientras tanto, los lectores no ven nada.
func TestEnTransaccion_Commit(t *testing.T) {
	b, _ := abrir(t, fsPrueba())
	ctx := t.Context()

	err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := insertar(ctx, tx, "Ana"); err != nil {
			return err
		}
		if err := insertar(ctx, tx, "Beto"); err != nil {
			return err
		}
		if n := contar(t, tx, "SELECT count(*) FROM prueba"); n != 2 {
			t.Errorf("dentro de la transacción hay %d filas; quiero 2", n)
		}
		if n := contar(t, b.Lector(), "SELECT count(*) FROM prueba"); n != 0 {
			t.Errorf("antes del commit el lector ve %d filas; quiero 0", n)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("EnTransaccion: %v", err)
	}
	if n := contar(t, b.Lector(), "SELECT count(*) FROM prueba"); n != 2 {
		t.Errorf("después del commit el lector ve %d filas; quiero 2", n)
	}
}

// 10.1: si fn devuelve error, nada queda escrito y el error vuelve tal cual.
func TestEnTransaccion_RollbackPorError(t *testing.T) {
	b, _ := abrir(t, fsPrueba())
	ctx := t.Context()
	errPrueba := errors.New("falló a mitad")

	err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := insertar(ctx, tx, "Ana"); err != nil {
			return err
		}
		return errPrueba
	})
	if !errors.Is(err, errPrueba) {
		t.Fatalf("EnTransaccion = %v; quiero el error de fn", err)
	}
	if n := contar(t, b.Escritor(), "SELECT count(*) FROM prueba"); n != 0 {
		t.Errorf("después del rollback hay %d filas; quiero 0", n)
	}
}

// 10.1: si fn entra en pánico, se deshace, el pánico sigue y el escritor no
// queda tomado (hay una sola conexión: si quedara, la próxima se colgaría).
func TestEnTransaccion_RollbackPorPanico(t *testing.T) {
	b, _ := abrir(t, fsPrueba())
	ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancelar()

	recuperado := func() (r any) {
		defer func() { r = recover() }()
		_ = b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
			if err := insertar(ctx, tx, "Ana"); err != nil {
				t.Errorf("insertar: %v", err)
			}
			panic("pánico de prueba")
		})
		return nil
	}()
	if recuperado != "pánico de prueba" {
		t.Errorf("recover() = %v; quiero que EnTransaccion relance el pánico", recuperado)
	}

	if n := contar(t, b.Escritor(), "SELECT count(*) FROM prueba"); n != 0 {
		t.Errorf("después del pánico hay %d filas; quiero 0", n)
	}
	err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error { return insertar(ctx, tx, "Beto") })
	if err != nil {
		t.Fatalf("después del pánico el escritor no responde: %v", err)
	}
	if n := contar(t, b.Lector(), "SELECT count(*) FROM prueba"); n != 1 {
		t.Errorf("hay %d filas; quiero 1", n)
	}
}

// T-PC1-09 F4 r1: EnLectura corre fn en una transacción del pool de lectura,
// con una sola instantánea: lo que se confirma en el medio no se ve hasta
// terminar. Sirve para leer varias tablas de forma consistente.
func TestEnLectura_InstantaneaUnica(t *testing.T) {
	b, _ := abrir(t, fsPrueba())
	ctx := t.Context()
	if err := insertar(ctx, b.Escritor(), "Ana"); err != nil {
		t.Fatal(err)
	}

	err := b.EnLectura(ctx, func(q db.Ejecutor) error {
		if n := contar(t, q, "SELECT count(*) FROM prueba"); n != 1 {
			t.Errorf("primera lectura: %d filas; quiero 1", n)
		}
		if err := insertar(ctx, b.Escritor(), "Beto"); err != nil {
			return err
		}
		if n := contar(t, q, "SELECT count(*) FROM prueba"); n != 1 {
			t.Errorf("segunda lectura: %d filas; quiero 1 (la misma instantánea)", n)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("EnLectura: %v", err)
	}
	if n := contar(t, b.Lector(), "SELECT count(*) FROM prueba"); n != 2 {
		t.Errorf("después: %d filas; quiero 2", n)
	}
}

// T-PC1-09 F4 r1: el error de fn vuelve tal cual y el pool no queda tomado.
func TestEnLectura_DevuelveElError(t *testing.T) {
	b, _ := abrir(t, fsPrueba())
	errPrueba := errors.New("falló")
	for range 20 { // más vueltas que conexiones del pool
		if err := b.EnLectura(t.Context(), func(db.Ejecutor) error { return errPrueba }); !errors.Is(err, errPrueba) {
			t.Fatalf("EnLectura = %v; quiero el error de fn", err)
		}
	}
	if n := contar(t, b.Lector(), "SELECT count(*) FROM prueba"); n != 0 {
		t.Errorf("hay %d filas; quiero 0", n)
	}
}
