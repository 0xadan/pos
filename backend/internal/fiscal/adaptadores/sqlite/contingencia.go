package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

var _ servicio.RepoContingencia = (*Repositorio)(nil)

// columnasPendiente lleva también el comprobante asociado de una NC (LEFT JOIN): sin él, MismoContenido no compara CbtesAsoc.
const columnasPendiente = `c.id, c.cuit, c.punto_venta, c.tipo_cbte, c.numero, c.fecha_cbte, c.doc_tipo, c.doc_nro, c.condicion_iva_receptor,
	c.monto_centavos, c.estado, c.intentos, c.venta_id, c.pago_id, c.cbte_asociado_id, c.created_at, c.updated_at, c.response_xml,
	a.tipo_cbte, a.punto_venta, a.numero, a.cuit, a.fecha_cbte`

const desdePendiente = ` FROM comprobante_fiscal c LEFT JOIN comprobante_fiscal a ON a.id = c.cbte_asociado_id`

func escanearPendiente(r escaner) (servicio.FilaPendiente, error) {
	var (
		f                   servicio.FilaPendiente
		numero, venta, pago sql.NullInt64
		asoc                sql.NullInt64
		aso                 asociadoFila
		fecha, resp         sql.NullString
		docNro, estado      string
		condicion, monto    int64
		creado, actualizado string
	)
	if err := r.Scan(&f.ID, &f.CUIT, &f.PuntoVenta, &f.TipoCbte, &numero, &fecha, &f.DocTipo, &docNro, &condicion, &monto,
		&estado, &f.Intentos, &venta, &pago, &asoc, &creado, &actualizado, &resp,
		&aso.tipo, &aso.pv, &aso.numero, &aso.cuit, &aso.fecha); err != nil {
		return servicio.FilaPendiente{}, err
	}
	var err error
	if f.DocNro, err = strconv.ParseInt(docNro, 10, 64); err != nil {
		return servicio.FilaPendiente{}, fmt.Errorf("fiscal: documento del comprobante: %w", err)
	}
	if fecha.Valid {
		d, err := time.Parse("2006-01-02", fecha.String)
		if err != nil {
			return servicio.FilaPendiente{}, fmt.Errorf("fiscal: fecha del comprobante: %w", err)
		}
		f.FechaCbte = d.Add(12 * time.Hour)
	}
	if f.Creado, err = db.LeerFecha(creado); err != nil {
		return servicio.FilaPendiente{}, err
	}
	if f.Actualizado, err = db.LeerFecha(actualizado); err != nil {
		return servicio.FilaPendiente{}, err
	}
	f.Numero, f.CondicionIVAReceptor, f.MontoCentavos = numero.Int64, int(condicion), dinero.Centavos(monto)
	f.Estado, f.VentaID, f.PagoID, f.CbteAsociadoID = dominio.EstadoComprobante(estado), venta.Int64, pago.Int64, asoc.Int64
	aso.id = asoc
	f.Asociado = aso.cbte()
	f.ResponseXML = resp.String
	return f, nil
}

