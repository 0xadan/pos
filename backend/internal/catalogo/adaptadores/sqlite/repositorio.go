// Package sqlite implementa servicio.Repositorio del catálogo sobre la base
// SQLite (0002_catalogo.sql). Las consultas corren sobre el db.Ejecutor que
// pasa el servicio: la transacción de escritura o el pool de lectura.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
)

// Repositorio es el adaptador SQLite del catálogo.
type Repositorio struct{}

// El adaptador cumple el puerto del servicio.
var _ servicio.Repositorio = (*Repositorio)(nil)

// NuevoRepositorio arma el repositorio. No guarda la base: cada método usa
// el ejecutor que le pasa el servicio (hallazgo 10 de la revisión de la
// parte a). El parámetro queda para no cambiar el armado.
func NuevoRepositorio(*db.Base) *Repositorio { return &Repositorio{} }

// fechaNula convierte una fecha opcional al valor de la columna.
func fechaNula(t *time.Time) any {
	if t == nil {
		return nil
	}
	return db.Fecha(*t)
}

// leerFechaNula interpreta una columna de fecha que admite NULL.
func leerFechaNula(s sql.NullString) (*time.Time, error) {
	if !s.Valid {
		return nil, nil
	}
	t, err := db.LeerFecha(s.String)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// noExiste traduce sql.ErrNoRows a dominio.ErrNoExiste.
func noExiste(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.ErrNoExiste
	}
	return err
}

// traducirUnico convierte la violación de un índice único (respaldo de lo que
// ya revisa el servicio) en el error de dominio que corresponde.
func traducirUnico(err error) error {
	if err == nil {
		return nil
	}
	m := err.Error()
	if !strings.Contains(m, "UNIQUE constraint failed") {
		return err
	}
	switch {
	case strings.Contains(m, "producto.referencia"):
		return dominio.ErrReferenciaRepetida
	case strings.Contains(m, "producto.codigo_generico"):
		return dominio.ErrCodigoGenericoRepetido
	case strings.Contains(m, "producto.plu"):
		return dominio.ErrPLURepetido
	case strings.Contains(m, "codigo_barra.codigo"):
		return dominio.ErrCodigoBarraRepetido
	case strings.Contains(m, ".nombre"):
		return dominio.ErrNombreRepetido
	}
	return err
}

// unaFila exige que un UPDATE haya tocado exactamente una fila.
func unaFila(r sql.Result, err error) error {
	if err != nil {
		return traducirUnico(err)
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return dominio.ErrNoExiste
	}
	return nil
}

// Dueno devuelve el Dueño sin baja lógica y si tiene PIN (pin_hash no nulo).
func (*Repositorio) Dueno(ctx context.Context, q db.Ejecutor) (int64, bool, error) {
	var (
		id       int64
		tienePIN bool
	)
	err := q.QueryRowContext(ctx, `SELECT id, pin_hash IS NOT NULL FROM usuario
		WHERE rol = 'DUENO' AND deleted_at IS NULL ORDER BY id LIMIT 1`).Scan(&id, &tienePIN)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, servicio.ErrSinDueno
	}
	if err != nil {
		return 0, false, fmt.Errorf("buscar el Dueño: %w", err)
	}
	return id, tienePIN, nil
}

// CajaPCID devuelve el dispositivo «Caja PC».
func (*Repositorio) CajaPCID(ctx context.Context, q db.Ejecutor) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT id FROM dispositivo
		WHERE nombre = 'Caja PC' AND tipo = 'CAJA' AND deleted_at IS NULL ORDER BY id LIMIT 1`).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("buscar el dispositivo Caja PC: %w", err)
	}
	return id, nil
}
