package sqlite

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

var _ servicio.RepoConciliacion = (*Repositorio)(nil)

const digitales = `('TRANSFERENCIA', 'QR', 'TARJETA')`

const colsComprobante = `c.id, COALESCE(c.pago_id, 0), COALESCE(c.venta_id, 0), COALESCE(c.cobro_recibido_id, 0), COALESCE(c.cbte_asociado_id, 0),
	c.cuit, c.estado, COALESCE(printf('%04d-%08d', c.punto_venta, c.numero), ''), COALESCE(c.fecha_cbte, ''), COALESCE(c.cae, ''), c.created_at,
	c.punto_venta, c.tipo_cbte, c.doc_tipo, c.condicion_iva_receptor, c.doc_nro, c.monto_centavos,
	COALESCE(printf('%04d-%08d', a.punto_venta, a.numero), ''), COALESCE(p.medio, '')`

const fromComprobante = ` FROM comprobante_fiscal c LEFT JOIN comprobante_fiscal a ON a.id = c.cbte_asociado_id LEFT JOIN pago p ON p.id = c.pago_id`

// colsComprobantePago y fromComprobantePago: como las de arriba, pero la factura de un cobro recibido vinculado cuenta
// como la de su pago (RN-23.3, RF-89).
var colsComprobantePago = strings.Replace(colsComprobante, "COALESCE(c.pago_id, 0)", "p.id", 1)

const fromComprobantePago = ` FROM comprobante_fiscal c LEFT JOIN comprobante_fiscal a ON a.id = c.cbte_asociado_id
	LEFT JOIN cobro_recibido cr ON cr.id = c.cobro_recibido_id JOIN pago p ON p.id = COALESCE(c.pago_id, cr.pago_id)`

func leerComprobantes(ctx context.Context, q db.Ejecutor, consulta string, args ...any) ([]dominio.ComprobanteConc, error) {
	filas, err := q.QueryContext(ctx, consulta, args...)
	if err != nil {
		return nil, fmt.Errorf("fiscal: conciliación, comprobantes: %w", err)
	}
	defer filas.Close()
	out := []dominio.ComprobanteConc{}
	for filas.Next() {
		var c dominio.ComprobanteConc
		var monto int64
		if err := filas.Scan(&c.ID, &c.PagoID, &c.VentaID, &c.CobroRecibidoID, &c.AsociadoID, &c.CUIT, &c.Estado, &c.Numero, &c.FechaCbte,
			&c.CAE, &c.Creado, &c.PuntoVenta, &c.TipoCbte, &c.DocTipo, &c.Condicion, &c.DocNro, &monto, &c.NumeroAsociado, &c.Medio); err != nil {
			return nil, fmt.Errorf("fiscal: conciliación, leer comprobante: %w", err)
		}
		c.Monto = dinero.Centavos(monto)
		out = append(out, c)
	}
	return out, filas.Err()
}

// esPoint dice si el pago o es una tarjeta cobrada con la terminal Point, en una venta o en una deuda (ADR 0128).
func esPoint(o string) string {
	return `(EXISTS (SELECT 1 FROM intento_cobro i WHERE i.id = ` + o + `.intento_cobro_id AND i.medio = 'POINT')
		OR EXISTS (SELECT 1 FROM intento_cobro_cc icc WHERE icc.pago_id = ` + o + `.id AND icc.medio = 'POINT'))`
}

// cuentaQueCobro: la cuenta donde entró la plata del pago p: la de su cobro recibido, si se unió a uno, o la anotada
// (RN-16, RN-23.5). Una devolución lleva la cuenta anotada en el pago de su venta, así que sigue al cobro de ese pago.
const cuentaQueCobro = `COALESCE(
	(SELECT r.cuenta_cobro_id FROM cobro_recibido r WHERE r.pago_id = p.id),
	(SELECT r.cuenta_cobro_id FROM devolucion d JOIN pago o ON o.venta_id = d.venta_id AND o.medio = p.medio
		AND o.cuenta_cobro_id = p.cuenta_cobro_id AND o.estado = 'APROBADO' JOIN cobro_recibido r ON r.pago_id = o.id
		WHERE d.id = p.devolucion_id ORDER BY o.id LIMIT 1),
	p.cuenta_cobro_id)`

