package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Anulación de un cobro de cuenta corriente (0116, ADR 0126).

// InsertarAnulacionCobro agrega la anulación, deja de contar las imputaciones del cobro y devuelve su id (solo agregado).
func (*Repositorio) InsertarAnulacionCobro(ctx context.Context, tx db.Ejecutor, a dominio.AnulacionCobro) (int64, error) {
	r, err := tx.ExecContext(ctx, `INSERT INTO anulacion_cobro_cc
		(pago_id, movimiento_cc_id, turno_id, monto_centavos, motivo, usuario_id, autorizado_por, clave_solicitud, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, a.PagoID, a.MovimientoID, a.TurnoID, int64(a.MontoCentavos), a.Motivo,
		a.UsuarioID, a.AutorizadoPor, a.ClaveSolicitud, db.Fecha(a.CreatedAt))
	if err != nil {
		return 0, fmt.Errorf("guardar la anulación del cobro: %w", err)
	}
	id, err := r.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("guardar la anulación del cobro: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO imputacion_cc_anulada (imputacion_id, anulacion_id, created_at)
		SELECT i.id, ?, ? FROM imputacion_cc i JOIN pago p ON p.movimiento_cc_id = i.abono_movimiento_id WHERE p.id = ?`,
		id, db.Fecha(a.CreatedAt), a.PagoID); err != nil {
		return 0, fmt.Errorf("anular las imputaciones del cobro: %w", err)
	}
	return id, nil
}

// AnulacionPorClave devuelve la anulación guardada con esa clave de envío; nil si no se usó.
func (*Repositorio) AnulacionPorClave(ctx context.Context, q db.Ejecutor, clave string) (*dominio.AnulacionCobro, error) {
	return leerAnulacion(ctx, q, "a.clave_solicitud = ?", clave)
}

// leerAnulacion lee una anulación por una condición (constante del código, nunca datos); nil si no hay.
func leerAnulacion(ctx context.Context, q db.Ejecutor, condicion string, arg any) (*dominio.AnulacionCobro, error) {
	var a dominio.AnulacionCobro
	var monto int64
	var creado, cobrado string
	err := q.QueryRowContext(ctx, `SELECT a.id, a.pago_id, a.movimiento_cc_id, a.turno_id, a.monto_centavos, a.motivo, a.clave_solicitud,
			a.usuario_id, a.autorizado_por, a.created_at, u.nombre, z.nombre, m.fecha_hora
		FROM anulacion_cobro_cc a JOIN pago p ON p.id = a.pago_id JOIN movimiento_cc m ON m.id = p.movimiento_cc_id
		JOIN usuario u ON u.id = a.usuario_id JOIN usuario z ON z.id = a.autorizado_por WHERE `+condicion, arg).
		Scan(&a.ID, &a.PagoID, &a.MovimientoID, &a.TurnoID, &monto, &a.Motivo, &a.ClaveSolicitud, &a.UsuarioID, &a.AutorizadoPor,
			&creado, &a.UsuarioNombre, &a.AutorizoNombre, &cobrado)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("leer la anulación del cobro: %w", err)
	}
	a.MontoCentavos = dinero.Centavos(monto)
	if a.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return nil, fmt.Errorf("anulación %d created_at: %w", a.ID, err)
	}
	if a.FechaCobro, err = db.LeerFecha(cobrado); err != nil {
		return nil, fmt.Errorf("anulación %d fecha del cobro: %w", a.ID, err)
	}
	return &a, nil
}