// ListarPendientes devuelve los PendienteCAE y RechazadaARCA, en orden de id.
func (*Repositorio) ListarPendientes(ctx context.Context, q db.Ejecutor) ([]servicio.FilaPendiente, error) {
	filas, err := q.QueryContext(ctx, `SELECT `+columnasPendiente+` `+desdePendiente+`
		WHERE c.estado IN ('PendienteCAE', 'RechazadaARCA') ORDER BY c.id`)
	if err != nil {
		return nil, fmt.Errorf("fiscal: listar los pendientes: %w", err)
	}
	defer filas.Close()
	var out []servicio.FilaPendiente
	for filas.Next() {
		f, err := escanearPendiente(filas)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, filas.Err()
}

// LeerPendiente lee un comprobante con los campos del listado (sea cual sea su estado).
func (*Repositorio) LeerPendiente(ctx context.Context, q db.Ejecutor, id int64) (servicio.FilaPendiente, bool, error) {
	f, err := escanearPendiente(q.QueryRowContext(ctx, `SELECT `+columnasPendiente+desdePendiente+` WHERE c.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.FilaPendiente{}, false, nil
	}
	if err != nil {
		return servicio.FilaPendiente{}, false, fmt.Errorf("fiscal: leer el comprobante: %w", err)
	}
	return f, true, nil
}

// EmisionesDetenidas: comprobantes cuya emisión quedó retenida al restaurar un backup (ADR 0083).
func (*Repositorio) EmisionesDetenidas(ctx context.Context, q db.Ejecutor) (map[int64]bool, error) {
	filas, err := q.QueryContext(ctx, `SELECT json_extract(payload_json, '$.comprobante_id') FROM outbox
		WHERE evento = ? AND estado = 'PENDIENTE' AND proximo_intento = ?`,
		servicio.EventoComprobanteEmisionPedida, db.Fecha(servicio.EmisionDetenida))
	if err != nil {
		return nil, fmt.Errorf("fiscal: leer las emisiones detenidas: %w", err)
	}
	defer filas.Close()
	out := map[int64]bool{}
	for filas.Next() {
		var id sql.NullInt64
		if err := filas.Scan(&id); err != nil {
			return nil, err
		}
		out[id.Int64] = true
	}
	return out, filas.Err()
}

// SoltarEmision hace que a una emisión detenida (ADR 0083) le toque ya.
func (*Repositorio) SoltarEmision(ctx context.Context, tx db.Ejecutor, id int64, ahora time.Time) error {
	_, err := tx.ExecContext(ctx, `UPDATE outbox SET proximo_intento = ? WHERE evento = ? AND estado = 'PENDIENTE'
		AND proximo_intento = ? AND json_extract(payload_json, '$.comprobante_id') = ?`,
		db.Fecha(ahora), servicio.EventoComprobanteEmisionPedida, db.Fecha(servicio.EmisionDetenida), id)
	if err != nil {
		return fmt.Errorf("fiscal: soltar la emisión del comprobante %d: %w", id, err)
	}
	return nil
}

// EmisionesAbiertas: comprobantes con un ComprobanteEmisionPedida PENDIENTE o EN_PROCESO (un ERROR no se reintenta, así
// que no cuenta) y último código de cierre de los eventos cerrados con motivo (usa el índice outbox_cierres).
func (*Repositorio) EmisionesAbiertas(ctx context.Context, q db.Ejecutor) (map[int64]bool, map[int64]string, error) {
	abiertas, cierres := map[int64]bool{}, map[int64]string{}
	filas, err := q.QueryContext(ctx, `SELECT json_extract(payload_json, '$.comprobante_id'), estado FROM outbox
		WHERE evento = ? AND estado <> 'PROCESADO'`, servicio.EventoComprobanteEmisionPedida)
	if err != nil {
		return nil, nil, fmt.Errorf("fiscal: leer los eventos de emisión: %w", err)
	}
	for filas.Next() {
		var id sql.NullInt64
		var estado string
		if err := filas.Scan(&id, &estado); err != nil {
			filas.Close()
			return nil, nil, err
		}
		if id.Valid && (estado == "PENDIENTE" || estado == "EN_PROCESO") {
			abiertas[id.Int64] = true
		}
	}
	if err := filas.Err(); err != nil {
		filas.Close()
		return nil, nil, err
	}
	filas.Close()
	// Solo los cierres desde el comprobante pendiente más antiguo: un evento anterior no puede ser de ninguno de los listados
	// (se publica después de crear el comprobante). Sin pendientes, el subselect es NULL y no devuelve nada.
	filas, err = q.QueryContext(ctx, `SELECT json_extract(payload_json, '$.comprobante_id'), ultimo_error FROM outbox
		WHERE evento = ? AND estado = 'PROCESADO' AND ultimo_error IS NOT NULL
		AND created_at >= (SELECT min(created_at) FROM comprobante_fiscal WHERE estado IN ('PendienteCAE', 'RechazadaARCA'))
		ORDER BY created_at, id`, servicio.EventoComprobanteEmisionPedida)
	if err != nil {
		return nil, nil, fmt.Errorf("fiscal: leer los cierres de emisión: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var id sql.NullInt64
		var codigo string
		if err := filas.Scan(&id, &codigo); err != nil {
			return nil, nil, err
		}
		if id.Valid {
			cierres[id.Int64] = codigo
		}
	}
	return abiertas, cierres, filas.Err()
}

// EmisionAbierta: el comprobante tiene un ComprobanteEmisionPedida PENDIENTE o EN_PROCESO (índice outbox_abiertos).
func (*Repositorio) EmisionAbierta(ctx context.Context, q db.Ejecutor, id int64) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM outbox WHERE evento = ? AND estado <> 'PROCESADO' AND estado <> 'ERROR'
		AND json_extract(payload_json, '$.comprobante_id') = ?`, servicio.EventoComprobanteEmisionPedida, id).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("fiscal: leer el evento de emisión: %w", err)
	}
	return n > 0, nil
}

// EventoEmisionAbierto devuelve el ComprobanteEmisionPedida PENDIENTE o EN_PROCESO más nuevo del comprobante.
// «estado <> 'PROCESADO'» repite la condición del índice outbox_abiertos (B-018).
func (*Repositorio) EventoEmisionAbierto(ctx context.Context, q db.Ejecutor, id int64) (servicio.EventoEmision, bool, error) {
	var (
		ev      servicio.EventoEmision
		proximo string
	)
	err := q.QueryRowContext(ctx, `SELECT id, estado, intentos, proximo_intento, ultimo_error IS NOT NULL FROM outbox
		WHERE evento = ? AND estado <> 'PROCESADO' AND estado IN ('PENDIENTE', 'EN_PROCESO')
		AND json_extract(payload_json, '$.comprobante_id') = ? ORDER BY id DESC LIMIT 1`,
		servicio.EventoComprobanteEmisionPedida, id).Scan(&ev.ID, &ev.Estado, &ev.Intentos, &proximo, &ev.ConError)
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.EventoEmision{}, false, nil
	}
	if err != nil {
		return servicio.EventoEmision{}, false, fmt.Errorf("fiscal: leer el evento de emisión: %w", err)
	}
	if ev.Proximo, err = db.LeerFecha(proximo); err != nil {
		return servicio.EventoEmision{}, false, fmt.Errorf("fiscal: leer el evento de emisión: %w", err)
	}
	return ev, true, nil
}

