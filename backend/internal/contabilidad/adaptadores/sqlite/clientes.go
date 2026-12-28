package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

func textoPtr(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func int64Ptr(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}

func centavosPtr(v *dinero.Centavos) any {
	if v == nil {
		return nil
	}
	return int64(*v)
}

func int64Nulo(n sql.NullInt64) *int64 {
	if !n.Valid {
		return nil
	}
	v := n.Int64
	return &v
}

func textoNulo(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	v := s.String
	return &v
}

func esDocRepetido(err error) bool {
	return db.EsUnico(err, "cliente.doc_nro") || db.EsRegla(err, "cliente: doc_nro repetido")
}

type escaner interface {
	Scan(dest ...any) error
}

func escanearClienteConSaldo(s escaner, extra ...any) (dominio.Cliente, error) {
	var (
		c                     dominio.Cliente
		tel, doc              sql.NullString
		limite, saldo, activo int64
		inicial               int64
		creado, actualizado   string
		borrado               sql.NullString
		plazo                 sql.NullInt64
	)
	dest := make([]any, 0, 12+len(extra))
	dest = append(dest, &c.ID, &c.Nombre, &tel, &doc, &limite, &activo, &creado, &actualizado, &borrado, &plazo, &saldo, &inicial)
	dest = append(dest, extra...)
	if err := s.Scan(dest...); err != nil {
		return dominio.Cliente{}, err
	}
	c.Telefono = textoNulo(tel)
	c.DocNro = textoNulo(doc)
	if plazo.Valid {
		p := int(plazo.Int64)
		c.PlazoDias = &p
	}
	c.LimiteCentavos = dinero.Centavos(limite)
	c.SaldoCentavos = dinero.Centavos(saldo)
	c.DeudaInicialCentavos = dinero.Centavos(inicial)
	c.EstadoDeuda = dominio.EvaluarEstadoDeuda(c.SaldoCentavos, c.LimiteCentavos)
	c.Activo = activo == 1
	var err error
	if c.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return dominio.Cliente{}, fmt.Errorf("cliente %d created_at: %w", c.ID, err)
	}
	if c.UpdatedAt, err = db.LeerFecha(actualizado); err != nil {
		return dominio.Cliente{}, fmt.Errorf("cliente %d updated_at: %w", c.ID, err)
	}
	if borrado.Valid {
		t, err := db.LeerFecha(borrado.String)
		if err != nil {
			return dominio.Cliente{}, fmt.Errorf("cliente %d deleted_at: %w", c.ID, err)
		}
		c.DeletedAt = &t
	}
	return c, nil
}

// InsertarCliente inserta un cliente activo y devuelve su id.
func (*Repositorio) InsertarCliente(ctx context.Context, q db.Ejecutor, d dominio.DatosCliente, ahora time.Time) (int64, error) {
	f := db.Fecha(ahora)
	res, err := q.ExecContext(ctx, `INSERT INTO cliente
		(nombre, telefono, doc_nro, limite_centavos, activo, created_at, updated_at, deleted_at, plazo_dias)
		VALUES (?, ?, ?, ?, 1, ?, ?, NULL, ?)`,
		d.Nombre, textoPtr(d.Telefono), textoPtr(d.DocNro), int64(d.LimiteCentavos), f, f, intPtr(d.PlazoDias))
	if err != nil {
		if esDocRepetido(err) {
			return 0, dominio.ErrDocRepetido
		}
		return 0, fmt.Errorf("guardar cliente: %w", err)
	}
	return res.LastInsertId()
}