// FacturaParaAnular mira la factura del cobro, la suya o la del cobro recibido unido a él, y sus Notas de Crédito. Una
// pedida que todavía no se creó cuenta como en trámite; la que quedó sin emitir por falta de receptor, no.
func (*Repositorio) FacturaParaAnular(ctx context.Context, q db.Ejecutor, pagoID int64) (dominio.FacturaDeCobroAnular, error) {
	var f dominio.FacturaDeCobroAnular
	err := q.QueryRowContext(ctx, `WITH cobro AS (SELECT id FROM cobro_recibido WHERE pago_id = ?1),
			factura AS (SELECT id, estado FROM comprobante_fiscal WHERE tipo_cbte = 11 AND estado NOT IN ('Descartado', 'AnuladaConNC')
				AND (pago_id = ?1 OR cobro_recibido_id IN (SELECT id FROM cobro))),
			nota AS (SELECT n.estado FROM comprobante_fiscal n JOIN factura f ON f.id = n.cbte_asociado_id WHERE n.tipo_cbte = 13)
		SELECT EXISTS (SELECT 1 FROM transferencia_a_elegir t JOIN pago p ON p.id = t.pago_id WHERE t.pago_id = ?1 AND t.ninguna_en IS NULL AND p.id_externo IS NULL),
			EXISTS (SELECT 1 FROM factura WHERE estado = 'RechazadaARCA'),
			EXISTS (SELECT 1 FROM factura WHERE estado = 'PendienteCAE') OR EXISTS (SELECT 1 FROM outbox o WHERE o.estado <> 'PROCESADO' AND (
				(o.evento = 'CobroCCFacturacionPedida' AND json_extract(o.payload_json, '$.pago_id') = ?1
					AND (SELECT g.monto_centavos FROM cobro_cc_facturable g WHERE g.pago_id = ?1) > 0)
				OR (o.evento = 'CobroRecibidoFacturacionPedida' AND json_extract(o.payload_json, '$.cobro_recibido_id') IN (SELECT id FROM cobro)))),
			EXISTS (SELECT 1 FROM factura WHERE estado IN ('FacturadaCAE', 'ConNCParcial')),
			EXISTS (SELECT 1 FROM nota WHERE estado = 'RechazadaARCA'), EXISTS (SELECT 1 FROM nota WHERE estado = 'PendienteCAE')`, pagoID).
		Scan(&f.Elegir, &f.Rechazada, &f.EnTramite, &f.Vigente, &f.NCRechazada, &f.NCEnTramite)
	if err != nil {
		return f, fmt.Errorf("leer la factura del cobro %d: %w", pagoID, err)
	}
	return f, nil
}

// AjustesPropiosPendientes devuelve, de los saldos a favor sin usar, los que son de una deuda en particular: el de una
// devolución de fiado, de su compra, y el de una corrección, de la deuda inicial (RN-01, ADR 0120).
func (*Repositorio) AjustesPropiosPendientes(ctx context.Context, q db.Ejecutor, clienteID int64) ([]dominio.AjustePropio, error) {
	filas, err := q.QueryContext(ctx, `SELECT * FROM (SELECT m.id, -m.monto_centavos
				- COALESCE((SELECT SUM(i.monto_centavos) FROM imputacion_cc_vigente i WHERE i.abono_movimiento_id = m.id), 0) AS resto,
			COALESCE((SELECT c.id FROM movimiento_cc c WHERE c.venta_id = m.venta_id AND c.tipo = 'CARGO' ORDER BY c.id LIMIT 1), 0)
		FROM movimiento_cc m WHERE m.cliente_id = ? AND m.tipo = 'AJUSTE' AND m.monto_centavos < 0
			AND (m.venta_id IS NOT NULL OR EXISTS (SELECT 1 FROM correccion_deuda_inicial k WHERE k.movimiento_id = m.id))
		ORDER BY m.fecha_hora, m.id) WHERE resto > 0`, clienteID)
	if err != nil {
		return nil, fmt.Errorf("leer los ajustes del cliente %d: %w", clienteID, err)
	}
	defer filas.Close()
	var out []dominio.AjustePropio
	for filas.Next() {
		var a dominio.AjustePropio
		var resto int64
		if err := filas.Scan(&a.MovimientoID, &resto, &a.CargoID); err != nil {
			return nil, err
		}
		a.RemanenteCentavos = dinero.Centavos(resto)
		out = append(out, a)
	}
	return out, filas.Err()
}
