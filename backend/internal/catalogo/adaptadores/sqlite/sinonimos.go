package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

const selectSinonimo = `SELECT s.id, s.termino, s.tipo, s.equivalente, s.categoria_id, COALESCE(c.nombre, ''),
	s.ambos_sentidos, s.activo, s.created_at, s.updated_at
	FROM sinonimo s LEFT JOIN categoria c ON c.id = s.categoria_id`

func leerSinonimo(f escaneable) (dominio.Sinonimo, error) {
	var (
		x            dominio.Sinonimo
		tipo         string
		equiv        sql.NullString
		cat          sql.NullInt64
		ambos, activ int64
		creado, modi string
	)
	if err := f.Scan(&x.ID, &x.Termino, &tipo, &equiv, &cat, &x.CategoriaNombre, &ambos, &activ, &creado, &modi); err != nil {
		return x, err
	}
	x.Tipo = dominio.TipoSinonimo(tipo)
	x.Equivalente = equiv.String
	x.CategoriaID = cat.Int64
	x.AmbosSentidos, x.Activo = ambos == 1, activ == 1
	var err error
	if x.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return x, err
	}
	x.UpdatedAt, err = db.LeerFecha(modi)
	return x, err
}

// LeerSinonimo devuelve un sinónimo por id (dominio.ErrNoExiste si no está).
func (*Repositorio) LeerSinonimo(ctx context.Context, q db.Ejecutor, id int64) (dominio.Sinonimo, error) {
	x, err := leerSinonimo(q.QueryRowContext(ctx, selectSinonimo+" WHERE s.id = ? AND s.deleted_at IS NULL", id))
	return x, noExiste(err)
}

// ListarSinonimos lista los sinónimos en orden de término e id; con
// soloActivos, los apagados no salen.
func (*Repositorio) ListarSinonimos(ctx context.Context, q db.Ejecutor, soloActivos bool) ([]dominio.Sinonimo, error) {
	consulta := selectSinonimo + " WHERE s.deleted_at IS NULL"
	if soloActivos {
		consulta += " AND s.activo = 1"
	}
	filas, err := q.QueryContext(ctx, consulta+" ORDER BY s.termino, s.id")
	if err != nil {
		return nil, fmt.Errorf("listar sinónimos: %w", err)
	}
	defer filas.Close()
	out := []dominio.Sinonimo{}
	for filas.Next() {
		x, err := leerSinonimo(filas)
		if err != nil {
			return nil, fmt.Errorf("leer sinónimo: %w", err)
		}
		out = append(out, x)
	}
	return out, filas.Err()
}

// InsertarSinonimo da de alta un sinónimo activo; uno repetido da
// dominio.ErrSinonimoRepetido.
func (*Repositorio) InsertarSinonimo(ctx context.Context, q db.Ejecutor, d dominio.DatosSinonimo, ahora time.Time) (int64, error) {
	var equiv, cat any
	if d.Tipo == dominio.SinonimoPalabra {
		equiv = d.Equivalente
	} else {
		cat = d.CategoriaID
	}
	f := db.Fecha(ahora)
	r, err := q.ExecContext(ctx, `INSERT INTO sinonimo (termino, tipo, equivalente, categoria_id, ambos_sentidos, activo, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 1, ?, ?)`, d.Termino, string(d.Tipo), equiv, cat, boolInt(d.AmbosSentidos), f, f)
	if err != nil {
		return 0, traducirUnico(err)
	}
	return r.LastInsertId()
}

// FijarActivoSinonimo prende o apaga un sinónimo.
func (*Repositorio) FijarActivoSinonimo(ctx context.Context, q db.Ejecutor, id int64, activo bool, ahora time.Time) error {
	return unaFila(q.ExecContext(ctx, "UPDATE sinonimo SET activo = ?, updated_at = ? WHERE id = ?", boolInt(activo), db.Fecha(ahora), id))
}

// MasVendidos devuelve, por producto, los tickets distintos confirmados desde
// «desde» (RF-87). Cuenta ventas Confirmada y DevueltaParcial.
func (*Repositorio) MasVendidos(ctx context.Context, q db.Ejecutor, desde time.Time) (map[int64]int, error) {
	filas, err := q.QueryContext(ctx, `SELECT i.producto_id, COUNT(DISTINCT i.venta_id)
		FROM venta v JOIN item_venta i ON i.venta_id = v.id
		WHERE v.estado IN ('Confirmada', 'DevueltaParcial') AND v.fecha_hora >= ? AND i.producto_id IS NOT NULL
		GROUP BY i.producto_id`, db.Fecha(desde))
	if err != nil {
		return nil, fmt.Errorf("más vendidos: %w", err)
	}
	defer filas.Close()
	out := map[int64]int{}
	for filas.Next() {
		var id int64
		var n int
		if err := filas.Scan(&id, &n); err != nil {
			return nil, fmt.Errorf("leer más vendidos: %w", err)
		}
		out[id] = n
	}
	return out, filas.Err()
}

// QuitarSinonimo lo da de baja: deja de listarse y de aplicarse.
func (*Repositorio) QuitarSinonimo(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error {
	f := db.Fecha(ahora)
	return unaFila(q.ExecContext(ctx, "UPDATE sinonimo SET activo = 0, deleted_at = ?, updated_at = ? WHERE id = ?", f, f, id))
}
