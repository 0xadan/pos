package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// LeerVentaPorID devuelve cualquier venta por ID con sus ítems activos, o nil si no existe.
func (r *Repositorio) LeerVentaPorID(ctx context.Context, q db.Ejecutor, ventaID int64) (*dominio.Venta, error) {
	return r.leerVenta(ctx, q,
		`SELECT `+columnasVenta+` FROM venta WHERE id = ?`,
		ventaID)
}

// ListarVentas devuelve ventas confirmadas, parcialmente devueltas o anuladas
// ordenadas por fecha_hora DESC, id DESC, opcionalmente filtradas por numero_ticket.
func (r *Repositorio) ListarVentas(ctx context.Context, q db.Ejecutor, numeroTicket *int64, limite int) ([]servicio.VentaResumen, error) {
	return r.ListarVentasEntre(ctx, q, servicio.FiltroVentas{NumeroTicket: numeroTicket, Limite: limite})
}

// eventoEmisionComprobante es fiscal/servicio.EventoComprobanteEmisionPedida
// (pos no importa fiscal; solo se lee el outbox).
const eventoEmisionComprobante = "ComprobanteEmisionPedida"

// ListarVentasEntre lista según el filtro, con los medios de cada venta (en la
// misma consulta, por el índice pago_venta) y el conteo fiscal de la página en
// una segunda consulta (T-DIS-04). Sin una consulta por venta.
func (r *Repositorio) ListarVentasEntre(ctx context.Context, q db.Ejecutor, f servicio.FiltroVentas) ([]servicio.VentaResumen, error) {
	limite := f.Limite
	if limite <= 0 {
		limite = 50
	}
	query := `SELECT
		v.id, v.numero_ticket, v.turno_id, v.dispositivo_id, v.cliente_id, c.nombre,
		v.fecha_hora, v.total_final_centavos,
		COALESCE((SELECT SUM(d.monto_centavos) FROM devolucion d WHERE d.venta_id = v.id), 0),
		v.estado,
		COALESCE((SELECT group_concat(DISTINCT p.medio) FROM pago p WHERE p.venta_id = v.id AND p.estado = 'APROBADO' AND p.monto_centavos > 0), '')
		FROM venta v
		LEFT JOIN cliente c ON c.id = v.cliente_id
		WHERE v.estado IN ('Confirmada', 'DevueltaParcial', 'Anulada')`
	var args []any
	if f.Desde != nil {
		query += ` AND v.fecha_hora >= ?`
		args = append(args, db.Fecha(*f.Desde))
	}
	if f.Hasta != nil {
		query += ` AND v.fecha_hora < ?`
		args = append(args, db.Fecha(*f.Hasta))
	}
	if f.NumeroTicket != nil {
		query += ` AND v.numero_ticket = ?`
		args = append(args, *f.NumeroTicket)
	}
	if f.TotalCentavos != nil {
		query += ` AND v.total_final_centavos = ?`
		args = append(args, int64(*f.TotalCentavos))
	}
	if f.Medio != "" {
		// El mismo criterio que la columna «medios»: pagos aprobados de la venta.
		query += ` AND EXISTS (SELECT 1 FROM pago p WHERE p.venta_id = v.id AND p.estado = 'APROBADO' AND p.monto_centavos > 0 AND p.medio = ?)`
		args = append(args, string(f.Medio))
	}
	if f.ClienteID != nil {
		query += ` AND v.cliente_id = ?`
		args = append(args, *f.ClienteID)
	}
	query += ` ORDER BY v.fecha_hora DESC, v.id DESC LIMIT ?`
	args = append(args, limite)

	filas, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listar ventas: %w", err)
	}
	defer filas.Close()

	out := []servicio.VentaResumen{}
	for filas.Next() {
		var (
			vr         servicio.VentaResumen
			cliID      sql.NullInt64
			cliNombre  sql.NullString
			fechaHora  string
			totalFinal int64
			devuelto   int64
			estado     string
			medios     string
		)
		if err := filas.Scan(&vr.ID, &vr.NumeroTicket, &vr.TurnoID, &vr.DispositivoID,
			&cliID, &cliNombre, &fechaHora, &totalFinal, &devuelto, &estado, &medios); err != nil {
			return nil, fmt.Errorf("leer resumen de venta: %w", err)
		}
		vr.ClienteID = enteroNulo(cliID)
		vr.ClienteNombre = textoNulo(cliNombre)
		var err error
		if vr.FechaHora, err = db.LeerFecha(fechaHora); err != nil {
			return nil, fmt.Errorf("venta %d fecha_hora: %w", vr.ID, err)
		}
		vr.TotalFinalCentavos = dinero.Centavos(totalFinal)
		vr.DevueltoCentavos = dinero.Centavos(devuelto)
		rem := vr.TotalFinalCentavos - vr.DevueltoCentavos
		if rem < 0 {
			rem = 0
		}
		vr.RemanenteCentavos = rem
		vr.Estado = dominio.EstadoVenta(estado)
		vr.Medios = []dominio.MedioPago{}
		if medios != "" {
			for _, m := range strings.Split(medios, ",") {
				vr.Medios = append(vr.Medios, dominio.MedioPago(m))
			}
		}
		out = append(out, vr)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("listar ventas: %w", err)
	}
	if err := filas.Close(); err != nil {
		return nil, fmt.Errorf("listar ventas: %w", err)
	}
	if err := conteoFiscal(ctx, q, out); err != nil {
		return nil, err
	}
	return out, nil
}

