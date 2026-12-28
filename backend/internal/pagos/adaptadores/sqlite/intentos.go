package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

const (
	columnasIntento = `id, venta_id, numero, cuenta_cobro_id, monto_centavos, idempotency_key, external_reference,
		COALESCE(mp_order_id, ''), estado, vence_en, imprimir, created_at,
		COALESCE(respuesta_json, ''), medio`
	intentoAbierto = `estado IN ('Creado', 'EsperandoPago', 'Timeout')`
)

func escanearIntento(f interface{ Scan(...any) error }) (dominio.IntentoCobro, error) {
	var (
		i             dominio.IntentoCobro
		vence, creado string
		imprimir      int64
	)
	if err := f.Scan(&i.ID, &i.VentaID, &i.Numero, &i.CuentaCobroID, &i.Monto, &i.ClaveIdempotencia, &i.ReferenciaExterna,
		&i.OrdenID, &i.Estado, &vence, &imprimir, &creado, &i.Respuesta, &i.Medio); err != nil {
		return dominio.IntentoCobro{}, err
	}
	i.Imprimir = imprimir == 1
	var err error
	if i.VenceEn, err = db.LeerFecha(vence); err != nil {
		return dominio.IntentoCobro{}, err
	}
	i.CreadoEn, err = db.LeerFecha(creado)
	return i, err
}

