package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/reloj"
)

// ListarTopes devuelve los topes por categoría y vigencia ascendentes.
func (*Repositorio) ListarTopes(ctx context.Context, q db.Ejecutor) ([]dominio.TopeMonotributo, error) {
	filas, err := q.QueryContext(ctx, `SELECT id, categoria, tope_anual_centavos, vigencia_desde
		FROM tope_monotributo ORDER BY categoria, vigencia_desde`)
	if err != nil {
		return nil, fmt.Errorf("fiscal: listar topes: %w", err)
	}
	defer filas.Close()
	lista := []dominio.TopeMonotributo{}
	for filas.Next() {
		var t dominio.TopeMonotributo
		if err := filas.Scan(&t.ID, &t.Categoria, &t.TopeAnualCentavos, &t.VigenciaDesde); err != nil {
			return nil, fmt.Errorf("fiscal: leer tope: %w", err)
		}
		lista = append(lista, t)
	}
	return lista, filas.Err()
}

// InsertarTope guarda un tope; (categoría, vigencia) repetida es dominio.ErrTopeDuplicado.
func (*Repositorio) InsertarTope(ctx context.Context, tx db.Ejecutor, t dominio.TopeMonotributo, ahora time.Time) (dominio.TopeMonotributo, error) {
	f := db.Fecha(ahora)
	r, err := tx.ExecContext(ctx, `INSERT INTO tope_monotributo (categoria, tope_anual_centavos, vigencia_desde, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)`, t.Categoria, int64(t.TopeAnualCentavos), t.VigenciaDesde, f, f)
	if err != nil {
		if db.EsUnico(err) {
			return dominio.TopeMonotributo{}, dominio.ErrTopeDuplicado
		}
		return dominio.TopeMonotributo{}, fmt.Errorf("fiscal: insertar tope: %w", err)
	}
	t.ID, err = r.LastInsertId()
	return t, err
}

// ActualizarTope cambia monto y vigencia; id inexistente es ErrTopeNoExiste y vigencia repetida, ErrTopeDuplicado.
func (*Repositorio) ActualizarTope(ctx context.Context, tx db.Ejecutor, id int64, tope dinero.Centavos, vigenciaDesde string, ahora time.Time) (dominio.TopeMonotributo, error) {
	r, err := tx.ExecContext(ctx, `UPDATE tope_monotributo SET tope_anual_centavos = ?, vigencia_desde = ?, updated_at = ? WHERE id = ?`,
		int64(tope), vigenciaDesde, db.Fecha(ahora), id)
	if err != nil {
		if db.EsUnico(err) {
			return dominio.TopeMonotributo{}, dominio.ErrTopeDuplicado
		}
		return dominio.TopeMonotributo{}, fmt.Errorf("fiscal: actualizar tope: %w", err)
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return dominio.TopeMonotributo{}, dominio.ErrTopeNoExiste
	}
	return leerTope(ctx, tx, id)
}

// ObtenerTope devuelve un tope por id (dominio.ErrTopeNoExiste si no está).
func (*Repositorio) ObtenerTope(ctx context.Context, q db.Ejecutor, id int64) (dominio.TopeMonotributo, error) {
	return leerTope(ctx, q, id)
}

func leerTope(ctx context.Context, q db.Ejecutor, id int64) (dominio.TopeMonotributo, error) {
	var t dominio.TopeMonotributo
	err := q.QueryRowContext(ctx, `SELECT id, categoria, tope_anual_centavos, vigencia_desde FROM tope_monotributo WHERE id = ?`, id).
		Scan(&t.ID, &t.Categoria, &t.TopeAnualCentavos, &t.VigenciaDesde)
	if errors.Is(err, sql.ErrNoRows) {
		return t, dominio.ErrTopeNoExiste
	}
	if err != nil {
		return t, fmt.Errorf("fiscal: leer tope: %w", err)
	}
	return t, nil
}