// cierreOmitidoReceptor es fiscal/dominio.CierreOmitidoReceptor: el VentaFacturacionPedida dejó algún pago sin
// factura a propósito (pos no importa fiscal; solo se lee el outbox).
const cierreOmitidoReceptor = "omitido_receptor"

// conReintento: el evento abierto ya tuvo un intento fallido (el outbox suma +1 al tomarlo, así que un EN_PROCESO
// con 1 es el primer intento en curso).
const conReintento = `((o.estado = 'EN_PROCESO' AND o.intentos > 1) OR (o.estado = 'PENDIENTE' AND o.intentos > 0))`

// conteoFiscal completa VentaResumen.Fiscal de toda la página en una sola
// consulta: una fila por comprobante (facturas y NC, no descartados; también
// los de un cobro recibido unido a un pago de la venta, ADR 0047) con su
// emisión resumida por EXISTS (varios eventos no cuentan de más), una por
// VentaFacturacionPedida abierto (índice outbox_abiertos) y una por pedido
// cerrado con omitido_receptor (índice outbox_cierres).
func conteoFiscal(ctx context.Context, q db.Ejecutor, ventas []servicio.VentaResumen) error {
	if len(ventas) == 0 {
		return nil
	}
	porID := make(map[int64]*servicio.VentaResumen, len(ventas))
	ids := make([]any, 0, len(ventas))
	for i := range ventas {
		porID[ventas[i].ID] = &ventas[i]
		ids = append(ids, ventas[i].ID)
	}
	lista := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := slices.Concat(ids, ids, []any{eventoEmisionComprobante, eventoEmisionComprobante})
	args = append(args, servicio.EventoVentaFacturacionPedida)
	args = append(args, ids...)
	args = append(args, servicio.EventoVentaFacturacionPedida, cierreOmitidoReceptor)
	args = append(args, ids...)
	emision := `SELECT 1 FROM outbox o WHERE o.evento = ? AND o.estado <> 'PROCESADO'
			AND json_extract(o.payload_json, '$.comprobante_id') = cf.id`
	filas, err := q.QueryContext(ctx, `
		WITH de_venta (venta_id, comprobante_id) AS (
			SELECT venta_id, id FROM comprobante_fiscal WHERE venta_id IN (`+lista+`)
			UNION
			SELECT p.venta_id, c.id FROM pago p JOIN cobro_recibido cr ON cr.pago_id = p.id
				JOIN comprobante_fiscal c ON c.cobro_recibido_id = cr.id
			WHERE p.venta_id IN (`+lista+`)
		)
		SELECT dv.venta_id, cf.tipo_cbte, cf.estado,
			EXISTS (`+emision+` AND o.estado IN ('PENDIENTE', 'EN_PROCESO')),
			EXISTS (`+emision+` AND `+conReintento+`),
			0
		FROM de_venta dv JOIN comprobante_fiscal cf ON cf.id = dv.comprobante_id
		WHERE cf.tipo_cbte IN (11, 13) AND cf.estado <> 'Descartado'
		UNION ALL
		SELECT json_extract(o.payload_json, '$.venta_id'), 0, 'PEDIDO', 1, `+conReintento+`, o.estado = 'ERROR'
		FROM outbox o
		WHERE o.evento = ? AND o.estado <> 'PROCESADO'
			AND json_extract(o.payload_json, '$.venta_id') IN (`+lista+`)
		UNION ALL
		SELECT json_extract(o.payload_json, '$.venta_id'), 0, 'OMITIDO', 0, 0, 0
		FROM outbox o
		WHERE o.evento = ? AND o.estado = 'PROCESADO' AND o.ultimo_error IS NOT NULL AND o.ultimo_error = ?
			AND json_extract(o.payload_json, '$.venta_id') IN (`+lista+`)`, args...)
	if err != nil {
		return fmt.Errorf("listar ventas: facturación: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var (
			ventaID     int64
			tipo        int64
			estado      string
			abierta     bool
			reintentada bool
			enError     bool
		)
		if err := filas.Scan(&ventaID, &tipo, &estado, &abierta, &reintentada, &enError); err != nil {
			return fmt.Errorf("listar ventas: leer facturación: %w", err)
		}
		v := porID[ventaID]
		if v == nil {
			continue
		}
		c := &v.Fiscal
		switch estado {
		case "PEDIDO": // VentaFacturacionPedida abierto
			c.PedidoAbierto = true
			c.PedidoConError = c.PedidoConError || enError
			c.PedidoReintentando = c.PedidoReintentando || (!enError && reintentada)
		case "OMITIDO":
			c.Omitida = true
		case "PendienteCAE":
			// Mismo criterio que la contingencia (EmisionesAbiertas): sin emisión PENDIENTE o EN_PROCESO, el
			// comprobante quedó trabado (ERROR, o cerrado con conflicto_cae, pv_cambiado o vencido) y no sale solo.
			c.Pendientes++
			switch {
			case !abierta:
				c.ConError++
			case reintentada:
				c.Reintentando++
			}
		case "RechazadaARCA":
			c.Rechazadas++
		case "FacturadaCAE", "ConNCParcial", "AnuladaConNC":
			if tipo == 11 { // una NC con CAE no es una factura más
				c.ConCAE++
			}
		}
	}
	return filas.Err()
}