func leerEventos(filas *sql.Rows) ([]servicio.FilaEvento, error) {
	defer filas.Close()
	var out []servicio.FilaEvento
	for filas.Next() {
		var e servicio.FilaEvento
		var ultimo sql.NullString
		var creado string
		if err := filas.Scan(&e.ID, &e.Evento, &e.Estado, &e.Payload, &ultimo, &e.Intentos, &creado); err != nil {
			return nil, err
		}
		var err error
		if e.Creado, err = db.LeerFecha(creado); err != nil {
			return nil, err
		}
		e.UltimoError = ultimo.String
		out = append(out, e)
	}
	return out, filas.Err()
}

// EventosFacturacion: los tres pedidos de factura (venta, cobro de cuenta y cobro recibido sin venta) abiertos con
// intentos, en ERROR o que siguen esperando algo (el outbox no cuenta ese intento: SeguirEn).
func (*Repositorio) EventosFacturacion(ctx context.Context, q db.Ejecutor) ([]servicio.FilaEvento, error) {
	filas, err := q.QueryContext(ctx, `SELECT id, evento, estado, payload_json, ultimo_error, intentos, created_at FROM outbox
		WHERE evento IN (?, ?, ?) AND estado <> 'PROCESADO' AND (intentos > 0 OR estado = 'ERROR' OR proximo_intento > created_at) ORDER BY id`,
		servicio.EventoVentaFacturacionPedida, servicio.EventoCobroCCFacturacionPedida, servicio.EventoCobroRecibidoFacturacionPedida)
	if err != nil {
		return nil, fmt.Errorf("fiscal: leer los eventos de facturación: %w", err)
	}
	return leerEventos(filas)
}

// PedidosFacturaAbiertos: los tres pedidos de factura que el worker todavía va a procesar (un ERROR no se reintenta).
func (*Repositorio) PedidosFacturaAbiertos(ctx context.Context, q db.Ejecutor) ([]servicio.FilaEvento, error) {
	filas, err := q.QueryContext(ctx, `SELECT id, evento, estado, payload_json, ultimo_error, intentos, created_at FROM outbox
		WHERE evento IN (?, ?, ?) AND estado <> 'PROCESADO' AND estado <> 'ERROR' ORDER BY id`,
		servicio.EventoVentaFacturacionPedida, servicio.EventoCobroCCFacturacionPedida, servicio.EventoCobroRecibidoFacturacionPedida)
	if err != nil {
		return nil, fmt.Errorf("fiscal: leer los pedidos de factura: %w", err)
	}
	return leerEventos(filas)
}