// ConsultaFacturadoPorCuit es el SQL de FacturadoPorCuit: ?1 desde exclusivo y ?2 hasta (fechas ISO de Buenos Aires) y
// ?3 y ?4, los mismos bordes como instantes UTC para lo que no tiene fecha_cbte: desde ?3 inclusive hasta ?4 exclusive.
// Se exporta para que la prueba de migraciones haga EXPLAIN QUERY PLAN sobre la consulta real.
const ConsultaFacturadoPorCuit = `SELECT c.cuit,
			COALESCE(SUM(CASE
				WHEN c.tipo_cbte = 11 AND c.estado IN ('FacturadaCAE', 'ConNCParcial', 'AnuladaConNC') THEN c.monto_centavos
				WHEN c.tipo_cbte = 13 AND c.estado = 'FacturadaCAE' AND a.fecha_cbte > ?1 AND a.fecha_cbte <= ?2 THEN -c.monto_centavos
				ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN c.tipo_cbte = 11 AND c.estado = 'PendienteCAE' THEN c.monto_centavos ELSE 0 END), 0),
			MIN(CASE WHEN c.tipo_cbte = 11 THEN c.fecha_cbte END)
		FROM (SELECT id, cuit, tipo_cbte, estado, monto_centavos, fecha_cbte, cbte_asociado_id FROM comprobante_fiscal
			WHERE tipo_cbte IN (11, 13) AND estado NOT IN ('RechazadaARCA', 'Descartado')
			  AND fecha_cbte IS NOT NULL AND fecha_cbte > ?1 AND fecha_cbte <= ?2
			UNION ALL
			SELECT id, cuit, tipo_cbte, estado, monto_centavos, fecha_cbte, cbte_asociado_id FROM comprobante_fiscal
			WHERE tipo_cbte IN (11, 13) AND estado NOT IN ('RechazadaARCA', 'Descartado')
			  AND fecha_cbte IS NULL AND created_at >= ?3 AND created_at < ?4) c
		LEFT JOIN comprobante_fiscal a ON a.id = c.cbte_asociado_id AND c.tipo_cbte = 13
		GROUP BY c.cuit`

// finDelDia es el instante en que termina ese día de Buenos Aires, como lo guarda la base.
func finDelDia(dia string) (string, error) {
	t, err := time.ParseInLocation(time.DateOnly, dia, reloj.ZonaAR())
	if err != nil {
		return "", fmt.Errorf("fiscal: fecha del acumulado: %w", err)
	}
	return db.Fecha(t.AddDate(0, 0, 1)), nil
}

// FacturadoPorCuit acumula por CUIT la ventana (desdeExclusivo, hasta] (RN-02): facturas (tipo 11) con CAE suman y sus NC
// (tipo 13) con CAE restan solo si la factura asociada también está en la ventana; las pendientes van aparte, en trámite.
// Un comprobante sin fecha_cbte (pendiente sin número) entra por la fecha de alta en hora de Buenos Aires (shared/reloj).
func (*Repositorio) FacturadoPorCuit(ctx context.Context, q db.Ejecutor, desdeExclusivo, hasta string) (map[string]dominio.AcumuladoCuit, error) {
	desdeUTC, err := finDelDia(desdeExclusivo)
	if err != nil {
		return nil, err
	}
	hastaUTC, err := finDelDia(hasta)
	if err != nil {
		return nil, err
	}
	filas, err := q.QueryContext(ctx, ConsultaFacturadoPorCuit, desdeExclusivo, hasta, desdeUTC, hastaUTC)
	if err != nil {
		return nil, fmt.Errorf("fiscal: acumulado por CUIT: %w", err)
	}
	defer filas.Close()
	out := map[string]dominio.AcumuladoCuit{}
	for filas.Next() {
		var (
			cuit     string
			fact, tr int64
			primera  sql.NullString
		)
		if err := filas.Scan(&cuit, &fact, &tr, &primera); err != nil {
			return nil, fmt.Errorf("fiscal: leer acumulado: %w", err)
		}
		out[cuit] = dominio.AcumuladoCuit{Facturado: dinero.Centavos(fact), EnTramite: dinero.Centavos(tr), PrimeraFactura: primera.String}
	}
	return out, filas.Err()
}