// ObtenerClientePorID lee un cliente con su saldo actual (SUM(movimiento_cc)).
func (*Repositorio) ObtenerClientePorID(ctx context.Context, q db.Ejecutor, id int64) (dominio.Cliente, error) {
	c, err := escanearClienteConSaldo(q.QueryRowContext(ctx, `SELECT
		c.id, c.nombre, c.telefono, c.doc_nro, c.limite_centavos, c.activo, c.created_at, c.updated_at, c.deleted_at, c.plazo_dias,
		COALESCE((SELECT SUM(m.monto_centavos) FROM movimiento_cc m WHERE m.cliente_id = c.id), 0), `+deudaInicialVigente+`
		FROM cliente c
		WHERE c.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.Cliente{}, dominio.ErrClienteNoExiste
	}
	if err != nil {
		return dominio.Cliente{}, fmt.Errorf("leer cliente %d: %w", id, err)
	}
	return c, nil
}

// SaldoHastaVenta devuelve el saldo del cliente sumando sus movimientos hasta
// el CARGO de esa venta, inclusive (11.1: lo que imprime el ticket del fiado y
// lo que repite una reimpresión). movimiento_cc es de solo agregado, así que
// el orden por id es el orden en que pasaron. Sin CARGO de esa venta para ese
// cliente devuelve false.
func (*Repositorio) SaldoHastaVenta(ctx context.Context, q db.Ejecutor, clienteID, ventaID int64) (dinero.Centavos, bool, error) {
	var cargo int64
	err := q.QueryRowContext(ctx, `SELECT id FROM movimiento_cc
		WHERE cliente_id = ? AND venta_id = ? AND tipo = 'CARGO' ORDER BY id LIMIT 1`, clienteID, ventaID).Scan(&cargo)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("buscar cargo de la venta %d: %w", ventaID, err)
	}
	var saldo int64
	if err := q.QueryRowContext(ctx, `SELECT COALESCE(SUM(monto_centavos), 0) FROM movimiento_cc
		WHERE cliente_id = ? AND id <= ?`, clienteID, cargo).Scan(&saldo); err != nil {
		return 0, false, fmt.Errorf("saldo hasta la venta %d: %w", ventaID, err)
	}
	return dinero.Centavos(saldo), true, nil
}

func coincideCliente(c dominio.Cliente, palabras []string) bool {
	normNombre := dominio.NormalizarBusquedaCliente(c.Nombre)
	var normDoc, normTel string
	if c.DocNro != nil {
		normDoc = dominio.NormalizarBusquedaCliente(*c.DocNro)
	}
	if c.Telefono != nil {
		normTel = dominio.NormalizarBusquedaCliente(*c.Telefono)
	}
	for _, p := range palabras {
		if !strings.Contains(normNombre, p) && !strings.Contains(normDoc, p) && !strings.Contains(normTel, p) {
			return false
		}
	}
	return true
}

// ListarClientes devuelve clientes ordenados alfabéticamente, con filtro
// normalizado sin mayúsculas ni tildes sobre nombre, DNI/CUIT y teléfono.
func (*Repositorio) ListarClientes(ctx context.Context, q db.Ejecutor, incluirBajas bool, texto string) ([]dominio.Cliente, error) {
	query := `SELECT
		c.id, c.nombre, c.telefono, c.doc_nro, c.limite_centavos, c.activo, c.created_at, c.updated_at, c.deleted_at, c.plazo_dias,
		COALESCE((SELECT SUM(m.monto_centavos) FROM movimiento_cc m WHERE m.cliente_id = c.id), 0), ` + deudaInicialVigente + `
		FROM cliente c`
	if !incluirBajas {
		query += ` WHERE c.activo = 1`
	}
	query += ` ORDER BY c.nombre COLLATE NOCASE, c.id`

	filas, err := q.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("listar clientes: %w", err)
	}
	defer filas.Close()

	norm := dominio.NormalizarBusquedaCliente(texto)
	palabras := strings.Fields(norm)

	out := []dominio.Cliente{}
	for filas.Next() {
		c, err := escanearClienteConSaldo(filas)
		if err != nil {
			return nil, fmt.Errorf("leer cliente: %w", err)
		}
		if len(palabras) == 0 || coincideCliente(c, palabras) {
			out = append(out, c)
		}
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("listar clientes: %w", err)
	}
	return out, nil
}

func estadoActivoCliente(ctx context.Context, q db.Ejecutor, id int64) (bool, error) {
	var activo int64
	err := q.QueryRowContext(ctx, `SELECT activo FROM cliente WHERE id = ?`, id).Scan(&activo)
	if errors.Is(err, sql.ErrNoRows) {
		return false, dominio.ErrClienteNoExiste
	}
	if err != nil {
		return false, fmt.Errorf("consultar estado de cliente %d: %w", id, err)
	}
	return activo == 1, nil
}

// ActualizarCliente actualiza un cliente activo validando unicidad de doc_nro.
func (*Repositorio) ActualizarCliente(ctx context.Context, q db.Ejecutor, id int64, d dominio.DatosCliente, ahora time.Time) error {
	activo, err := estadoActivoCliente(ctx, q, id)
	if err != nil {
		return err
	}
	if !activo {
		return dominio.ErrClienteInactivo
	}
	cambiar := 0
	if d.CambiarPlazo {
		cambiar = 1
	}
	res, err := q.ExecContext(ctx, `UPDATE cliente
		SET nombre = ?, telefono = ?, doc_nro = ?, limite_centavos = ?, updated_at = ?,
		    plazo_dias = CASE WHEN ? = 1 THEN ? ELSE plazo_dias END
		WHERE id = ? AND activo = 1`,
		d.Nombre, textoPtr(d.Telefono), textoPtr(d.DocNro), int64(d.LimiteCentavos), db.Fecha(ahora), cambiar, intPtr(d.PlazoDias), id)
	if err != nil {
		if esDocRepetido(err) {
			return dominio.ErrDocRepetido
		}
		return fmt.Errorf("actualizar cliente %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("actualizar cliente %d: %w", id, err)
	}
	if n != 1 {
		return dominio.ErrClienteInactivo
	}
	return nil
}

// DarDeBajaCliente realiza la baja lógica si el cliente está activo y con saldo 0.
func (*Repositorio) DarDeBajaCliente(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error {
	activo, err := estadoActivoCliente(ctx, q, id)
	if err != nil {
		return err
	}
	if !activo {
		return dominio.ErrClienteInactivo
	}
	f := db.Fecha(ahora)
	res, err := q.ExecContext(ctx, `UPDATE cliente
		SET activo = 0, deleted_at = ?, updated_at = ?
		WHERE id = ? AND activo = 1`, f, f, id)
	if err != nil {
		if db.EsRegla(err, "saldo distinto de cero") {
			return dominio.ErrClienteConSaldo
		}
		return fmt.Errorf("dar de baja cliente %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("dar de baja cliente %d: %w", id, err)
	}
	if n != 1 {
		return dominio.ErrClienteInactivo
	}
	return nil
}

// ReactivarCliente reactiva un cliente dado de baja.
func (*Repositorio) ReactivarCliente(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error {
	activo, err := estadoActivoCliente(ctx, q, id)
	if err != nil {
		return err
	}
	if activo {
		return dominio.ErrClienteYaActivo
	}
	res, err := q.ExecContext(ctx, `UPDATE cliente
		SET activo = 1, deleted_at = NULL, updated_at = ?
		WHERE id = ? AND activo = 0`, db.Fecha(ahora), id)
	if err != nil {
		if esDocRepetido(err) {
			return dominio.ErrDocRepetido
		}
		return fmt.Errorf("reactivar cliente %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("reactivar cliente %d: %w", id, err)
	}
	if n != 1 {
		return dominio.ErrClienteYaActivo
	}
	return nil
}

// InsertarMovimientoCC registra un movimiento de cuenta corriente (solo agregado).
func (*Repositorio) InsertarMovimientoCC(ctx context.Context, q db.Ejecutor, m dominio.MovimientoCC) (int64, error) {
	fact := int64(0)
	if m.Facturado {
		fact = 1
	}
	var rTipo, rCond, rNro any
	if m.Receptor != nil {
		rTipo, rNro, rCond = m.Receptor.DocTipo, m.Receptor.DocNro, m.Receptor.CondicionIVA
	}
	res, err := q.ExecContext(ctx, `INSERT INTO movimiento_cc
		(cliente_id, venta_id, turno_id, usuario_id, tipo, monto_centavos, facturado, nota, fecha_hora, created_at,
		 receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ClienteID, int64Ptr(m.VentaID), int64Ptr(m.TurnoID), m.UsuarioID, string(m.Tipo),
		int64(m.MontoCentavos), fact, textoPtr(m.Nota), db.Fecha(m.FechaHora), db.Fecha(m.CreatedAt),
		rTipo, rNro, rCond)
	if err != nil {
		return 0, fmt.Errorf("guardar movimiento CC: %w", err)
	}
	return res.LastInsertId()
}

// ListarMovimientosCC devuelve los movimientos de un cliente en orden fecha_hora DESC, id DESC.
func (*Repositorio) ListarMovimientosCC(ctx context.Context, q db.Ejecutor, clienteID int64) ([]dominio.MovimientoCC, error) {
	filas, err := q.QueryContext(ctx, `SELECT
		m.id, m.cliente_id, m.venta_id, m.turno_id, m.usuario_id, m.tipo, m.monto_centavos,
		COALESCE((SELECT g.facturado FROM cargo_cc_facturacion g WHERE g.movimiento_id = m.id), m.facturado), m.nota,
		m.fecha_hora, m.created_at, v.numero_ticket, p.id, p.medio, k.anterior_centavos, k.nueva_centavos,
		(SELECT a.id FROM anulacion_cobro_cc a WHERE a.movimiento_cc_id = m.id OR a.pago_id = p.id),
		EXISTS (SELECT 1 FROM caja_turno t WHERE t.id = m.turno_id AND t.estado = 'CERRADO')
		FROM movimiento_cc m
		LEFT JOIN venta v ON v.id = m.venta_id
		LEFT JOIN pago p ON p.movimiento_cc_id = m.id
		LEFT JOIN correccion_deuda_inicial k ON k.movimiento_id = m.id
		WHERE m.cliente_id = ?
		ORDER BY m.fecha_hora DESC, m.id DESC`, clienteID)
	if err != nil {
		return nil, fmt.Errorf("listar movimientos CC del cliente %d: %w", clienteID, err)
	}
	defer filas.Close()

	out := []dominio.MovimientoCC{}
	anuladas := map[int]int64{}
	for filas.Next() {
		var (
			m               dominio.MovimientoCC
			ventaID, turno  sql.NullInt64
			tipo            string
			monto, fact     int64
			nota            sql.NullString
			fechaHora, creo string
			ticket, pago    sql.NullInt64
			medio           sql.NullString
			antes, despues  sql.NullInt64
			anulacion       sql.NullInt64
		)
		if err := filas.Scan(&m.ID, &m.ClienteID, &ventaID, &turno, &m.UsuarioID,
			&tipo, &monto, &fact, &nota, &fechaHora, &creo, &ticket, &pago, &medio, &antes, &despues, &anulacion, &m.TurnoCerrado); err != nil {
			return nil, fmt.Errorf("leer movimiento CC: %w", err)
		}
		m.VentaID = int64Nulo(ventaID)
		m.TurnoID = int64Nulo(turno)
		m.VentaNumeroTicket = int64Nulo(ticket)
		m.PagoID, m.Medio = int64Nulo(pago), medio.String
		m.Correccion = cambioDeudaInicial(antes, despues)
		m.Nota = textoNulo(nota)
		m.Tipo = dominio.TipoMovimientoCC(tipo)
		m.MontoCentavos = dinero.Centavos(monto)
		m.Facturado = fact == 1
		var err error
		if m.FechaHora, err = db.LeerFecha(fechaHora); err != nil {
			return nil, fmt.Errorf("movimiento %d fecha_hora: %w", m.ID, err)
		}
		if m.CreatedAt, err = db.LeerFecha(creo); err != nil {
			return nil, fmt.Errorf("movimiento %d created_at: %w", m.ID, err)
		}
		if anulacion.Valid {
			anuladas[len(out)] = anulacion.Int64
		}
		out = append(out, m)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("listar movimientos CC del cliente %d: %w", clienteID, err)
	}
	filas.Close()
	for i, id := range anuladas {
		if out[i].Anulacion, err = leerAnulacion(ctx, q, "a.id = ?", id); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// ListarDeudores devuelve clientes activos con saldo > 0 ordenados por saldo DESC, id ASC.
func (*Repositorio) ListarDeudores(ctx context.Context, q db.Ejecutor) ([]dominio.Deudor, error) {
	filas, err := q.QueryContext(ctx, `SELECT
		c.id, c.nombre, c.telefono, c.doc_nro, c.limite_centavos, c.activo, c.created_at, c.updated_at, c.deleted_at, c.plazo_dias,
		SUM(m.monto_centavos) AS saldo_centavos, `+deudaInicialVigente+`,
		MAX(m.fecha_hora) AS ultimo_movimiento
		FROM cliente c
		JOIN movimiento_cc m ON m.cliente_id = c.id
		WHERE c.activo = 1
		GROUP BY c.id, c.plazo_dias
		HAVING saldo_centavos > 0
		ORDER BY saldo_centavos DESC, c.id ASC`)
	if err != nil {
		return nil, fmt.Errorf("listar deudores: %w", err)
	}
	defer filas.Close()

	out := []dominio.Deudor{}
	for filas.Next() {
		var ultMov string
		c, err := escanearClienteConSaldo(filas, &ultMov)
		if err != nil {
			return nil, fmt.Errorf("leer deudor: %w", err)
		}
		ult, err := db.LeerFecha(ultMov)
		if err != nil {
			return nil, fmt.Errorf("deudor %d ultimo_movimiento: %w", c.ID, err)
		}
		out = append(out, dominio.Deudor{
			Cliente:          c,
			UltimoMovimiento: ult,
		})
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("listar deudores: %w", err)
	}
	return out, nil
}

func intPtr(v *int) any {
	if v == nil {
		return nil
	}
	return *v
}

func intNulo(n sql.NullInt64) *int {
	if !n.Valid {
		return nil
	}
	v := int(n.Int64)
	return &v
}

func insertarPago(ctx context.Context, q db.Ejecutor, p dominio.Pago) (int64, error) {
	aprobadoManual := int64(0)
	if p.AprobadoManual {
		aprobadoManual = 1
	}
	res, err := q.ExecContext(ctx, `INSERT INTO pago
		(venta_id, movimiento_cc_id, devolucion_id, turno_id, cuenta_cobro_id, medio, monto_centavos, vuelto_centavos, estado, aprobado_manual, autorizado_por, marca_tarjeta, ultimos4, cuotas, lote, cupon, created_at, intento_cobro_id, id_externo, comision_real_centavos, clave_solicitud)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		int64Ptr(p.VentaID), int64Ptr(p.MovimientoCCID), int64Ptr(p.DevolucionID), p.TurnoID, int64Ptr(p.CuentaCobroID),
		p.Medio, int64(p.MontoCentavos), int64(p.VueltoCentavos), p.Estado, aprobadoManual, int64Ptr(p.AutorizadoPor),
		textoPtr(p.MarcaTarjeta), textoPtr(p.Ultimos4), intPtr(p.Cuotas), textoPtr(p.Lote), textoPtr(p.Cupon),
		db.Fecha(p.CreatedAt), int64Ptr(p.IntentoCobroID), textoPtr(p.IDExterno), centavosPtr(p.ComisionRealCentavos),
		textoPtr(p.ClaveSolicitud))
	if err != nil {
		if p.CuentaCobroID != nil && p.Lote != nil && p.Cupon != nil &&
			(db.EsRegla(err, "pago es de solo agregado") || db.EsUnico(err, "pago.cuenta_cobro_id")) {
			return 0, cuponRepetido(ctx, q, p)
		}
		return 0, fmt.Errorf("guardar pago: %w", err)
	}
	return res.LastInsertId()
}

// InsertarPagoCC inserta un registro de pago vinculado a un movimiento CC (solo agregado).
func (*Repositorio) InsertarPagoCC(ctx context.Context, q db.Ejecutor, p dominio.Pago) (int64, error) {
	return insertarPago(ctx, q, p)
}

// CobroCCPorClave lee el cobro de cuenta guardado con esa clave de envío (ADR 0062). El saldo anterior es la suma de los
// movimientos del cliente previos a ese pago: movimiento_cc es de solo agregado y sus id son crecientes.
func (*Repositorio) CobroCCPorClave(ctx context.Context, q db.Ejecutor, clave string) (dominio.ResultadoCobroCC, bool, error) {
	return leerCobroCC(ctx, q, "p.clave_solicitud = ?", clave)
}

// CobroCCPorPago lee el cobro de cuenta de ese pago (T-NUE-43).
func (*Repositorio) CobroCCPorPago(ctx context.Context, q db.Ejecutor, pagoID int64) (dominio.ResultadoCobroCC, bool, error) {
	return leerCobroCC(ctx, q, "p.id = ?", pagoID)
}

// ReceptorDePagoCC lee si el cobro quedó con receptor y el tope de su pedido de factura (nil: no hubo pedido).
// El pedido se busca con el índice outbox_factura_pago (0130); el «+» le saca el tipo a p.id para que la comparación
// sea la misma que la del índice (auditoría 2026-12-26, B-018).
func (*Repositorio) ReceptorDePagoCC(ctx context.Context, q db.Ejecutor, pagoID int64) (bool, *int64, error) {
	var con bool
	var tope sql.NullInt64
	err := q.QueryRowContext(ctx, `SELECT m.receptor_doc_nro IS NOT NULL,
			(SELECT json_extract(o.payload_json, '$.tope_centavos') FROM outbox o
				WHERE o.evento = 'CobroCCFacturacionPedida' AND json_extract(o.payload_json, '$.pago_id') = +p.id ORDER BY o.id DESC LIMIT 1)
		FROM pago p JOIN movimiento_cc m ON m.id = p.movimiento_cc_id WHERE p.id = ?`, pagoID).Scan(&con, &tope)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil, nil
	}
	if err != nil {
		return false, nil, fmt.Errorf("leer el receptor del cobro %d: %w", pagoID, err)
	}
	if !tope.Valid {
		return con, nil, nil
	}
	return con, &tope.Int64, nil
}

// FacturaDePagoCC lee la Factura C del pago de cuenta: la suya o la del cobro recibido ligado (RN-23.3). Las descartadas
// no cuentan.
func (*Repositorio) FacturaDePagoCC(ctx context.Context, q db.Ejecutor, pagoID int64) (*dominio.FacturaCobro, bool, error) {
	var f dominio.FacturaCobro
	var estado string
	var numero sql.NullInt64
	var cae sql.NullString
	var monto, saldo int64
	err := q.QueryRowContext(ctx, `SELECT id, estado, punto_venta, numero, cae, monto_centavos,
		monto_centavos - COALESCE((SELECT SUM(n.monto_centavos) FROM comprobante_fiscal n
			WHERE n.cbte_asociado_id = c.id AND n.tipo_cbte = 13 AND n.estado = 'FacturadaCAE'), 0)
		FROM comprobante_fiscal c WHERE tipo_cbte = 11 AND estado <> 'Descartado' AND (pago_id = ?1
			OR cobro_recibido_id IN (SELECT id FROM cobro_recibido WHERE pago_id = ?1)) ORDER BY id LIMIT 1`, pagoID).
		Scan(&f.ComprobanteID, &estado, &f.PuntoVenta, &numero, &cae, &monto, &saldo)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("leer la factura del cobro: %w", err)
	}
	f.Numero, f.CAE, f.MontoCentavos, f.SaldoCentavos = numero.Int64, cae.String, dinero.Centavos(monto), dinero.Centavos(saldo)
	switch {
	case cae.String != "":
		f.Estado = dominio.FacturaCobroEmitida
	case estado == "RechazadaARCA":
		f.Estado = dominio.FacturaCobroRechazada
	default:
		f.Estado = dominio.FacturaCobroEnTramite
	}
	return &f, true, nil
}

// leerCobroCC lee un cobro de cuenta por una condición sobre el pago (constante del código, nunca datos).
func leerCobroCC(ctx context.Context, q db.Ejecutor, condicion string, arg any) (dominio.ResultadoCobroCC, bool, error) {
	var (
		r                              dominio.ResultadoCobroCC
		turno, cuenta, autorizo        sql.NullInt64
		cuotas, rTipo, rCond           sql.NullInt64
		idExterno, marca, lote, cupon  sql.NullString
		cuitFactura, clave             sql.NullString
		nota, rNro                     sql.NullString
		tipo, fecha, movCreado, creado string
		monto, vuelto, manual          int64
		movMonto, facturado, anterior  int64
		facturable                     int64
	)
	p, m := &r.Pago, &r.Movimiento
	err := q.QueryRowContext(ctx, `SELECT
		p.id, p.turno_id, p.cuenta_cobro_id, p.medio, p.monto_centavos, p.vuelto_centavos, p.estado, p.aprobado_manual,
		p.autorizado_por, p.id_externo, p.marca_tarjeta, p.cuotas, p.lote, p.cupon, p.created_at,
		m.id, m.cliente_id, m.turno_id, m.usuario_id, m.tipo, m.monto_centavos, m.facturado, m.nota, m.fecha_hora, m.created_at,
		m.receptor_doc_tipo, m.receptor_doc_nro, m.receptor_condicion_iva,
		COALESCE((SELECT SUM(a.monto_centavos) FROM movimiento_cc a WHERE a.cliente_id = m.cliente_id AND a.id < m.id), 0),
		(SELECT g.monto_centavos FROM cobro_cc_facturable g WHERE g.pago_id = p.id),
		(SELECT f.cuit_factura FROM cobro_cc_factura f WHERE f.pago_id = p.id), p.clave_solicitud
		FROM pago p
		JOIN movimiento_cc m ON m.id = p.movimiento_cc_id
		WHERE `+condicion, arg).Scan(
		&p.ID, &p.TurnoID, &cuenta, &p.Medio, &monto, &vuelto, &p.Estado, &manual,
		&autorizo, &idExterno, &marca, &cuotas, &lote, &cupon, &creado,
		&m.ID, &m.ClienteID, &turno, &m.UsuarioID, &tipo, &movMonto, &facturado, &nota, &fecha, &movCreado,
		&rTipo, &rNro, &rCond, &anterior, &facturable, &cuitFactura, &clave)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.ResultadoCobroCC{}, false, nil
	}
	if err != nil {
		return dominio.ResultadoCobroCC{}, false, fmt.Errorf("leer el cobro de cuenta por clave: %w", err)
	}
	movID := m.ID
	p.MovimientoCCID, p.CuentaCobroID, p.AutorizadoPor = &movID, int64Nulo(cuenta), int64Nulo(autorizo)
	p.MontoCentavos, p.VueltoCentavos, p.AprobadoManual = dinero.Centavos(monto), dinero.Centavos(vuelto), manual == 1
	p.IDExterno, p.MarcaTarjeta, p.Cuotas = textoNulo(idExterno), textoNulo(marca), intNulo(cuotas)
	p.Lote, p.Cupon, p.ClaveSolicitud = textoNulo(lote), textoNulo(cupon), textoNulo(clave)
	m.TurnoID, m.Tipo, m.MontoCentavos = int64Nulo(turno), dominio.TipoMovimientoCC(tipo), dinero.Centavos(movMonto)
	m.Facturado, m.Nota = facturado == 1, textoNulo(nota)
	if rTipo.Valid {
		m.Receptor = &dominio.ReceptorCC{DocTipo: int(rTipo.Int64), DocNro: rNro.String, CondicionIVA: int(rCond.Int64)}
	}
	if p.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return dominio.ResultadoCobroCC{}, false, fmt.Errorf("pago %d created_at: %w", p.ID, err)
	}
	if m.FechaHora, err = db.LeerFecha(fecha); err != nil {
		return dominio.ResultadoCobroCC{}, false, fmt.Errorf("movimiento %d fecha_hora: %w", m.ID, err)
	}
	if m.CreatedAt, err = db.LeerFecha(movCreado); err != nil {
		return dominio.ResultadoCobroCC{}, false, fmt.Errorf("movimiento %d created_at: %w", m.ID, err)
	}
	r.EfectivoRecibidoCentavos = p.MontoCentavos + p.VueltoCentavos
	r.SaldoAnteriorCentavos, r.FacturableCentavos = dinero.Centavos(anterior), dinero.Centavos(facturable)
	r.SaldoActualCentavos = r.SaldoAnteriorCentavos + m.MontoCentavos
	r.FacturaPedida, r.CuitFactura = cuitFactura.Valid, cuitFactura.String
	r.Anulacion, err = leerAnulacion(ctx, q, "a.pago_id = ?", p.ID)
	return r, err == nil, err
}

// InsertarCobroCCFactura deja anotado que se pidió la factura de un cobro en efectivo (solo agregado, 0083).
func (*Repositorio) InsertarCobroCCFactura(ctx context.Context, q db.Ejecutor, pagoID int64, cuit string, ahora time.Time) error {
	if _, err := q.ExecContext(ctx, `INSERT INTO cobro_cc_factura (pago_id, cuit_factura, created_at) VALUES (?, ?, ?)`,
		pagoID, cuit, db.Fecha(ahora)); err != nil {
		return fmt.Errorf("guardar el pedido de factura del cobro: %w", err)
	}
	return nil
}

// InsertarExcedenteCC anota lo que sobró de un cobro de cuenta (solo agregado, 0084).
func (*Repositorio) InsertarExcedenteCC(ctx context.Context, q db.Ejecutor, pagoID int64, monto dinero.Centavos, facturado bool, ahora time.Time) error {
	f := 0
	if facturado {
		f = 1
	}
	if _, err := q.ExecContext(ctx, `INSERT INTO cobro_cc_excedente (pago_id, excedente_centavos, facturado, created_at) VALUES (?, ?, ?, ?)`,
		pagoID, int64(monto), f, db.Fecha(ahora)); err != nil {
		return fmt.Errorf("guardar el saldo a favor: %w", err)
	}
	return nil
}

// InsertarPagoVenta inserta un registro de pago vinculado a una venta (solo agregado).
func (*Repositorio) InsertarPagoVenta(ctx context.Context, q db.Ejecutor, p dominio.Pago) (int64, error) {
	return insertarPago(ctx, q, p)
}

// InsertarPagoDevolucion inserta un registro de pago negativo vinculado a una devolución (solo agregado).
func (*Repositorio) InsertarPagoDevolucion(ctx context.Context, q db.Ejecutor, p dominio.Pago) (int64, error) {
	return insertarPago(ctx, q, p)
}

// DisponiblePorMedioDeVenta devuelve el remanente devolvible por medio de pago
// de una venta, descontando devoluciones ya registradas (PAGO negativo con
// devolucion_id y MOVIMIENTO_CC AJUSTE de la venta).
func (*Repositorio) DisponiblePorMedioDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (map[string]dinero.Centavos, error) {
	out := make(map[string]dinero.Centavos)

	filasPagos, err := q.QueryContext(ctx, `
		SELECT medio, COALESCE(SUM(monto_centavos), 0)
		FROM pago
		WHERE venta_id = ? AND estado = 'APROBADO'
		GROUP BY medio`, ventaID)
	if err != nil {
		return nil, fmt.Errorf("leer pagos de venta %d: %w", ventaID, err)
	}
	for filasPagos.Next() {
		var medio string
		var monto int64
		if err := filasPagos.Scan(&medio, &monto); err != nil {
			filasPagos.Close()
			return nil, fmt.Errorf("leer pago de venta %d: %w", ventaID, err)
		}
		out[medio] = dinero.Centavos(monto)
	}
	if err := filasPagos.Err(); err != nil {
		filasPagos.Close()
		return nil, fmt.Errorf("leer pagos de venta %d: %w", ventaID, err)
	}
	filasPagos.Close()

	filasDev, err := q.QueryContext(ctx, `
		SELECT p.medio, COALESCE(SUM(p.monto_centavos), 0)
		FROM pago p
		JOIN devolucion d ON d.id = p.devolucion_id
		WHERE d.venta_id = ? AND p.estado = 'APROBADO'
		GROUP BY p.medio`, ventaID)
	if err != nil {
		return nil, fmt.Errorf("leer pagos devueltos de venta %d: %w", ventaID, err)
	}
	for filasDev.Next() {
		var medio string
		var monto int64
		if err := filasDev.Scan(&medio, &monto); err != nil {
			filasDev.Close()
			return nil, fmt.Errorf("leer pago devuelto de venta %d: %w", ventaID, err)
		}
		out[medio] += dinero.Centavos(monto)
	}
	if err := filasDev.Err(); err != nil {
		filasDev.Close()
		return nil, fmt.Errorf("leer pagos devueltos de venta %d: %w", ventaID, err)
	}
	filasDev.Close()

	var ajusteCC int64
	if err := q.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(monto_centavos), 0)
		FROM movimiento_cc
		WHERE venta_id = ? AND tipo = 'AJUSTE'`, ventaID).Scan(&ajusteCC); err != nil {
		return nil, fmt.Errorf("leer ajustes CC de venta %d: %w", ventaID, err)
	}
	if _, tieneFiado := out["FIADO"]; tieneFiado || ajusteCC != 0 {
		out["FIADO"] += dinero.Centavos(ajusteCC)
	}

	for m, v := range out {
		if v < 0 {
			out[m] = 0
		}
	}
	return out, nil
}

// PagosDevolvibles devuelve los pagos aprobados con cuenta de una venta (por id), con su factura vigente si la tienen, y lo
// ya devuelto por medio y cuenta.
func (*Repositorio) PagosDevolvibles(ctx context.Context, q db.Ejecutor, ventaID int64) ([]dominio.PagoDevolvible, map[string]map[int64]dinero.Centavos, error) {
	filas, err := q.QueryContext(ctx, `
		SELECT 0, p.medio, p.cuenta_cobro_id, p.monto_centavos, COALESCE(
			(SELECT c.id FROM comprobante_fiscal c WHERE c.pago_id = p.id AND c.tipo_cbte = 11 AND c.estado <> 'Descartado'
				ORDER BY c.estado = 'AnuladaConNC', c.id DESC LIMIT 1),
			(SELECT min(c.id) FROM cobro_recibido cr JOIN comprobante_fiscal c ON c.cobro_recibido_id = cr.id
				WHERE cr.pago_id = p.id AND c.tipo_cbte = 11 AND c.estado <> 'Descartado'), 0), p.id
		FROM pago p WHERE p.venta_id = ? AND p.estado = 'APROBADO' AND p.cuenta_cobro_id IS NOT NULL
		UNION ALL
		SELECT 1, p.medio, p.cuenta_cobro_id, -p.monto_centavos, 0, p.id
		FROM pago p JOIN devolucion d ON d.id = p.devolucion_id
		WHERE d.venta_id = ? AND p.estado = 'APROBADO' AND p.cuenta_cobro_id IS NOT NULL
		ORDER BY 6`, ventaID, ventaID)
	if err != nil {
		return nil, nil, fmt.Errorf("leer pagos devolvibles de la venta %d: %w", ventaID, err)
	}
	defer filas.Close()
	var pagos []dominio.PagoDevolvible
	devuelto := map[string]map[int64]dinero.Centavos{}
	for filas.Next() {
		var (
			p     dominio.PagoDevolvible
			esDev bool
			id    int64
		)
		if err := filas.Scan(&esDev, &p.Medio, &p.CuentaCobroID, &p.MontoCentavos, &p.ComprobanteID, &id); err != nil {
			return nil, nil, fmt.Errorf("leer pago devolvible de la venta %d: %w", ventaID, err)
		}
		if !esDev {
			pagos = append(pagos, p)
			continue
		}
		if devuelto[p.Medio] == nil {
			devuelto[p.Medio] = map[int64]dinero.Centavos{}
		}
		devuelto[p.Medio][p.CuentaCobroID] += p.MontoCentavos
	}
	return pagos, devuelto, filas.Err()
}

// ListarPagosDeVenta devuelve los pagos asociados a una venta ordenados por id ASC.
func (*Repositorio) ListarPagosDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) ([]dominio.Pago, error) {
	filas, err := q.QueryContext(ctx, `SELECT
		id, venta_id, movimiento_cc_id, devolucion_id, turno_id, cuenta_cobro_id, medio,
		monto_centavos, vuelto_centavos, estado, aprobado_manual, autorizado_por,
		marca_tarjeta, ultimos4, cuotas, lote, cupon, created_at
		FROM pago
		WHERE venta_id = ?
		ORDER BY id ASC`, ventaID)
	if err != nil {
		return nil, fmt.Errorf("listar pagos de venta %d: %w", ventaID, err)
	}
	defer filas.Close()

	out := []dominio.Pago{}
	for filas.Next() {
		var (
			p                              dominio.Pago
			vID, movID, devID, cbID, autID sql.NullInt64
			cuotas                         sql.NullInt64
			marca, ultimos4, lote, cupon   sql.NullString
			monto, vuelto, apManual        int64
			creado                         string
		)
		if err := filas.Scan(&p.ID, &vID, &movID, &devID, &p.TurnoID, &cbID, &p.Medio,
			&monto, &vuelto, &p.Estado, &apManual, &autID,
			&marca, &ultimos4, &cuotas, &lote, &cupon, &creado); err != nil {
			return nil, fmt.Errorf("leer pago de venta %d: %w", ventaID, err)
		}
		p.VentaID = int64Nulo(vID)
		p.MovimientoCCID = int64Nulo(movID)
		p.DevolucionID = int64Nulo(devID)
		p.CuentaCobroID = int64Nulo(cbID)
		p.MontoCentavos = dinero.Centavos(monto)
		p.VueltoCentavos = dinero.Centavos(vuelto)
		p.AprobadoManual = apManual == 1
		p.AutorizadoPor = int64Nulo(autID)
		p.MarcaTarjeta = textoNulo(marca)
		p.Ultimos4 = textoNulo(ultimos4)
		p.Cuotas = intNulo(cuotas)
		p.Lote = textoNulo(lote)
		p.Cupon = textoNulo(cupon)
		var err error
		if p.CreatedAt, err = db.LeerFecha(creado); err != nil {
			return nil, fmt.Errorf("pago %d created_at: %w", p.ID, err)
		}
		out = append(out, p)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("listar pagos de venta %d: %w", ventaID, err)
	}
	return out, nil
}

// EfectivoEsperadoTurno calcula el efectivo esperado según RN-22 para el turno
// dado: pagos en efectivo y movimientos de caja; el total sale de CalcularEsperado.
func (*Repositorio) EfectivoEsperadoTurno(ctx context.Context, q db.Ejecutor, turnoID int64) (dominio.EfectivoEsperadoTurno, error) {
	c, err := componentes(ctx, q, turnoID, nil)
	if err != nil {
		return dominio.EfectivoEsperadoTurno{}, err
	}
	return dominio.NuevoEfectivoEsperadoTurno(turnoID, c), nil
}

// MovimientosParaAntiguedad devuelve los movimientos de los clientes pedidos, por cliente, en orden fecha_hora ASC, id ASC.
func (*Repositorio) MovimientosParaAntiguedad(ctx context.Context, q db.Ejecutor, ids []int64) (map[int64][]dominio.MovimientoCC, error) {
	out := make(map[int64][]dominio.MovimientoCC, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	marcas := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	filas, err := q.QueryContext(ctx, `SELECT m.id, m.cliente_id, m.venta_id, m.tipo, m.monto_centavos, m.fecha_hora,
			k.anterior_centavos, k.nueva_centavos
		FROM movimiento_cc m LEFT JOIN correccion_deuda_inicial k ON k.movimiento_id = m.id
		WHERE m.cliente_id IN (`+marcas+`)
			AND m.id NOT IN (SELECT movimiento_id FROM movimiento_cc_anulado) -- se compensan entre sí (RN-01)
		ORDER BY m.cliente_id, m.fecha_hora ASC, m.id ASC`, args...)
	if err != nil {
		return nil, fmt.Errorf("movimientos para antigüedad: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var (
			m       dominio.MovimientoCC
			venta   sql.NullInt64
			tipo    string
			monto   int64
			fechaTx string

			antes, despues sql.NullInt64
		)
		if err := filas.Scan(&m.ID, &m.ClienteID, &venta, &tipo, &monto, &fechaTx, &antes, &despues); err != nil {
			return nil, fmt.Errorf("leer movimiento para antigüedad: %w", err)
		}
		m.VentaID = int64Nulo(venta)
		m.Correccion = cambioDeudaInicial(antes, despues)
		m.Tipo = dominio.TipoMovimientoCC(tipo)
		m.MontoCentavos = dinero.Centavos(monto)
		if m.FechaHora, err = db.LeerFecha(fechaTx); err != nil {
			return nil, fmt.Errorf("movimiento %d fecha_hora: %w", m.ID, err)
		}
		out[m.ClienteID] = append(out[m.ClienteID], m)
	}
	return out, filas.Err()
}

// cuponRepetido devuelve ErrCuponRepetido, con el número de la venta que ya usó el cupón si fue una venta.
func cuponRepetido(ctx context.Context, q db.Ejecutor, p dominio.Pago) error {
	var numero sql.NullInt64
	err := q.QueryRowContext(ctx, `SELECT v.numero_ticket FROM pago p JOIN venta v ON v.id = p.venta_id
		WHERE p.cuenta_cobro_id = ? AND p.lote = ? AND p.cupon = ? LIMIT 1`,
		*p.CuentaCobroID, *p.Lote, *p.Cupon).Scan(&numero)
	if err != nil || !numero.Valid {
		return dominio.ErrCuponRepetido
	}
	return &dominio.CuponRepetido{VentaNumeroTicket: numero.Int64}
}