// ActualizarDevueltoItem actualiza devuelto_milesimas de un ítem de una venta
// Confirmada o DevueltaParcial (debe ejecutarse antes de pasar venta.estado a Anulada).
func (*Repositorio) ActualizarDevueltoItem(ctx context.Context, tx db.Ejecutor, ventaID, itemID int64, devueltoMilesimas dinero.Milesimas) error {
	res, err := tx.ExecContext(ctx, `UPDATE item_venta
		SET devuelto_milesimas = ?
		WHERE id = ? AND venta_id = ?`,
		int64(devueltoMilesimas), itemID, ventaID)
	return exigirUnaFila(res, err, fmt.Sprintf("actualizar devuelto de ítem %d", itemID), dominio.ErrNoExiste)
}

// InsertarDevolucion inserta un registro en devolucion (solo agregado) y devuelve su id.
func (*Repositorio) InsertarDevolucion(ctx context.Context, tx db.Ejecutor, d servicio.Devolucion) (int64, error) {
	res, err := tx.ExecContext(ctx, `INSERT INTO devolucion
		(venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at, clave_solicitud)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		entero(d.VentaID), string(d.Tipo), d.UsuarioID, entero(d.AutorizadoPor),
		d.Motivo, bit(d.Total), int64(d.MontoCentavos), db.Fecha(d.FechaHora), db.Fecha(d.CreatedAt), d.ClaveSolicitud)
	if err != nil {
		return 0, fmt.Errorf("guardar devolución: %w", err)
	}
	return res.LastInsertId()
}

// InsertarDevolucionItems guarda las líneas de una devolución (solo agregado).
func (*Repositorio) InsertarDevolucionItems(ctx context.Context, tx db.Ejecutor, devolucionID int64, items []dominio.ItemADevolver, creado time.Time) error {
	for _, it := range items {
		if _, err := tx.ExecContext(ctx, `INSERT INTO devolucion_item
			(devolucion_id, item_venta_id, cantidad_milesimas, monto_centavos, created_at)
			VALUES (?, ?, ?, ?, ?)`,
			devolucionID, it.ItemID, int64(it.CantidadMilesimas), int64(it.MontoCentavos), db.Fecha(creado)); err != nil {
			return fmt.Errorf("guardar línea de la devolución %d: %w", devolucionID, err)
		}
	}
	return nil
}

// DevueltoPorItem suma lo devuelto de cada renglón en todas las devoluciones de la venta.
func (*Repositorio) DevueltoPorItem(ctx context.Context, q db.Ejecutor, ventaID int64) (map[int64]dinero.Centavos, error) {
	filas, err := q.QueryContext(ctx, `SELECT i.item_venta_id, SUM(i.monto_centavos) FROM devolucion_item i
		JOIN devolucion d ON d.id = i.devolucion_id WHERE d.venta_id = ? GROUP BY i.item_venta_id`, ventaID)
	if err != nil {
		return nil, fmt.Errorf("sumar lo devuelto de la venta %d: %w", ventaID, err)
	}
	defer filas.Close()
	out := map[int64]dinero.Centavos{}
	for filas.Next() {
		var item, monto int64
		if err := filas.Scan(&item, &monto); err != nil {
			return nil, fmt.Errorf("sumar lo devuelto de la venta %d: %w", ventaID, err)
		}
		out[item] = dinero.Centavos(monto)
	}
	return out, filas.Err()
}

// DevolucionPorClave devuelve la devolución con esa clave, sus líneas y lo que salió por cada medio; nil si no hay.
func (*Repositorio) DevolucionPorClave(ctx context.Context, q db.Ejecutor, clave string) (*servicio.DevolucionGuardada, error) {
	var (
		d                 servicio.DevolucionGuardada
		vID, autPor       sql.NullInt64
		fechaHora, creado string
	)
	err := q.QueryRowContext(ctx, `SELECT id, venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at
		FROM devolucion WHERE clave_solicitud = ?`, clave).
		Scan(&d.ID, &vID, &d.Tipo, &d.UsuarioID, &autPor, &d.Motivo, &d.Total, &d.MontoCentavos, &fechaHora, &creado)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("buscar devolución por clave: %w", err)
	}
	d.VentaID, d.AutorizadoPor, d.ClaveSolicitud = enteroNulo(vID), enteroNulo(autPor), &clave
	if d.FechaHora, err = db.LeerFecha(fechaHora); err != nil {
		return nil, fmt.Errorf("devolución %d fecha_hora: %w", d.ID, err)
	}
	if d.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return nil, fmt.Errorf("devolución %d created_at: %w", d.ID, err)
	}
	filas, err := q.QueryContext(ctx, `SELECT item_venta_id, '', cantidad_milesimas FROM devolucion_item WHERE devolucion_id = ?
		UNION ALL SELECT 0, medio, -SUM(monto_centavos) FROM pago WHERE devolucion_id = ? GROUP BY medio`, d.ID, d.ID)
	if err != nil {
		return nil, fmt.Errorf("leer detalle de la devolución %d: %w", d.ID, err)
	}
	defer filas.Close()
	d.Items, d.Medios = map[int64]dinero.Milesimas{}, map[dominio.MedioPago]dinero.Centavos{}
	resto := d.MontoCentavos
	for filas.Next() {
		var (
			item, n int64
			medio   dominio.MedioPago
		)
		if err := filas.Scan(&item, &medio, &n); err != nil {
			return nil, fmt.Errorf("leer detalle de la devolución %d: %w", d.ID, err)
		}
		if item != 0 {
			d.Items[item] += dinero.Milesimas(n)
			continue
		}
		d.Medios[medio] = dinero.Centavos(n)
		resto -= dinero.Centavos(n)
	}
	if resto > 0 {
		d.Medios[dominio.MedioFiado] = resto
	}
	return &d, filas.Err()
}

// ListarDevolucionesDeVenta devuelve las devoluciones de una venta ordenadas por id ASC.
func (*Repositorio) ListarDevolucionesDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) ([]servicio.Devolucion, error) {
	filas, err := q.QueryContext(ctx, `SELECT
		id, venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at
		FROM devolucion
		WHERE venta_id = ?
		ORDER BY id ASC`, ventaID)
	if err != nil {
		return nil, fmt.Errorf("listar devoluciones de venta %d: %w", ventaID, err)
	}
	defer filas.Close()

	out := []servicio.Devolucion{}
	for filas.Next() {
		var (
			d                 servicio.Devolucion
			vID, autPor       sql.NullInt64
			tipo              string
			totalInt, monto   int64
			fechaHora, creado string
		)
		if err := filas.Scan(&d.ID, &vID, &tipo, &d.UsuarioID, &autPor, &d.Motivo, &totalInt, &monto, &fechaHora, &creado); err != nil {
			return nil, fmt.Errorf("leer devolución de venta %d: %w", ventaID, err)
		}
		d.VentaID = enteroNulo(vID)
		d.Tipo = servicio.TipoDevolucion(tipo)
		d.AutorizadoPor = enteroNulo(autPor)
		d.Total = totalInt == 1
		d.MontoCentavos = dinero.Centavos(monto)
		var err error
		if d.FechaHora, err = db.LeerFecha(fechaHora); err != nil {
			return nil, fmt.Errorf("devolución %d fecha_hora: %w", d.ID, err)
		}
		if d.CreatedAt, err = db.LeerFecha(creado); err != nil {
			return nil, fmt.Errorf("devolución %d created_at: %w", d.ID, err)
		}
		out = append(out, d)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("listar devoluciones de venta %d: %w", ventaID, err)
	}
	return out, nil
}