// InsertarIntento guarda un intento nuevo (solo agregado).
func (*Repositorio) InsertarIntento(ctx context.Context, tx db.Ejecutor, i dominio.IntentoCobro) (dominio.IntentoCobro, error) {
	if i.Medio == "" {
		i.Medio = dominio.MedioIntentoQR
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO intento_cobro
		(venta_id, numero, medio, cuenta_cobro_id, monto_centavos, idempotency_key, external_reference, estado, respuesta_json, vence_en, imprimir, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?)`,
		i.VentaID, i.Numero, i.Medio, i.CuentaCobroID, int64(i.Monto), i.ClaveIdempotencia, i.ReferenciaExterna,
		string(i.Estado), i.Respuesta, db.Fecha(i.VenceEn), i.Imprimir, db.Fecha(i.CreadoEn))
	if err != nil {
		return dominio.IntentoCobro{}, fmt.Errorf("guardar intento de cobro: %w", err)
	}
	i.ID, err = res.LastInsertId()
	return i, err
}

// IntentosAbiertos devuelve los intentos sin resolver.
func (*Repositorio) IntentosAbiertos(ctx context.Context, q db.Ejecutor) ([]dominio.IntentoCobro, error) {
	return listarIntentos(ctx, q, intentoAbierto)
}

// IntentosConAviso devuelve los que dejaron un aviso (texto o cuotas distintas) que nadie marcó como visto.
func (*Repositorio) IntentosConAviso(ctx context.Context, q db.Ejecutor) ([]dominio.IntentoCobro, error) {
	return listarIntentos(ctx, q, `visto_en IS NULL AND estado IN ('Aprobado', 'Cancelado')
		AND (json_extract(respuesta_json, '$.`+dominio.ClaveRespuestaAviso+`') IS NOT NULL
			OR json_extract(respuesta_json, '$.`+dominio.ClaveRespuestaCuotasDistintas+`') IS NOT NULL)`)
}

// MarcarAvisoVisto anota el "Entendido". Repetirlo no cambia nada.
func (*Repositorio) MarcarAvisoVisto(ctx context.Context, tx db.Ejecutor, id int64, en time.Time) error {
	_, err := tx.ExecContext(ctx, `UPDATE intento_cobro SET visto_en = ?
		WHERE id = ? AND visto_en IS NULL AND estado IN ('Aprobado', 'Cancelado')`, db.Fecha(en), id)
	if err != nil {
		return fmt.Errorf("marcar aviso del intento %d: %w", id, err)
	}
	return nil
}

func listarIntentos(ctx context.Context, q db.Ejecutor, condicion string) ([]dominio.IntentoCobro, error) {
	filas, err := q.QueryContext(ctx, "SELECT "+columnasIntento+" FROM intento_cobro WHERE "+condicion+" ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("listar intentos: %w", err)
	}
	defer filas.Close()
	var out []dominio.IntentoCobro
	for filas.Next() {
		i, err := escanearIntento(filas)
		if err != nil {
			return nil, fmt.Errorf("leer intento: %w", err)
		}
		out = append(out, i)
	}
	return out, filas.Err()
}

func unIntento(fila *sql.Row) (dominio.IntentoCobro, bool, error) {
	i, err := escanearIntento(fila)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.IntentoCobro{}, false, nil
	}
	if err != nil {
		return dominio.IntentoCobro{}, false, fmt.Errorf("leer intento: %w", err)
	}
	return i, true, nil
}

// IntentoPorID lee un intento.
func (*Repositorio) IntentoPorID(ctx context.Context, q db.Ejecutor, id int64) (dominio.IntentoCobro, bool, error) {
	return unIntento(q.QueryRowContext(ctx, "SELECT "+columnasIntento+" FROM intento_cobro WHERE id = ?", id))
}

// UltimoIntento devuelve el intento de mayor número de la venta.
func (*Repositorio) UltimoIntento(ctx context.Context, q db.Ejecutor, ventaID int64) (dominio.IntentoCobro, bool, error) {
	return unIntento(q.QueryRowContext(ctx,
		"SELECT "+columnasIntento+" FROM intento_cobro WHERE venta_id = ? ORDER BY numero DESC LIMIT 1", ventaID))
}

// CambiarIntento actualiza solo si el estado sigue siendo desde. La orden se
// anota una sola vez.
func (*Repositorio) CambiarIntento(ctx context.Context, tx db.Ejecutor, id int64, desde, hacia dominio.EstadoIntento, ordenID, respuesta string) error {
	res, err := tx.ExecContext(ctx, `UPDATE intento_cobro SET estado = ?,
		mp_order_id = COALESCE(mp_order_id, NULLIF(?, '')), respuesta_json = COALESCE(NULLIF(?, ''), respuesta_json)
		WHERE id = ? AND estado = ?`, string(hacia), ordenID, respuesta, id, string(desde))
	if err != nil {
		return fmt.Errorf("actualizar intento %d: %w", id, err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return fmt.Errorf("actualizar intento %d: %w", id, dominio.ErrTransicionIntento)
	}
	return nil
}

func existe(ctx context.Context, q db.Ejecutor, consulta string, arg any) (bool, error) {
	var hay bool
	err := q.QueryRowContext(ctx, "SELECT EXISTS ("+consulta+")", arg).Scan(&hay)
	return hay, err
}

// CuentaTieneIntentoAbierto indica si la cuenta tiene un cobro sin resolver, de una venta o de una deuda (ADR 0128).
func (*Repositorio) CuentaTieneIntentoAbierto(ctx context.Context, q db.Ejecutor, cuentaID int64) (bool, error) {
	return existe(ctx, q, "SELECT 1 FROM intento_cobro WHERE cuenta_cobro_id = ?1 AND "+intentoAbierto+
		" UNION ALL SELECT 1 FROM intento_cobro_cc WHERE cuenta_cobro_id = ?1 AND "+intentoAbierto, cuentaID)
}

// CuentaTieneTardioPendiente indica si la cuenta tiene un pago de deuda aprobado que nadie anotó ni marcó devuelto.
func (*Repositorio) CuentaTieneTardioPendiente(ctx context.Context, q db.Ejecutor, cuentaID int64) (bool, error) {
	return existe(ctx, q, "SELECT 1 FROM intento_cobro_cc WHERE cuenta_cobro_id = ?1 AND tardio = 'PENDIENTE'", cuentaID)
}

// PagoExternoUsado indica si el ID externo ya está en un pago o en un intento
// Aprobado de una venta o de una deuda (RN-12). El intento en Timeout todavía no lo "usó".
func (*Repositorio) PagoExternoUsado(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error) {
	var hay bool
	err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pago WHERE id_externo = ?1)
		OR EXISTS (SELECT 1 FROM intento_cobro WHERE estado = 'Aprobado' AND CAST(json_extract(respuesta_json, '$.`+dominio.ClaveRespuestaIDExterno+`') AS TEXT) = ?1)
		OR EXISTS (SELECT 1 FROM intento_cobro_cc WHERE estado = 'Aprobado' AND CAST(json_extract(respuesta_json, '$.`+dominio.ClaveRespuestaIDExterno+`') AS TEXT) = ?1)`,
		idExterno).Scan(&hay)
	return hay, err
}