// DatosConciliacion lee, solo de la base local, lo que RF-89 cruza para el mes (hora de Argentina). No escribe nada.
func (*Repositorio) DatosConciliacion(ctx context.Context, q db.Ejecutor, mes dominio.Mes) (dominio.EntradaConciliacion, error) {
	e := dominio.EntradaConciliacion{Mes: mes}
	desde, hasta := mes.InstantesUTC()
	dDesde, dHasta := mes.Dias()

	filas, err := q.QueryContext(ctx, `SELECT p.id, COALESCE(p.venta_id, 0), COALESCE(p.movimiento_cc_id, 0), COALESCE(p.devolucion_id, 0), p.medio,
			COALESCE(cc.cuit, ''), COALESCE(cc.nombre, ''), p.created_at, p.monto_centavos,
			COALESCE((SELECT g.monto_centavos FROM cobro_cc_facturable g WHERE g.pago_id = p.id), 0),
			`+esPoint("p")+` OR EXISTS (SELECT 1 FROM devolucion d JOIN pago o ON o.venta_id = d.venta_id AND o.medio = 'TARJETA'
				AND o.cuenta_cobro_id IS p.cuenta_cobro_id WHERE d.id = p.devolucion_id AND p.medio = 'TARJETA' AND `+esPoint("o")+`),
			EXISTS (SELECT 1 FROM anulacion_cobro_cc n WHERE n.pago_id = p.id),
			COALESCE((SELECT v.estado <> 'Confirmada' FROM venta v WHERE v.id = p.venta_id), 0)
		FROM pago p LEFT JOIN cuenta_cobro cc ON cc.id = `+cuentaQueCobro+`
		WHERE p.medio IN `+digitales+` AND p.estado = 'APROBADO' AND p.created_at >= ?1 AND p.created_at < ?2 ORDER BY p.id`, desde, hasta)
	if err != nil {
		return e, fmt.Errorf("fiscal: conciliación, pagos: %w", err)
	}
	for filas.Next() {
		var p dominio.PagoConc
		var m, f int64
		if err := filas.Scan(&p.ID, &p.VentaID, &p.MovimientoCCID, &p.DevolucionID, &p.Medio, &p.CUIT, &p.Cuenta, &p.Fecha, &m, &f, &p.Point, &p.Anulado, &p.VentaConDevolucion); err != nil {
			filas.Close()
			return e, fmt.Errorf("fiscal: conciliación, leer pago: %w", err)
		}
		p.Monto, p.FacturableCC = dinero.Centavos(m), dinero.Centavos(f)
		e.Pagos = append(e.Pagos, p)
	}
	if err := filas.Err(); err != nil {
		filas.Close()
		return e, err
	}
	filas.Close()

	if e.CobrosAnulados, err = leerCobrosAnulados(ctx, q, desde, hasta); err != nil {
		return e, err
	}

	if e.ComprobantesDePagos, err = leerComprobantes(ctx, q, `SELECT `+colsComprobantePago+fromComprobantePago+`
		WHERE c.tipo_cbte = 11 AND p.medio IN `+digitales+` AND p.estado = 'APROBADO' AND p.created_at >= ?1 AND p.created_at < ?2 ORDER BY c.id`, desde, hasta); err != nil {
		return e, err
	}

	filas, err = q.QueryContext(ctx, `SELECT r.id, COALESCE(r.pago_id, 0), cc.cuit, cc.nombre, r.estado, r.fecha_pago, r.monto_centavos,
			CASE r.tipo WHEN 'OTRO_INGRESO' THEN 'OTRO' ELSE 'TRANSFERENCIA' END, COALESCE(r.nombre_pagador, '')
		FROM cobro_recibido r JOIN cuenta_cobro cc ON cc.id = r.cuenta_cobro_id
		WHERE r.fecha_pago >= ?1 AND r.fecha_pago < ?2 ORDER BY r.id`, desde, hasta)
	if err != nil {
		return e, fmt.Errorf("fiscal: conciliación, cobros recibidos: %w", err)
	}
	for filas.Next() {
		var c dominio.CobroConc
		var m int64
		if err := filas.Scan(&c.ID, &c.PagoID, &c.CUIT, &c.Cuenta, &c.Estado, &c.Fecha, &m, &c.Medio, &c.NombrePagador); err != nil {
			filas.Close()
			return e, fmt.Errorf("fiscal: conciliación, leer cobro: %w", err)
		}
		c.Monto = dinero.Centavos(m)
		e.Cobros = append(e.Cobros, c)
	}
	if err := filas.Err(); err != nil {
		filas.Close()
		return e, err
	}
	filas.Close()

	if e.ComprobantesDeCobros, err = leerComprobantes(ctx, q, `SELECT `+colsComprobante+fromComprobante+`
		WHERE c.tipo_cbte = 11 AND c.cobro_recibido_id IN (SELECT id FROM cobro_recibido WHERE fecha_pago >= ?1 AND fecha_pago < ?2) ORDER BY c.id`, desde, hasta); err != nil {
		return e, err
	}
	if e.ConCAE, err = leerComprobantes(ctx, q, `SELECT `+colsComprobante+fromComprobante+`
		WHERE c.cae IS NOT NULL AND c.fecha_cbte >= ?1 AND c.fecha_cbte < ?2 ORDER BY c.cuit, c.fecha_cbte, c.id`, dDesde, dHasta); err != nil {
		return e, err
	}

	if e.FacturadoMedios, err = leerFacturadoMedios(ctx, q, dDesde, dHasta); err != nil {
		return e, err
	}

	filas, err = q.QueryContext(ctx, `SELECT d.id, COALESCE(d.venta_id, 0), d.fecha_hora, d.monto_centavos,
			COALESCE((SELECT -SUM(p.monto_centavos) FROM pago p WHERE p.devolucion_id = d.id AND p.medio IN `+digitales+` AND p.estado = 'APROBADO'), 0),
			(SELECT count(*) FROM devolucion_nc n WHERE n.devolucion_id = d.id)
		FROM devolucion d WHERE d.fecha_hora >= ?1 AND d.fecha_hora < ?2 ORDER BY d.id`, desde, hasta)
	if err != nil {
		return e, fmt.Errorf("fiscal: conciliación, devoluciones: %w", err)
	}
	indice := map[int64]int{}
	for filas.Next() {
		var d dominio.DevolucionConc
		var m, dig int64
		if err := filas.Scan(&d.ID, &d.VentaID, &d.Fecha, &m, &dig, &d.NotasDeCredito); err != nil {
			filas.Close()
			return e, fmt.Errorf("fiscal: conciliación, leer devolución: %w", err)
		}
		d.Monto, d.DigitalDevuelto = dinero.Centavos(m), dinero.Centavos(dig)
		indice[d.ID] = len(e.Devoluciones)
		e.Devoluciones = append(e.Devoluciones, d)
	}
	if err := filas.Err(); err != nil {
		filas.Close()
		return e, err
	}
	filas.Close()
	if err := leerTramos(ctx, q, desde, hasta, e.Devoluciones, indice); err != nil {
		return e, err
	}
	if err := leerNCsDeDevoluciones(ctx, q, desde, hasta, e.Devoluciones, indice); err != nil {
		return e, err
	}
	if e.NCSinCAE, err = leerNCSinCAE(ctx, q, desde, hasta); err != nil {
		return e, err
	}
	if e.NumerosVenta, err = leerNumerosVenta(ctx, q, e); err != nil {
		return e, err
	}

	filas, err = q.QueryContext(ctx, `SELECT cc.id, cc.cuit, cc.nombre, COALESCE(k.ultima_consulta_en, ''), COALESCE(k.estado_consulta, '')
		FROM cuenta_cobro cc LEFT JOIN cobro_recibido_consulta k ON k.cuenta_cobro_id = cc.id
		WHERE cc.activo = 1 AND cc.ver_cobros = 1 ORDER BY cc.cuit, cc.id`)
	if err != nil {
		return e, fmt.Errorf("fiscal: conciliación, consultas: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var c dominio.ConsultaCuenta
		if err := filas.Scan(&c.CuentaID, &c.CUIT, &c.Nombre, &c.Ultima, &c.EstadoConsulta); err != nil {
			return e, fmt.Errorf("fiscal: conciliación, leer consulta: %w", err)
		}
		e.Consultas = append(e.Consultas, c)
	}
	return e, filas.Err()
}

// leerCobrosAnulados trae los cobros de cuenta digitales anulados en el mes, sean de este mes o de otro (RF-89). PlataEntro:
// Mercado Pago había confirmado esa plata (id externo o cobro recibido unido).
func leerCobrosAnulados(ctx context.Context, q db.Ejecutor, desde, hasta string) ([]dominio.CobroAnuladoConc, error) {
	filas, err := q.QueryContext(ctx, `SELECT n.id, p.id, COALESCE(m.cliente_id, 0), COALESCE(k.nombre, ''), p.medio, COALESCE(cc.cuit, ''), COALESCE(cc.nombre, ''),
			p.created_at, n.created_at, n.monto_centavos, `+esPoint("p")+`,
			p.id_externo IS NOT NULL OR EXISTS (SELECT 1 FROM cobro_recibido r WHERE r.pago_id = p.id)
		FROM anulacion_cobro_cc n JOIN pago p ON p.id = n.pago_id LEFT JOIN cuenta_cobro cc ON cc.id = `+cuentaQueCobro+`
		LEFT JOIN movimiento_cc m ON m.id = p.movimiento_cc_id LEFT JOIN cliente k ON k.id = m.cliente_id
		WHERE p.medio IN `+digitales+` AND n.created_at >= ?1 AND n.created_at < ?2 ORDER BY n.id`, desde, hasta)
	if err != nil {
		return nil, fmt.Errorf("fiscal: conciliación, cobros anulados: %w", err)
	}
	defer filas.Close()
	var out []dominio.CobroAnuladoConc
	for filas.Next() {
		var c dominio.CobroAnuladoConc
		var m int64
		if err := filas.Scan(&c.AnulacionID, &c.PagoID, &c.ClienteID, &c.Cliente, &c.Medio, &c.CUIT, &c.Cuenta, &c.Fecha, &c.AnuladoEn, &m, &c.Point, &c.PlataEntro); err != nil {
			return nil, fmt.Errorf("fiscal: conciliación, leer cobro anulado: %w", err)
		}
		c.Monto = dinero.Centavos(m)
		out = append(out, c)
	}
	return out, filas.Err()
}

// leerFacturadoMedios reparte por CUIT y medio lo facturado del mes (mismos comprobantes que los totales por
// CUIT: con CAE y fecha_cbte en el mes). Una NC resta del medio de su factura. Las «C» de efectivo o fiado no van.
func leerFacturadoMedios(ctx context.Context, q db.Ejecutor, desde, hasta string) ([]dominio.TotalMedio, error) {
	filas, err := q.QueryContext(ctx, `SELECT cuit, medio, SUM(monto) FROM (
			SELECT c.cuit,
				CASE WHEN p.medio = 'TARJETA' THEN CASE WHEN `+esPoint("p")+` THEN 'TARJETA_POINT' ELSE 'TARJETA_MANUAL' END
					WHEN p.medio IN `+digitales+` THEN p.medio
					WHEN r.tipo = 'OTRO_INGRESO' THEN 'OTRO'
					WHEN r.id IS NOT NULL THEN 'TRANSFERENCIA' END AS medio,
				CASE WHEN c.tipo_cbte = 13 THEN -c.monto_centavos ELSE c.monto_centavos END AS monto
			FROM comprobante_fiscal c
			JOIN comprobante_fiscal f ON f.id = COALESCE(c.cbte_asociado_id, c.id)
			LEFT JOIN cobro_recibido r ON r.id = f.cobro_recibido_id
			LEFT JOIN pago p ON p.id = COALESCE(f.pago_id, r.pago_id)
			WHERE c.cae IS NOT NULL AND c.fecha_cbte >= ?1 AND c.fecha_cbte < ?2)
		WHERE medio IS NOT NULL GROUP BY cuit, medio`, desde, hasta)
	if err != nil {
		return nil, fmt.Errorf("fiscal: conciliación, facturado por medio: %w", err)
	}
	defer filas.Close()
	var out []dominio.TotalMedio
	for filas.Next() {
		var t dominio.TotalMedio
		var m int64
		if err := filas.Scan(&t.CUIT, &t.Medio, &m); err != nil {
			return nil, fmt.Errorf("fiscal: conciliación, leer facturado por medio: %w", err)
		}
		t.Facturado = dinero.Centavos(m)
		out = append(out, t)
	}
	return out, filas.Err()
}

// facturaDelPago es la condición «el comprobante c es la Factura C con CAE del pago o»: la de la venta (c.pago_id) o la
// de un cobro recibido vinculado a ese pago (cobro_recibido.pago_id), como en LeerNC.
const facturaDelPago = `c.tipo_cbte = 11 AND c.cae IS NOT NULL
	AND (c.pago_id = o.id OR c.cobro_recibido_id IN (SELECT r.id FROM cobro_recibido r WHERE r.pago_id = o.id))`

// leerTramos completa, por cada devolución del mes, lo devuelto de cada medio digital y lo juzga contra las facturas
// de los pagos aprobados de ese medio en la venta y contra sus NC (devolucion_nc.comprobante_id), H15 de PC-5. El pago
// negativo dice su cuenta pero no su pago de origen (ADR 0084), así que con dos pagos del
// mismo medio en cuentas de CUIT distintos el tramo sale bajo el menor CUIT.
func leerTramos(ctx context.Context, q db.Ejecutor, desde, hasta string, devs []dominio.DevolucionConc, indice map[int64]int) error {
	filas, err := q.QueryContext(ctx, `SELECT d.id, p.medio, -SUM(p.monto_centavos),
			COALESCE((SELECT min(c.cuit) FROM pago o JOIN comprobante_fiscal c ON `+facturaDelPago+`
				WHERE o.venta_id = d.venta_id AND o.medio = p.medio AND o.estado = 'APROBADO'), ''),
			COALESCE((SELECT SUM(o.monto_centavos) FROM pago o WHERE o.venta_id = d.venta_id AND o.medio = p.medio AND o.estado = 'APROBADO'
				AND NOT EXISTS (SELECT 1 FROM comprobante_fiscal c WHERE `+facturaDelPago+`)), 0),
			EXISTS (SELECT 1 FROM devolucion_nc n JOIN pago o ON o.venta_id = d.venta_id AND o.medio = p.medio AND o.estado = 'APROBADO'
				JOIN comprobante_fiscal c ON c.id = n.comprobante_id AND (c.pago_id = o.id OR c.cobro_recibido_id IN (SELECT r.id FROM cobro_recibido r WHERE r.pago_id = o.id))
				WHERE n.devolucion_id = d.id)
			OR EXISTS (SELECT 1 FROM nota_credito_venta s JOIN comprobante_fiscal n ON n.id = s.nota_credito_id AND n.estado <> 'RechazadaARCA'
				JOIN comprobante_fiscal c ON c.id = s.comprobante_id JOIN pago o ON o.venta_id = d.venta_id AND o.medio = p.medio AND o.estado = 'APROBADO'
					AND (c.pago_id = o.id OR c.cobro_recibido_id IN (SELECT r.id FROM cobro_recibido r WHERE r.pago_id = o.id))
				WHERE s.venta_id = d.venta_id
					-- La nota de una factura que después se rehízo no es la de la nueva (ADR 0124).
					AND NOT EXISTS (SELECT 1 FROM comprobante_fiscal h WHERE h.pago_id = o.id AND h.tipo_cbte = 11 AND h.id > c.id AND h.estado <> 'Descartado'))
		FROM devolucion d JOIN pago p ON p.devolucion_id = d.id
		WHERE d.venta_id IS NOT NULL AND p.medio IN `+digitales+` AND p.estado = 'APROBADO' AND d.fecha_hora >= ?1 AND d.fecha_hora < ?2
		GROUP BY d.id, p.medio ORDER BY d.id, p.medio`, desde, hasta)
	if err != nil {
		return fmt.Errorf("fiscal: conciliación, tramos de devoluciones: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var id, dev, sinFactura int64 // sinFactura: lo cobrado del medio en pagos sin factura con CAE
		var t dominio.TramoDevolucion
		if err := filas.Scan(&id, &t.Medio, &dev, &t.CUIT, &sinFactura, &t.ConNC); err != nil {
			return fmt.Errorf("fiscal: conciliación, leer tramo: %w", err)
		}
		i, ok := indice[id]
		if !ok {
			continue
		}
		// Lo devuelto salió de un pago facturado si supera lo que se cobró del medio sin factura: hasta ese monto, la
		// devolución sin NC es legítima (`sin_nota_credito`; si pasa, la API responde 409 corresponde_nota_credito).
		t.Devuelto, t.Facturado = dinero.Centavos(dev), t.CUIT != "" && dev > sinFactura
		d := &devs[i]
		d.Tramos = append(d.Tramos, t)
		if t.Facturado {
			d.Facturada = true
		}
		if t.CUIT != "" && (d.CUIT == "" || t.CUIT < d.CUIT) {
			d.CUIT = t.CUIT
		}
	}
	return filas.Err()
}

// leerNCSinCAE trae las NC nacidas en el mes que siguen sin CAE (PendienteCAE o RechazadaARCA), con su devolución, para
// que la conciliación las reporte como inconsistencia de su CUIT (H16 de PC-5).
func leerNCSinCAE(ctx context.Context, q db.Ejecutor, desde, hasta string) ([]dominio.NCConc, error) {
	cs, err := leerComprobantes(ctx, q, `SELECT `+colsComprobante+fromComprobante+`
		WHERE c.tipo_cbte = 13 AND c.estado IN ('PendienteCAE', 'RechazadaARCA') AND c.created_at >= ?1 AND c.created_at < ?2 ORDER BY c.id`, desde, hasta)
	if err != nil || len(cs) == 0 {
		return nil, err
	}
	filas, err := q.QueryContext(ctx, `SELECT n.nota_credito_id, n.devolucion_id FROM devolucion_nc n JOIN comprobante_fiscal c ON c.id = n.nota_credito_id
		WHERE c.tipo_cbte = 13 AND c.estado IN ('PendienteCAE', 'RechazadaARCA') AND c.created_at >= ?1 AND c.created_at < ?2`, desde, hasta)
	if err != nil {
		return nil, fmt.Errorf("fiscal: conciliación, devoluciones de NC: %w", err)
	}
	defer filas.Close()
	dev := map[int64]int64{}
	for filas.Next() {
		var nc, d int64
		if err := filas.Scan(&nc, &d); err != nil {
			return nil, fmt.Errorf("fiscal: conciliación, leer devolución de NC: %w", err)
		}
		dev[nc] = d
	}
	if err := filas.Err(); err != nil {
		return nil, err
	}
	out := make([]dominio.NCConc, 0, len(cs))
	for _, c := range cs {
		out = append(out, dominio.NCConc{ComprobanteConc: c, DevolucionID: dev[c.ID]})
	}
	return out, nil
}

// leerNCsDeDevoluciones completa las NC (con su estado y alta) de las devoluciones del mes, para el estado de la NC.
func leerNCsDeDevoluciones(ctx context.Context, q db.Ejecutor, desde, hasta string, devs []dominio.DevolucionConc, indice map[int64]int) error {
	filas, err := q.QueryContext(ctx, `SELECT n.devolucion_id, c.estado, COALESCE(c.cae, ''), c.created_at, c.id
		FROM devolucion_nc n JOIN comprobante_fiscal c ON c.id = n.nota_credito_id JOIN devolucion d ON d.id = n.devolucion_id
		WHERE d.fecha_hora >= ?1 AND d.fecha_hora < ?2 ORDER BY n.devolucion_id, c.id`, desde, hasta)
	if err != nil {
		return fmt.Errorf("fiscal: conciliación, NC de devoluciones: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var dev int64
		c := dominio.ComprobanteConc{TipoCbte: 13}
		if err := filas.Scan(&dev, &c.Estado, &c.CAE, &c.Creado, &c.ID); err != nil {
			return fmt.Errorf("fiscal: conciliación, leer NC de devolución: %w", err)
		}
		if i, ok := indice[dev]; ok {
			devs[i].NCs = append(devs[i].NCs, c)
		}
	}
	return filas.Err()
}

// leerNumerosVenta trae el numero_ticket de las ventas que nombran los pagos, las devoluciones y las NC del mes.
func leerNumerosVenta(ctx context.Context, q db.Ejecutor, e dominio.EntradaConciliacion) (map[int64]int64, error) {
	ids := map[int64]bool{}
	for _, p := range e.Pagos {
		ids[p.VentaID] = true
	}
	for _, d := range e.Devoluciones {
		ids[d.VentaID] = true
	}
	for _, n := range e.NCSinCAE {
		ids[n.VentaID] = true
	}
	lista := make([]int64, 0, len(ids))
	for id := range ids {
		if id != 0 {
			lista = append(lista, id)
		}
	}
	out := map[int64]int64{}
	if len(lista) == 0 {
		return out, nil
	}
	js, err := json.Marshal(lista)
	if err != nil {
		return nil, err
	}
	filas, err := q.QueryContext(ctx, `SELECT id, numero_ticket FROM venta WHERE id IN (SELECT value FROM json_each(?1))`, string(js))
	if err != nil {
		return nil, fmt.Errorf("fiscal: conciliación, números de venta: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var id, n int64
		if err := filas.Scan(&id, &n); err != nil {
			return nil, fmt.Errorf("fiscal: conciliación, leer número de venta: %w", err)
		}
		out[id] = n
	}
	return out, filas.Err()
}
