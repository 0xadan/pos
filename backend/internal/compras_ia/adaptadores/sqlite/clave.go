// Package sqlite guarda la clave del LLM cifrada en la tabla secreto
// (RNF-04, ADR 0009).
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

// PropositoClave es el propósito (y AAD) de la clave del LLM.
const PropositoClave = "llm.clave_api"

// AlmacenClave lee, guarda y borra la clave del LLM.
type AlmacenClave struct{ cifrador *cifrado.Cifrador }

// NuevoAlmacenClave arma el almacén con el cifrador de la clave de datos.
func NuevoAlmacenClave(c *cifrado.Cifrador) *AlmacenClave { return &AlmacenClave{cifrador: c} }

// Leer devuelve la clave en claro. Sin fila: dominio.ErrSinClave. Valor que
// no se descifra (alterado, otra clave de datos, otro propósito):
// cifrado.ErrSecretoDanado. Los errores nunca llevan el valor.
func (a *AlmacenClave) Leer(ctx context.Context, q db.Ejecutor) (registro.Secreto, error) {
	var valor string
	err := q.QueryRowContext(ctx, "SELECT valor_cifrado FROM secreto WHERE proposito = ?", PropositoClave).Scan(&valor)
	if errors.Is(err, sql.ErrNoRows) {
		return "", dominio.ErrSinClave
	}
	if err != nil {
		return "", fmt.Errorf("leer la clave de la IA: %w", err)
	}
	plano, err := a.cifrador.Descifrar(valor, PropositoClave)
	if err != nil {
		// Formato desconocido o falla de autenticación: para quien llama, dañada.
		return "", fmt.Errorf("leer la clave de la IA: %w", cifrado.ErrSecretoDanado)
	}
	s := registro.Secreto(plano)
	clear(plano)
	return s, nil
}

// Guardar cifra y guarda la clave en la transacción de quien llama.
// reemplazo dice si ya había una (conserva created_at).
func (a *AlmacenClave) Guardar(ctx context.Context, tx db.Ejecutor, c registro.Secreto, ahora time.Time) (bool, error) {
	plano := []byte(c)
	valor, err := a.cifrador.Cifrar(plano, PropositoClave)
	clear(plano)
	if err != nil {
		return false, fmt.Errorf("cifrar la clave de la IA: %w", err)
	}
	f := db.Fecha(ahora)
	r, err := tx.ExecContext(ctx,
		"UPDATE secreto SET valor_cifrado = ?, updated_at = ? WHERE proposito = ?", valor, f, PropositoClave)
	if err != nil {
		return false, fmt.Errorf("guardar la clave de la IA: %w", err)
	}
	if n, err := r.RowsAffected(); err != nil {
		return false, fmt.Errorf("guardar la clave de la IA: %w", err)
	} else if n == 1 {
		return true, nil
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO secreto (proposito, valor_cifrado, created_at, updated_at) VALUES (?, ?, ?, ?)",
		PropositoClave, valor, f, f); err != nil {
		return false, fmt.Errorf("guardar la clave de la IA: %w", err)
	}
	return false, nil
}

// Borrar quita la clave. habia dice si existía.
func (a *AlmacenClave) Borrar(ctx context.Context, tx db.Ejecutor) (bool, error) {
	r, err := tx.ExecContext(ctx, "DELETE FROM secreto WHERE proposito = ?", PropositoClave)
	if err != nil {
		return false, fmt.Errorf("borrar la clave de la IA: %w", err)
	}
	n, err := r.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("borrar la clave de la IA: %w", err)
	}
	return n > 0, nil
}

// DatosClave dice cuándo se cargó la clave guardada y si Google la rechazó en la última llamada. Sin clave:
// fecha cero.
func (*AlmacenClave) DatosClave(ctx context.Context, q db.Ejecutor) (time.Time, bool, error) {
	var cargada string
	var rechazada bool
	err := q.QueryRowContext(ctx, `SELECT s.updated_at, r.id IS NOT NULL FROM secreto s
		LEFT JOIN llm_clave_rechazo r ON r.clave_cargada_en = s.updated_at WHERE s.proposito = ?`, PropositoClave).
		Scan(&cargada, &rechazada)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, fmt.Errorf("leer el estado de la clave de la IA: %w", err)
	}
	t, err := db.LeerFecha(cargada)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("leer el estado de la clave de la IA: %w", err)
	}
	return t, rechazada, nil
}

// AnotarRespuesta guarda si la IA rechazó la clave guardada (o que volvió a aceptarla).
func (*AlmacenClave) AnotarRespuesta(ctx context.Context, q db.Ejecutor, rechazada bool, ahora time.Time) error {
	var err error
	if rechazada {
		_, err = q.ExecContext(ctx, `INSERT OR REPLACE INTO llm_clave_rechazo (id, clave_cargada_en, rechazada_en)
			SELECT 1, updated_at, ? FROM secreto WHERE proposito = ?`, db.Fecha(ahora), PropositoClave)
	} else {
		_, err = q.ExecContext(ctx, "DELETE FROM llm_clave_rechazo")
	}
	if err != nil {
		return fmt.Errorf("anotar la respuesta a la clave de la IA: %w", err)
	}
	return nil
}