// FacturasPorSalir: las Facturas C PendienteCAE del CUIT que el worker va a emitir, con la fecha en que se cobró.
func (*Repositorio) FacturasPorSalir(ctx context.Context, q db.Ejecutor, cuit string) ([]servicio.FacturaAtrasada, error) {
	filas, err := q.QueryContext(ctx, `SELECT COALESCE(c.venta_id, 0), COALESCE(c.pago_id, 0),
			COALESCE(p.created_at, v.fecha_hora, r.fecha_pago, c.created_at), c.monto_centavos
		FROM comprobante_fiscal c
		LEFT JOIN pago p ON p.id = c.pago_id
		LEFT JOIN venta v ON v.id = c.venta_id
		LEFT JOIN cobro_recibido r ON r.id = c.cobro_recibido_id
		WHERE c.cuit = ? AND c.tipo_cbte = 11 AND c.estado = 'PendienteCAE'
			AND c.id IN (SELECT json_extract(payload_json, '$.comprobante_id') FROM outbox
				WHERE evento = ? AND estado <> 'PROCESADO' AND estado <> 'ERROR' AND proximo_intento <> ?)
		ORDER BY c.id`, cuit, servicio.EventoComprobanteEmisionPedida, db.Fecha(servicio.EmisionDetenida))
	if err != nil {
		return nil, fmt.Errorf("fiscal: leer las facturas por salir: %w", err)
	}
	defer filas.Close()
	var out []servicio.FacturaAtrasada
	for filas.Next() {
		var (
			f       servicio.FacturaAtrasada
			cobrado string
		)
		if err := filas.Scan(&f.VentaID, &f.PagoID, &cobrado, &f.MontoCentavos); err != nil {
			return nil, err
		}
		if f.Cobrado, err = db.LeerFecha(cobrado); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, filas.Err()
}

// Omitidos: eventos de venta o de cobro de cuenta cerrados con omitido_receptor desde la fecha (índice outbox_cierres). Un
// cobro anulado ya no lleva factura (ADR 0126).
func (*Repositorio) Omitidos(ctx context.Context, q db.Ejecutor, desde time.Time) ([]servicio.FilaEvento, error) {
	filas, err := q.QueryContext(ctx, `SELECT id, evento, estado, payload_json, ultimo_error, intentos, created_at FROM outbox
		WHERE estado = 'PROCESADO' AND ultimo_error IS NOT NULL AND evento IN (?, ?) AND ultimo_error = ? AND created_at >= ?
			AND NOT EXISTS (SELECT 1 FROM anulacion_cobro_cc n WHERE n.pago_id = json_extract(outbox.payload_json, '$.pago_id'))
		ORDER BY created_at DESC, id DESC`, servicio.EventoVentaFacturacionPedida, servicio.EventoCobroCCFacturacionPedida,
		dominio.CierreOmitidoReceptor, db.Fecha(desde))
	if err != nil {
		return nil, fmt.Errorf("fiscal: leer los pagos omitidos: %w", err)
	}
	return leerEventos(filas)
}

// TopeDeComprobante: el tope congelado en la venta o el que viajó en el evento del cobro de cuenta o del cobro recibido.
// Los pedidos se buscan con los índices outbox_factura_pago y outbox_factura_cobro (0130); el «+» le saca el tipo a la
// columna para que la comparación sea la misma que la del índice (B-018).
func (*Repositorio) TopeDeComprobante(ctx context.Context, q db.Ejecutor, c dominio.Comprobante) (*int64, error) {
	var tope sql.NullInt64
	var err error
	switch {
	case c.VentaID > 0:
		err = q.QueryRowContext(ctx, `SELECT receptor_tope_centavos FROM venta WHERE id = ?`, c.VentaID).Scan(&tope)
	case c.PagoID > 0:
		err = q.QueryRowContext(ctx, `SELECT json_extract(payload_json, '$.tope_centavos') FROM outbox
			WHERE evento = 'CobroCCFacturacionPedida' AND json_extract(payload_json, '$.pago_id') = ? ORDER BY id DESC LIMIT 1`, c.PagoID).Scan(&tope)
	default:
		// Sin venta ni pago es la factura de un cobro recibido; cualquier otra no tiene fila y queda sin tope conocido.
		err = q.QueryRowContext(ctx, `SELECT json_extract(payload_json, '$.tope_centavos') FROM outbox
			WHERE evento = 'CobroRecibidoFacturacionPedida' AND json_extract(payload_json, '$.cobro_recibido_id') = (SELECT +cobro_recibido_id FROM comprobante_fiscal WHERE id = ?)
			ORDER BY id DESC LIMIT 1`, c.ID).Scan(&tope)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("fiscal: leer el tope del comprobante: %w", err)
	}
	if !tope.Valid {
		return nil, nil
	}
	return &tope.Int64, nil
}

// filaUnica exige que la escritura toque una fila; si no, devuelve el error de dominio del estado que faltó.
func filaUnica(r sql.Result, err error, falta *dominio.Error) error {
	if err != nil {
		if strings.Contains(err.Error(), "supera el saldo") {
			return servicio.ErrNCSuperaSaldo
		}
		return fmt.Errorf("fiscal: guardar comprobante: %w", err)
	}
	if n, _ := r.RowsAffected(); n != 1 {
		return falta
	}
	return nil
}

// VolverAPendiente: RechazadaARCA -> PendienteCAE; con receptor corrige tipo, número y condición IVA.
func (*Repositorio) VolverAPendiente(ctx context.Context, tx db.Ejecutor, id int64, r *dominio.Receptor, ahora time.Time) error {
	if r == nil {
		res, err := tx.ExecContext(ctx, `UPDATE comprobante_fiscal SET estado = 'PendienteCAE', updated_at = ?
			WHERE id = ? AND estado = 'RechazadaARCA'`, db.Fecha(ahora), id)
		return filaUnica(res, err, dominio.ErrNoRechazado)
	}
	res, err := tx.ExecContext(ctx, `UPDATE comprobante_fiscal SET estado = 'PendienteCAE', doc_tipo = ?, doc_nro = ?,
		condicion_iva_receptor = ?, updated_at = ? WHERE id = ? AND estado = 'RechazadaARCA'`,
		r.DocTipo, r.DocNro, r.CondicionIVA, db.Fecha(ahora), id)
	return filaUnica(res, err, dominio.ErrNoRechazado)
}

// NumeroUsado: ya hay un comprobante de la serie con ese número.
func (*Repositorio) NumeroUsado(ctx context.Context, q db.Ejecutor, s dominio.Serie, numero int64) (bool, error) {
	var hay bool
	if err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM comprobante_fiscal WHERE cuit = ? AND punto_venta = ? AND tipo_cbte = ? AND numero = ?)`,
		s.CUIT, s.PuntoVenta, s.Tipo, numero).Scan(&hay); err != nil {
		return false, fmt.Errorf("fiscal: buscar el número en la serie: %w", err)
	}
	return hay, nil
}

// Descartar: RechazadaARCA -> Descartado.
func (*Repositorio) Descartar(ctx context.Context, tx db.Ejecutor, id int64, ahora time.Time) error {
	res, err := tx.ExecContext(ctx, `UPDATE comprobante_fiscal SET estado = 'Descartado', updated_at = ?
		WHERE id = ? AND estado = 'RechazadaARCA'`, db.Fecha(ahora), id)
	return filaUnica(res, err, dominio.ErrNoRechazado)
}

// LiberarNumero: PendienteCAE sin CAE -> RechazadaARCA, sin número ni fecha (ADR 0039).
func (*Repositorio) LiberarNumero(ctx context.Context, tx db.Ejecutor, id int64, ahora time.Time) error {
	res, err := tx.ExecContext(ctx, `UPDATE comprobante_fiscal SET estado = 'RechazadaARCA', numero = NULL, fecha_cbte = NULL,
		updated_at = ? WHERE id = ? AND estado = 'PendienteCAE' AND cae IS NULL`, db.Fecha(ahora), id)
	return filaUnica(res, err, dominio.ErrNoTrabado)
}