// VentaDePagoExterno devuelve el número de la venta que usó ese pago externo; false si no hay ninguna
// (no se usó, o lo usó un cobro de cuenta).
func (*Repositorio) VentaDePagoExterno(ctx context.Context, q db.Ejecutor, idExterno string) (int64, bool, error) {
	var numero sql.NullInt64
	err := q.QueryRowContext(ctx, `SELECT numero_ticket FROM venta WHERE id = COALESCE(
		(SELECT venta_id FROM pago WHERE id_externo = ?),
		(SELECT venta_id FROM intento_cobro WHERE estado = 'Aprobado' AND CAST(json_extract(respuesta_json, '$.`+dominio.ClaveRespuestaIDExterno+`') AS TEXT) = ? LIMIT 1))`,
		idExterno, idExterno).Scan(&numero)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("venta del pago externo: %w", err)
	}
	return numero.Int64, numero.Valid, nil
}

// VincularPagoManual anota el ID externo en el pago cobrado a mano (QR,
// TRANSFERENCIA o TARJETA) de esa venta, cuenta y monto (D1). Una sola vez.
func (*Repositorio) VincularPagoManual(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, medio string, monto dinero.Centavos, idExterno string) (bool, error) {
	res, err := tx.ExecContext(ctx, `UPDATE pago SET id_externo = ? WHERE id = (
		SELECT id FROM pago WHERE venta_id = ? AND cuenta_cobro_id = ? AND monto_centavos = ?
		AND medio = ? AND aprobado_manual = 1 AND estado = 'APROBADO' AND id_externo IS NULL ORDER BY id LIMIT 1)`,
		idExterno, ventaID, cuentaID, int64(monto), medio)
	if err != nil {
		return false, fmt.Errorf("vincular pago manual: %w", err)
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// IntentosDeVenta devuelve los intentos de la venta por número. No entran los que ya se devolvieron al
// salir de un cobro mixto (devolucion_tramo): esa plata ya no cubre la venta.
func (*Repositorio) IntentosDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) ([]dominio.IntentoCobro, error) {
	filas, err := q.QueryContext(ctx, "SELECT "+columnasIntento+` FROM intento_cobro WHERE venta_id = ?
		AND NOT EXISTS (SELECT 1 FROM devolucion_tramo d WHERE d.intento_id = intento_cobro.id) ORDER BY numero`, ventaID)
	if err != nil {
		return nil, fmt.Errorf("listar intentos de la venta: %w", err)
	}
	defer filas.Close()
	var out []dominio.IntentoCobro
	for filas.Next() {
		i, err := escanearIntento(filas)
		if err != nil {
			return nil, fmt.Errorf("leer intento: %w", err)
		}
		out = append(out, i)
	}
	return out, filas.Err()
}

// InicioCobroVenta devuelve cuándo se creó el primer intento de la venta.
func (*Repositorio) InicioCobroVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (time.Time, bool, error) {
	var ini sql.NullString
	if err := q.QueryRowContext(ctx, "SELECT MIN(created_at) FROM intento_cobro WHERE venta_id = ?", ventaID).Scan(&ini); err != nil {
		return time.Time{}, false, fmt.Errorf("inicio del cobro de la venta: %w", err)
	}
	if !ini.Valid {
		return time.Time{}, false, nil
	}
	t, err := db.LeerFecha(ini.String)
	return t, err == nil, err
}

// IntentoPorPagoExterno lee el intento cuyo PAGO tiene ese ID externo (RN-12).
func (*Repositorio) IntentoPorPagoExterno(ctx context.Context, q db.Ejecutor, idExterno string) (dominio.IntentoCobro, bool, error) {
	return unIntento(q.QueryRowContext(ctx, "SELECT "+columnasIntento+` FROM intento_cobro WHERE id = (
		SELECT intento_cobro_id FROM pago WHERE id_externo = ? AND intento_cobro_id IS NOT NULL)`, idExterno))
}
