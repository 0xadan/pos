package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// columnasCobroRecibido: el filtro de Descartado (que nunca tiene CAE) no cambia el resultado; deja usar el índice
// comprobante_fiscal_pago_id en vez de recorrer todos los comprobantes por cada cobro.
const columnasCobroRecibido = `cr.id, cr.cuenta_cobro_id, cc.nombre, cr.id_externo, cr.monto_centavos,
	cr.fecha_pago, cr.tipo, cr.estado, cr.pago_id, cr.e2e_fin, cr.created_at,
	(SELECT v.numero_ticket FROM pago p JOIN venta v ON v.id = p.venta_id WHERE p.id = cr.pago_id),
	f.estado, f.numero, f.id, f.monto_centavos, f.punto_venta, cr.nombre_pagador, cr.medio,
	EXISTS (SELECT 1 FROM comprobante_fiscal fp WHERE fp.pago_id = cr.pago_id AND fp.tipo_cbte = 11
		AND fp.estado <> 'Descartado' AND fp.cae IS NOT NULL),
	CASE WHEN cr.estado = 'NoEsVenta' THEN (SELECT u.nombre FROM log_auditoria a JOIN usuario u ON u.id = a.usuario_id
		WHERE a.entidad = 'cobro_recibido' AND a.entidad_id = cr.id AND a.accion = 'COBRO_NO_ES_VENTA' ORDER BY a.id DESC LIMIT 1) END,
	(SELECT group_concat(e.venta_id) FROM cobro_ticket_espera e WHERE e.cobro_recibido_id = cr.id),
	cr.monto_devuelto_centavos, (SELECT h.motivo FROM cobro_retencion h WHERE h.cobro_recibido_id = cr.id)`

// joinFacturaCobro une la factura vigente (o, si no, la última) de cada cobro con una sola búsqueda por el índice
// comprobante_fiscal_cobro (0032).
const joinFacturaCobro = `LEFT JOIN comprobante_fiscal f ON f.id = (SELECT f2.id FROM comprobante_fiscal f2
		WHERE f2.cobro_recibido_id = cr.id AND f2.tipo_cbte = 11 ORDER BY (f2.estado = 'Descartado'), f2.id DESC LIMIT 1)`

func leerCobroRecibido(scan func(...any) error) (dominio.CobroRecibido, error) {
	var (
		c                 dominio.CobroRecibido
		monto             int64
		fechaPago, cre    string
		tipo, estado      string
		pagoID            sql.NullInt64
		e2e               sql.NullString
		ticket            sql.NullInt64
		cbteEstado        sql.NullString
		cbteNumero        sql.NullInt64
		cbteID, cbteMonto sql.NullInt64
		pv                sql.NullInt64
		nombre, medio     sql.NullString
		marcado           sql.NullString
		retenido          sql.NullString
		devuelto          int64
		guardado          sql.NullString
	)
	if err := scan(&c.ID, &c.CuentaCobroID, &c.CuentaNombre, &c.IDExterno, &monto,
		&fechaPago, &tipo, &estado, &pagoID, &e2e, &cre, &ticket, &cbteEstado, &cbteNumero, &cbteID, &cbteMonto,
		&pv, &nombre, &medio, &c.VentaFacturada, &marcado, &retenido, &devuelto, &guardado); err != nil {
		return dominio.CobroRecibido{}, err
	}
	if retenido.Valid {
		for _, s := range strings.Split(retenido.String, ",") {
			id, err := strconv.ParseInt(s, 10, 64)
			if err != nil {
				return dominio.CobroRecibido{}, fmt.Errorf("leer ticket del cobro %d: %w", c.ID, err)
			}
			c.RetenidoPor = append(c.RetenidoPor, id)
		}
	}
	c.NombrePagador, c.Medio, c.MarcadoPor = nombre.String, medio.String, marcado.String
	c.MontoDevuelto, c.MotivoGuardado = dinero.Centavos(devuelto), dominio.MotivoARevisar(guardado.String)
	c.OperacionID = strings.TrimPrefix(c.IDExterno, "mp:")
	c.Monto = dinero.Centavos(monto)
	c.Tipo = dominio.TipoCobroRecibido(tipo)
	c.Estado = dominio.EstadoCobroRecibido(estado)
	if pagoID.Valid {
		v := pagoID.Int64
		c.PagoID = &v
	}
	if ticket.Valid {
		v := ticket.Int64
		c.VentaNumeroTicket = &v
	}
	if e2e.Valid {
		c.E2EFin = e2e.String
	}
	if cbteEstado.Valid {
		c.Comprobante = &dominio.ComprobanteCobro{ID: cbteID.Int64, Estado: cbteEstado.String, Monto: cbteMonto.Int64, CobroRecibidoID: c.ID, PuntoVenta: int(pv.Int64)}
		if cbteNumero.Valid {
			n := cbteNumero.Int64
			c.Comprobante.Numero = &n
		}
	}
	var err error
	if c.FechaPago, err = db.LeerFecha(fechaPago); err != nil {
		return dominio.CobroRecibido{}, err
	}
	if c.CreatedAt, err = db.LeerFecha(cre); err != nil {
		return dominio.CobroRecibido{}, err
	}
	return c, nil
}

func (*Repositorio) cobroRecibidoPorWhere(ctx context.Context, q db.Ejecutor, where string, arg any) (dominio.CobroRecibido, bool, error) {
	row := q.QueryRowContext(ctx, `SELECT `+columnasCobroRecibido+`
		FROM cobro_recibido cr
		JOIN cuenta_cobro cc ON cc.id = cr.cuenta_cobro_id
		`+joinFacturaCobro+`
		WHERE `+where, arg)
	c, err := leerCobroRecibido(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.CobroRecibido{}, false, nil
	}
	if err != nil {
		return dominio.CobroRecibido{}, false, err
	}
	return c, true, nil
}

// InsertarCobroRecibido persiste un cobro recibido de forma idempotente por id_externo.
func (r *Repositorio) InsertarCobroRecibido(ctx context.Context, tx db.Ejecutor, c dominio.CobroRecibido) (dominio.CobroRecibido, bool, error) {
	if c.IDExterno == "" && c.OperacionID != "" {
		c.IDExterno = "mp:" + c.OperacionID
	}
	if existente, ok, err := r.cobroRecibidoPorWhere(ctx, tx, "cr.id_externo = ?", c.IDExterno); err != nil {
		return dominio.CobroRecibido{}, false, fmt.Errorf("buscar cobro recibido: %w", err)
	} else if ok {
		return existente, false, nil
	}
	var e2e sql.NullString
	if c.E2EFin != "" {
		e2e = sql.NullString{String: c.E2EFin, Valid: true}
	}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, pago_id, e2e_fin, created_at, comision_real_centavos, nombre_pagador, medio, monto_devuelto_centavos)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), ?)`,
		c.CuentaCobroID, c.IDExterno, int64(c.Monto),
		db.Fecha(c.FechaPago.UTC().Truncate(time.Millisecond)),
		string(c.Tipo), string(c.Estado), c.PagoID, e2e,
		db.Fecha(c.CreatedAt.UTC().Truncate(time.Millisecond)), comisionNull(c.ComisionReal), c.NombrePagador, c.Medio, int64(c.MontoDevuelto),
	)
	if err != nil {
		return dominio.CobroRecibido{}, false, fmt.Errorf("insertar cobro recibido: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return dominio.CobroRecibido{}, false, err
	}
	guardado, _, err := r.cobroRecibidoPorWhere(ctx, tx, "cr.id = ?", id)
	return guardado, true, err
}

// AnotarDevolucion guarda lo devuelto de un cobro (solo crece) y, si todavía se podía facturar solo, lo deja a revisar.
func (r *Repositorio) AnotarDevolucion(ctx context.Context, tx db.Ejecutor, id int64, devuelto dinero.Centavos, ahora time.Time) error {
	if _, err := tx.ExecContext(ctx, `UPDATE cobro_recibido SET monto_devuelto_centavos = ?1
		WHERE id = ?2 AND monto_devuelto_centavos < ?1`, int64(devuelto), id); err != nil {
		return fmt.Errorf("anotar la devolución del cobro %d: %w", id, err)
	}
	return r.Retener(ctx, tx, id, dominio.MotivoDevuelto, ahora)
}

// Retener pasa un cobro Recibido a ARevisar y guarda por qué; con otro estado no hace nada.
func (*Repositorio) Retener(ctx context.Context, tx db.Ejecutor, id int64, motivo dominio.MotivoARevisar, ahora time.Time) error {
	res, err := tx.ExecContext(ctx, `UPDATE cobro_recibido SET estado = 'ARevisar' WHERE id = ? AND estado = 'Recibido'`, id)
	if err != nil {
		return fmt.Errorf("retener el cobro %d: %w", id, err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO cobro_retencion (cobro_recibido_id, motivo, created_at) VALUES (?, ?, ?)`,
		id, string(motivo), db.Fecha(ahora)); err != nil {
		return fmt.Errorf("anotar la retención del cobro %d: %w", id, err)
	}
	return nil
}

// FacturasPedidas son los cobros con una factura pedida que el worker todavía no procesó.
func (*Repositorio) FacturasPedidas(ctx context.Context, q db.Ejecutor) (map[int64]bool, error) {
	return facturasPedidas(ctx, q)
}

// ListarCobrosRecibidos devuelve cobros recibidos ordenados del más reciente al más viejo.
func (*Repositorio) ListarCobrosRecibidos(ctx context.Context, q db.Ejecutor, cuentaID int64, estado dominio.EstadoCobroRecibido, limite int) ([]dominio.CobroRecibido, error) {
	var conds []string
	var args []any
	if cuentaID > 0 {
		conds = append(conds, "cr.cuenta_cobro_id = ?")
		args = append(args, cuentaID)
	}
	if estado != "" {
		conds = append(conds, "cr.estado = ?")
		args = append(args, string(estado))
	}
	return listarCobros(ctx, q, conds, args, limite)
}

// ListarARevisarSueltos devuelve los cobros «A revisar» sin venta, del más reciente al más viejo: los que cuenta la
// vista previa del Cierre Z. Los unidos a una venta también quedan «A revisar» y se acumulan: no se leen (B-006).
func (*Repositorio) ListarARevisarSueltos(ctx context.Context, q db.Ejecutor) ([]dominio.CobroRecibido, error) {
	return listarCobros(ctx, q, append(slices.Clone(condsPendiente), "cr.estado = 'ARevisar'"), nil, 0)
}

// condsPendiente repite, tal cual, la condición del índice cobro_recibido_pendiente (0129): así SQLite lo usa.
var condsPendiente = []string{"cr.pago_id IS NULL", "cr.estado IN ('Recibido', 'ARevisar')"}

// ListarRecibidosSinFactura devuelve los cobros Recibido sueltos (sin venta) y sin factura, del más reciente al más
// viejo: los que mira el Cierre Z. Con cuentas (no nil) trae solo los de esas cuentas pagados desde esa fecha; con
// cuentas vacío, ninguno. Los unidos a una venta y los ya facturados no se leen (auditoría 2026-12-26, B-006).
func (*Repositorio) ListarRecibidosSinFactura(ctx context.Context, q db.Ejecutor, cuentas []int64, desde time.Time) ([]dominio.CobroRecibido, error) {
	conds := append(slices.Clone(condsPendiente), "cr.estado = 'Recibido'", "f.id IS NULL")
	var args []any
	if cuentas != nil {
		if len(cuentas) == 0 {
			return []dominio.CobroRecibido{}, nil
		}
		// El «+» deja la búsqueda en el índice de pendientes, por fecha: el de cuenta y fecha recorrería también los unidos.
		conds = append(conds, "cr.fecha_pago >= ?", "+cr.cuenta_cobro_id IN (?"+strings.Repeat(", ?", len(cuentas)-1)+")")
		args = append(args, db.Fecha(desde))
		for _, id := range cuentas {
			args = append(args, id)
		}
	}
	return listarCobros(ctx, q, conds, args, 0)
}

// ListarPendientesAntesDe devuelve los cobros sin resolver (Recibido o ARevisar, sin venta) anteriores a ultimo en el
// orden de ListarCobrosRecibidos, sin tope.
func (*Repositorio) ListarPendientesAntesDe(ctx context.Context, q db.Ejecutor, cuentaID int64, ultimo dominio.CobroRecibido) ([]dominio.CobroRecibido, error) {
	conds := append(slices.Clone(condsPendiente), "(cr.fecha_pago, cr.id) < (?, ?)")
	args := []any{db.Fecha(ultimo.FechaPago), ultimo.ID}
	if cuentaID > 0 {
		conds = append(conds, "cr.cuenta_cobro_id = ?")
		args = append(args, cuentaID)
	}
	return listarCobros(ctx, q, conds, args, 0)
}

// ListarCobrosEntre devuelve los cobros recibidos pagados en [desde, hasta), del más reciente al más viejo.
func (*Repositorio) ListarCobrosEntre(ctx context.Context, q db.Ejecutor, desde, hasta time.Time, limite int) ([]dominio.CobroRecibido, error) {
	return listarCobros(ctx, q, []string{"cr.fecha_pago >= ?", "cr.fecha_pago < ?"}, []any{db.Fecha(desde), db.Fecha(hasta)}, limite)
}

func listarCobros(ctx context.Context, q db.Ejecutor, conds []string, args []any, limite int) ([]dominio.CobroRecibido, error) {
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}
	limitSQL := ""
	if limite > 0 {
		limitSQL = " LIMIT ?"
		args = append(args, limite)
	}
	filas, err := q.QueryContext(ctx, `SELECT `+columnasCobroRecibido+`
		FROM cobro_recibido cr
		JOIN cuenta_cobro cc ON cc.id = cr.cuenta_cobro_id
		`+joinFacturaCobro+`
		`+where+`
		ORDER BY cr.fecha_pago DESC, cr.id DESC`+limitSQL, args...)
	if err != nil {
		return nil, fmt.Errorf("listar cobros recibidos: %w", err)
	}
	defer filas.Close()

	out := []dominio.CobroRecibido{}
	for filas.Next() {
		c, err := leerCobroRecibido(filas.Scan)
		if err != nil {
			return nil, fmt.Errorf("leer cobro recibido: %w", err)
		}
		out = append(out, c)
	}
	return out, filas.Err()
}

// PagoDeIntentoCaja informa si external_reference o mp_order_id corresponde a una orden de la caja: de una venta o de una
// deuda (ADR 0128). Ese pago lo registra su cobro: nunca entra en Cobros recibidos.
func (*Repositorio) PagoDeIntentoCaja(ctx context.Context, q db.Ejecutor, externalRef, orderID string) (bool, error) {
	if externalRef == "" && orderID == "" {
		return false, nil
	}
	var hay bool
	err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM intento_cobro WHERE external_reference = NULLIF(?1, ''))
		OR EXISTS (SELECT 1 FROM intento_cobro WHERE mp_order_id = NULLIF(?2, ''))
		OR EXISTS (SELECT 1 FROM intento_cobro_cc WHERE external_reference = NULLIF(?1, ''))
		OR EXISTS (SELECT 1 FROM intento_cobro_cc WHERE mp_order_id = NULLIF(?2, ''))`, externalRef, orderID).Scan(&hay)
	return hay, err
}

// GuardarConsultaCobros persiste el resultado de la consulta de cobros recibidos;
// conserva ultima_consulta_en intacta ante SIN_CONEXION o TOKEN_RECHAZADO.
func (*Repositorio) GuardarConsultaCobros(ctx context.Context, tx db.Ejecutor, cuentaID int64, estado dominio.EstadoConsultaCobros, leidoHasta, intentoEn time.Time) error {
	if !estado.Valido() {
		return fmt.Errorf("estado de consulta inválido: %q", estado)
	}
	intentoStr := db.Fecha(intentoEn.UTC().Truncate(time.Millisecond))
	var ultima any
	if estado == dominio.ConsultaCobrosOK {
		ultima = db.Fecha(leidoHasta.UTC().Truncate(time.Millisecond))
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO cobro_recibido_consulta (cuenta_cobro_id, ultima_consulta_en, ultimo_intento_en, estado_consulta)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(cuenta_cobro_id) DO UPDATE SET
			ultima_consulta_en = COALESCE(excluded.ultima_consulta_en, cobro_recibido_consulta.ultima_consulta_en),
			ultimo_intento_en  = excluded.ultimo_intento_en,
			estado_consulta    = excluded.estado_consulta`,
		cuentaID, ultima, intentoStr, string(estado))
	if err != nil {
		return fmt.Errorf("guardar consulta de cobros: %w", err)
	}
	return nil
}

// ListarEstadosConsultaCobros devuelve los estados persistidos de consultas por cuenta.
func (*Repositorio) ListarEstadosConsultaCobros(ctx context.Context, q db.Ejecutor) ([]dominio.EstadoConsultaCuenta, error) {
	filas, err := q.QueryContext(ctx, `
		SELECT cc.id, cc.nombre, cc.ver_cobros, cc.sonido_cobros, cc.rubro_id,
		       crc.ultima_consulta_en, crc.ultimo_intento_en, crc.estado_consulta
		FROM cobro_recibido_consulta crc
		JOIN cuenta_cobro cc ON cc.id = crc.cuenta_cobro_id
		ORDER BY cc.id ASC`)
	if err != nil {
		return nil, fmt.Errorf("listar estados de consulta de cobros: %w", err)
	}
	defer filas.Close()

	out := []dominio.EstadoConsultaCuenta{}
	for filas.Next() {
		var (
			e           dominio.EstadoConsultaCuenta
			ver, sonido int
			rubro       sql.NullInt64
			ultima      sql.NullString
			ultimo, est string
		)
		if err := filas.Scan(&e.CuentaCobroID, &e.CuentaNombre, &ver, &sonido, &rubro, &ultima, &ultimo, &est); err != nil {
			return nil, fmt.Errorf("leer estado de consulta de cobros: %w", err)
		}
		e.VerCobros = ver == 1
		e.SonidoCobros = sonido == 1
		e.RubroID = rubro.Int64
		e.Estado = dominio.EstadoConsultaCobros(est)
		if ultima.Valid {
			t, err := db.LeerFecha(ultima.String)
			if err != nil {
				return nil, err
			}
			e.UltimaConsultaEn = &t
		}
		tInt, err := db.LeerFecha(ultimo)
		if err != nil {
			return nil, err
		}
		e.UltimoIntentoEn = tInt
		out = append(out, e)
	}
	return out, filas.Err()
}

// ConfigurarCobrosCuenta actualiza los flags ver_cobros y sonido_cobros de una cuenta MP activa.
// Sin ver_cobros apaga también facturar_automatico (ADR 0047).
func (r *Repositorio) ConfigurarCobrosCuenta(ctx context.Context, tx db.Ejecutor, id int64, verCobros, sonidoCobros bool, ahora time.Time) (dominio.CuentaCobro, error) {
	return r.cambiarMP(ctx, tx, id, `UPDATE cuenta_cobro
		SET ver_cobros = ?, sonido_cobros = ?, facturar_automatico = CASE WHEN ? = 1 THEN facturar_automatico ELSE 0 END, updated_at = ?
		WHERE id = ? AND activo = 1 AND tipo = 'MP'`,
		boolInt(verCobros), boolInt(sonidoCobros), boolInt(verCobros), db.Fecha(ahora.UTC().Truncate(time.Millisecond)), id)
}

// PagosTransferenciaManualPendientes lista los PAGO por transferencia pasados a mano
// y sin id_externo de la cuenta: los de venta y los cobros de deuda (Alt+W, ADR 0040,
// desvío 10); nunca un reintegro. El inicio es el primer intento de la venta o, si no
// hubo, el propio pago (RN-03).
func (*Repositorio) PagosTransferenciaManualPendientes(ctx context.Context, q db.Ejecutor, cuentaID int64) ([]dominio.PagoTransferenciaManual, error) {
	return pagosPendientes(ctx, q, "p.cuenta_cobro_id = ?", cuentaID)
}

// pagosPendientes son los pagos por transferencia anotados a mano y sin cobro, los que se emparejan solos. También el QR y la
// tarjeta de una venta sin sistema: su cobro llega como cualquier otro (RN-28.5).
func pagosPendientes(ctx context.Context, q db.Ejecutor, extra string, arg int64) ([]dominio.PagoTransferenciaManual, error) {
	return pagosAMano(ctx, q, `(p.medio = 'TRANSFERENCIA' OR (p.medio IN ('QR', 'TARJETA')
		AND EXISTS (SELECT 1 FROM venta s WHERE s.id = p.venta_id AND s.origen = 'CONTINGENCIA'))) AND `+extra, arg)
}

// pagosDigitalesAMano suma el QR y la tarjeta anotados a mano: no se emparejan solos, pero pueden ser un cobro ya facturado.
func pagosDigitalesAMano(ctx context.Context, q db.Ejecutor, extra string, arg int64) ([]dominio.PagoTransferenciaManual, error) {
	return pagosAMano(ctx, q, "p.medio IN ('TRANSFERENCIA', 'QR', 'TARJETA') AND "+extra, arg)
}

func pagosAMano(ctx context.Context, q db.Ejecutor, extra string, arg int64) ([]dominio.PagoTransferenciaManual, error) {
	filas, err := q.QueryContext(ctx, `SELECT p.id, p.cuenta_cobro_id, p.monto_centavos, p.created_at,
			COALESCE((SELECT v.fecha_hora FROM venta v WHERE v.id = p.venta_id AND v.origen = 'CONTINGENCIA'),
				(SELECT MIN(i.created_at) FROM intento_cobro i WHERE i.venta_id = p.venta_id), p.created_at),
			EXISTS (SELECT 1 FROM transferencia_a_elegir t WHERE t.pago_id = p.id AND t.ninguna_en IS NOT NULL),
			p.movimiento_cc_id IS NOT NULL, COALESCE(p.venta_id, 0),
			(SELECT v.created_at FROM venta v WHERE v.id = p.venta_id),
			EXISTS (SELECT 1 FROM transferencia_a_elegir t WHERE t.pago_id = p.id AND t.ninguna_en IS NULL),
			EXISTS (SELECT 1 FROM venta v WHERE v.id = p.venta_id AND v.origen = 'CONTINGENCIA'), p.medio,
			EXISTS (SELECT 1 FROM pago_sin_union u WHERE u.pago_id = p.id)
		FROM pago p
		WHERE (p.venta_id IS NOT NULL OR p.movimiento_cc_id IS NOT NULL) AND p.devolucion_id IS NULL AND p.aprobado_manual = 1
		AND p.estado = 'APROBADO' AND p.id_externo IS NULL AND p.cuenta_cobro_id IS NOT NULL
		AND NOT EXISTS (SELECT 1 FROM anulacion_cobro_cc n WHERE n.pago_id = p.id) AND `+extra+` ORDER BY p.id`, arg)
	if err != nil {
		return nil, fmt.Errorf("listar transferencias manuales pendientes: %w", err)
	}
	defer filas.Close()
	var out []dominio.PagoTransferenciaManual
	for filas.Next() {
		var (
			p            dominio.PagoTransferenciaManual
			monto        int64
			creado, inic string
			venta        sql.NullString
		)
		if err := filas.Scan(&p.ID, &p.CuentaCobroID, &monto, &creado, &inic, &p.SinCobro, &p.DeCuenta, &p.VentaID, &venta, &p.Esperando, &p.SinSistema, &p.Medio, &p.NoSeUneSolo); err != nil {
			return nil, fmt.Errorf("leer transferencia manual: %w", err)
		}
		p.Monto = dinero.Centavos(monto)
		if p.CreadoEn, err = db.LeerFecha(creado); err != nil {
			return nil, err
		}
		if p.InicioCobro, err = db.LeerFecha(inic); err != nil {
			return nil, err
		}
		if venta.Valid {
			if p.InicioVenta, err = db.LeerFecha(venta.String); err != nil {
				return nil, err
			}
		}
		out = append(out, p)
	}
	return out, filas.Err()
}

// cobrosSinVinculo lista los cobros Recibido o ARevisar de la cuenta sin pago y fuera de un
// tramo integrado ya aprobado (ese pago es de su venta, RN-12).
// Solo trae los que por fecha pueden ser de alguno de los pagos: los facturados sin venta quedan para siempre.
func (r *Repositorio) cobrosSinVinculo(ctx context.Context, q db.Ejecutor, cuentaID int64, pagos []dominio.PagoTransferenciaManual, v dominio.VentanaVinculo) ([]dominio.CobroRecibido, error) {
	if len(pagos) == 0 {
		return nil, nil
	}
	// desdeDe: en una venta se traen los cobros desde que se creó el ticket; en un cobro de cuenta manda v.
	desdeDe := func(p dominio.PagoTransferenciaManual) time.Time {
		if p.DeCuenta {
			return p.InicioCobro.Add(-v.Antes)
		}
		return p.InicioCobro.Add(-p.VentanaParaElegir(v).Antes)
	}
	desde, hasta := desdeDe(pagos[0]), pagos[0].HastaCuando(v)
	montos := make([]int64, 0, len(pagos))
	for _, p := range pagos {
		montos = append(montos, int64(p.Monto))
	}
	montosJSON, err := json.Marshal(montos)
	if err != nil {
		return nil, err
	}
	for _, p := range pagos[1:] {
		if d := desdeDe(p); d.Before(desde) {
			desde = d
		}
		if h := p.HastaCuando(v); h.After(hasta) {
			hasta = h
		}
	}
	pedidos, err := facturasPedidas(ctx, q)
	if err != nil {
		return nil, err
	}
	filas, err := q.QueryContext(ctx, `SELECT `+columnasCobroRecibido+`
		FROM cobro_recibido cr JOIN cuenta_cobro cc ON cc.id = cr.cuenta_cobro_id
		`+joinFacturaCobro+`
		WHERE cr.cuenta_cobro_id = ? AND cr.fecha_pago BETWEEN ? AND ? AND cr.monto_centavos IN (SELECT value FROM json_each(?)) AND cr.pago_id IS NULL AND cr.estado IN ('Recibido', 'ARevisar', 'AFacturar')
		AND NOT EXISTS (SELECT 1 FROM intento_cobro i WHERE i.estado = 'Aprobado'
			AND CAST(json_extract(i.respuesta_json, '$.`+dominio.ClaveRespuestaIDExterno+`') AS TEXT) = cr.id_externo)
		AND NOT EXISTS (SELECT 1 FROM intento_cobro_cc i WHERE i.estado = 'Aprobado'
			AND CAST(json_extract(i.respuesta_json, '$.`+dominio.ClaveRespuestaIDExterno+`') AS TEXT) = cr.id_externo)
		AND NOT EXISTS (SELECT 1 FROM pago p WHERE p.id_externo = cr.id_externo)
		ORDER BY cr.id`, cuentaID, db.Fecha(desde), db.Fecha(hasta), string(montosJSON))
	if err != nil {
		return nil, fmt.Errorf("listar cobros sin vínculo: %w", err)
	}
	defer filas.Close()
	var out []dominio.CobroRecibido
	for filas.Next() {
		c, err := leerCobroRecibido(filas.Scan)
		if err != nil {
			return nil, fmt.Errorf("leer cobro recibido: %w", err)
		}
		manual, pedida := pedidos[c.ID]
		c.FacturaPedida = pedida && manual
		c.FacturaEnCola = pedida && c.Estado == dominio.CobroRecibidoRecibido
		out = append(out, c)
	}
	return out, filas.Err()
}

// facturasPedidas son los cobros con una factura pedida que el worker todavía no procesó; true si la pidió una persona
// («Facturar»), que el worker acepta aunque el cobro esté ARevisar.
func facturasPedidas(ctx context.Context, q db.Ejecutor) (map[int64]bool, error) {
	filas, err := q.QueryContext(ctx, `SELECT json_extract(payload_json, '$.cobro_recibido_id'), COALESCE(json_extract(payload_json, '$.manual'), 0) FROM outbox
		WHERE estado <> 'PROCESADO' AND evento = 'CobroRecibidoFacturacionPedida'`)
	if err != nil {
		return nil, fmt.Errorf("listar los cobros por facturar: %w", err)
	}
	defer filas.Close()
	out := map[int64]bool{}
	for filas.Next() {
		var (
			id     int64
			manual bool
		)
		if err := filas.Scan(&id, &manual); err != nil {
			return nil, err
		}
		out[id] = out[id] || manual
	}
	return out, filas.Err()
}

// CobroAbiertoPara dice si hay una espera de transferencia de cuenta corriente, o un intento de transferencia de
// una venta sin terminar, que puede ser el cobro (misma cuenta y monto, dentro de la ventana).
// Con topeEspera la espera cuenta mientras siga abierta, hasta ese tiempo después de abrirla y no solo en la ventana de
// RN-03: la transferencia de una deuda puede llegar tarde y se confirma con «Buscar de nuevo» (N-02). Con 0, solo la ventana.
func (*Repositorio) CobroAbiertoPara(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, fecha time.Time, antes, topeEspera time.Duration) (bool, error) {
	var hay bool
	err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM espera_transferencia_cc WHERE estado = 'EsperandoPago'
			AND cuenta_cobro_id = ?1 AND monto_centavos = ?2 AND desde <= ?3 AND (vence_en >= ?3 OR created_at >= ?5))
		OR EXISTS (SELECT 1 FROM intento_cobro WHERE estado IN ('Creado', 'EsperandoPago', 'Timeout') AND medio = 'TRANSFERENCIA'
			AND cuenta_cobro_id = ?1 AND monto_centavos = ?2 AND created_at <= ?4)`,
		cuentaID, int64(monto), db.Fecha(fecha), db.Fecha(fecha.Add(antes)), db.Fecha(fecha.Add(-topeEspera))).Scan(&hay)
	if err != nil {
		return false, fmt.Errorf("buscar cobros abiertos de la cuenta %d: %w", cuentaID, err)
	}
	return hay, nil
}

// VincularCobroRecibido anota el ID externo en el PAGO manual (una vez) y el
// pago_id en el cobro, que pasa a ARevisar. Todo en la transacción del llamador.
func (*Repositorio) VincularCobroRecibido(ctx context.Context, tx db.Ejecutor, pagoID, cobroID int64, idExterno string) error {
	res, err := tx.ExecContext(ctx, `UPDATE pago SET id_externo = ? WHERE id = ? AND aprobado_manual = 1 AND id_externo IS NULL`, idExterno, pagoID)
	if err != nil {
		return fmt.Errorf("vincular pago %d: %w", pagoID, err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return fmt.Errorf("vincular pago %d: ya tiene ID externo", pagoID)
	}
	// Un cobro AFacturar es final (7.4): conserva el estado y solo anota el vínculo (RN-23.3).
	res, err = tx.ExecContext(ctx, `UPDATE cobro_recibido SET pago_id = ?,
		estado = CASE WHEN estado = 'AFacturar' THEN 'AFacturar' ELSE 'ARevisar' END
		WHERE id = ? AND pago_id IS NULL AND estado IN ('Recibido', 'ARevisar', 'AFacturar')`, pagoID, cobroID)
	if err != nil {
		return fmt.Errorf("vincular cobro %d: %w", cobroID, err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return fmt.Errorf("vincular cobro %d: ya no está disponible", cobroID)
	}
	return nil
}

// MarcarCobrosARevisar pasa a ARevisar los cobros Recibido indicados.
func (*Repositorio) MarcarCobrosARevisar(ctx context.Context, tx db.Ejecutor, ids []int64) error {
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `UPDATE cobro_recibido SET estado = 'ARevisar' WHERE id = ? AND estado = 'Recibido'`, id); err != nil {
			return fmt.Errorf("marcar cobro %d a revisar: %w", id, err)
		}
	}
	return nil
}

// AplicarVinculos empareja todos los PAGO manuales pendientes de la cuenta con
// los cobros sin vínculo y aplica el resultado (sentido a: llegó el cobro).
func (r *Repositorio) AplicarVinculos(ctx context.Context, tx db.Ejecutor, cuentaID int64, v dominio.VentanaVinculo) (dominio.ResultadoVinculo, error) {
	pagos, err := r.PagosTransferenciaManualPendientes(ctx, tx, cuentaID)
	if err != nil || len(pagos) == 0 {
		return dominio.ResultadoVinculo{}, err
	}
	cobros, err := r.cobrosSinVinculo(ctx, tx, cuentaID, pagos, v)
	if err != nil {
		return dominio.ResultadoVinculo{}, err
	}
	return r.aplicar(ctx, tx, pagos, cobros, v)
}

func (r *Repositorio) aplicar(ctx context.Context, tx db.Ejecutor, pagos []dominio.PagoTransferenciaManual, cobros []dominio.CobroRecibido, v dominio.VentanaVinculo) (dominio.ResultadoVinculo, error) {
	res := dominio.EmparejarTransferenciaManual(pagos, cobros, v)
	porID := make(map[int64]dominio.CobroRecibido, len(cobros))
	for _, c := range cobros {
		porID[c.ID] = c
	}
	var err error
	if res.Pares, err = r.sinLosQueOtroEspera(ctx, tx, res.Pares, v); err != nil {
		return dominio.ResultadoVinculo{}, err
	}
	if res.Pares, err = r.sinLosDisputados(ctx, tx, res.Pares, pagos, porID, v, nil); err != nil {
		return dominio.ResultadoVinculo{}, err
	}
	for _, par := range res.Pares {
		if err := r.VincularCobroRecibido(ctx, tx, par.PagoID, par.CobroID, porID[par.CobroID].IDExterno); err != nil {
			return dominio.ResultadoVinculo{}, err
		}
	}
	return res, r.MarcarCobrosARevisar(ctx, tx, res.ARevisar)
}

// sinLosQueOtroEspera quita los pares cuyo cobro es candidato de otro pago que espera elección, de cualquier cuenta:
// unirlo solo soltaría a ese pago sin el PIN del Dueño y podrían salir dos facturas (ADR 0084, 0114).
func (r *Repositorio) sinLosQueOtroEspera(ctx context.Context, q db.Ejecutor, pares []dominio.ParVinculo, v dominio.VentanaVinculo) ([]dominio.ParVinculo, error) {
	if len(pares) == 0 {
		return pares, nil
	}
	abiertas, err := r.TransferenciasAElegir(ctx, q, v)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(pares, func(par dominio.ParVinculo) bool {
		return slices.ContainsFunc(abiertas, func(t dominio.TransferenciaAElegir) bool {
			return t.PagoID != par.PagoID && slices.ContainsFunc(t.Candidatos, func(c dominio.CobroRecibido) bool { return c.ID == par.CobroID })
		})
	}), nil
}

// VincularTransferenciaManual busca el cobro de un PAGO manual recién creado
// (sentido b: el cobro llegó antes) y aplica el resultado.
func (r *Repositorio) VincularTransferenciaManual(ctx context.Context, tx db.Ejecutor, pagoID int64, v dominio.VentanaVinculo) (dominio.ResultadoVinculo, error) {
	var cuentaID sql.NullInt64
	if err := tx.QueryRowContext(ctx, "SELECT cuenta_cobro_id FROM pago WHERE id = ?", pagoID).Scan(&cuentaID); err != nil {
		return dominio.ResultadoVinculo{}, fmt.Errorf("leer pago %d: %w", pagoID, err)
	}
	if !cuentaID.Valid {
		return dominio.ResultadoVinculo{}, nil
	}
	res, unido, elegir, err := r.vincularPorVentana(ctx, tx, pagoID, cuentaID.Int64, v)
	if err != nil || unido {
		return res, err
	}
	// Cualquier pago digital anotado a mano puede ser un cobro ya facturado, de cualquier cuenta (ADR 0114).
	nuevos, err := pagosDigitalesAMano(ctx, tx, "p.id = ?", pagoID)
	if err != nil || len(nuevos) == 0 {
		return res, err
	}
	if !elegir {
		facturados, err := r.cobrosYaFacturados(ctx, tx, nuevos[0], v)
		if err != nil || len(facturados) == 0 {
			return res, err
		}
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO transferencia_a_elegir (pago_id, created_at) VALUES (?, ?)", pagoID, db.Fecha(nuevos[0].CreadoEn)); err != nil {
		return dominio.ResultadoVinculo{}, fmt.Errorf("retener la factura del pago %d: %w", pagoID, err)
	}
	res.HayQueElegir = true
	return res, nil
}

// vincularPorVentana empareja una transferencia recién anotada por cuenta, monto y hora; elegir: no se unió y en su cuenta
// hay un cobro por el que no se puede facturar sin preguntar.
func (r *Repositorio) vincularPorVentana(ctx context.Context, tx db.Ejecutor, pagoID, cuentaID int64, v dominio.VentanaVinculo) (res dominio.ResultadoVinculo, unido, elegir bool, err error) {
	pagos, err := pagosPendientes(ctx, tx, "p.id = ?", pagoID)
	if err != nil || len(pagos) == 0 {
		return res, false, false, err
	}
	nuevo := pagos[0]
	// Los que esperan que se elija compiten por los mismos cobros: el pago nuevo no les puede sacar uno.
	esperan, err := pagosPendientes(ctx, tx, transferenciaSinResolver+" AND p.cuenta_cobro_id = ?", cuentaID)
	if err != nil {
		return res, false, false, err
	}
	pagos = append(pagos, esperan...)
	cobros, err := r.cobrosSinVinculo(ctx, tx, cuentaID, pagos, v)
	if err != nil {
		return res, false, false, err
	}
	res, err = r.aplicar(ctx, tx, pagos, cobros, v)
	if err != nil || slices.ContainsFunc(res.Pares, func(p dominio.ParVinculo) bool { return p.PagoID == nuevo.ID }) {
		return res, err == nil, false, err
	}
	// No se unió solo: ¿puede ser una transferencia de los últimos días? (propuesta 0072)
	if cobros, err = r.cobrosSinVinculo(ctx, tx, cuentaID, []dominio.PagoTransferenciaManual{nuevo}, nuevo.VentanaParaElegir(v)); err != nil {
		return res, false, false, err
	}
	return res, false, dominio.HayQueElegir(nuevo, cobros, v), nil
}

// cobrosYaFacturados son los cobros sin venta, de cualquier cuenta y por el mismo monto, de los 7 días anteriores al pago
// que ya tienen una factura vigente o pedida.
func (r *Repositorio) cobrosYaFacturados(ctx context.Context, q db.Ejecutor, p dominio.PagoTransferenciaManual, v dominio.VentanaVinculo) ([]dominio.CobroRecibido, error) {
	if p.SinCobro {
		return nil, nil
	}
	pedidas, err := facturasPedidas(ctx, q)
	if err != nil {
		return nil, err
	}
	desde := p.CreadoEn
	if p.SinSistema { // se pudo pasar varios días después de venderla
		desde = p.InicioCobro
	}
	filas, err := q.QueryContext(ctx, `SELECT `+columnasCobroRecibido+`
		FROM cobro_recibido cr JOIN cuenta_cobro cc ON cc.id = cr.cuenta_cobro_id
		`+joinFacturaCobro+`
		WHERE cr.monto_centavos = ?1 AND cr.fecha_pago BETWEEN ?2 AND ?3 AND cr.pago_id IS NULL
			AND cr.estado IN ('Recibido', 'ARevisar', 'AFacturar')
			AND (EXISTS (SELECT 1 FROM comprobante_fiscal f WHERE f.cobro_recibido_id = cr.id AND f.tipo_cbte = 11
					AND f.estado NOT IN ('Descartado', 'AnuladaConNC'))
				OR EXISTS (SELECT 1 FROM outbox o WHERE o.estado <> 'PROCESADO' AND o.evento = 'CobroRecibidoFacturacionPedida'
					AND json_extract(o.payload_json, '$.cobro_recibido_id') = cr.id
					-- La automática de un cobro a revisar no sale.
					AND (cr.estado = 'Recibido' OR json_extract(o.payload_json, '$.manual') = 1)))
			AND NOT EXISTS (SELECT 1 FROM intento_cobro i WHERE i.estado = 'Aprobado'
				AND CAST(json_extract(i.respuesta_json, '$.`+dominio.ClaveRespuestaIDExterno+`') AS TEXT) = cr.id_externo)
			AND NOT EXISTS (SELECT 1 FROM intento_cobro_cc i WHERE i.estado = 'Aprobado'
				AND CAST(json_extract(i.respuesta_json, '$.`+dominio.ClaveRespuestaIDExterno+`') AS TEXT) = cr.id_externo)
			AND NOT EXISTS (SELECT 1 FROM pago p WHERE p.id_externo = cr.id_externo)
		ORDER BY cr.id`, int64(p.Monto), db.Fecha(desde.Add(-dominio.AntesParaElegir)), db.Fecha(p.CreadoEn.Add(v.Despues)))
	if err != nil {
		return nil, fmt.Errorf("listar cobros ya facturados: %w", err)
	}
	defer filas.Close()
	var out []dominio.CobroRecibido
	for filas.Next() {
		c, err := leerCobroRecibido(filas.Scan)
		if err != nil {
			return nil, fmt.Errorf("leer cobro recibido: %w", err)
		}
		manual, pedida := pedidas[c.ID]
		c.FacturaPedida = pedida && manual
		c.FacturaEnCola = pedida && c.Estado == dominio.CobroRecibidoRecibido
		out = append(out, c)
	}
	return out, filas.Err()
}

// PagoPorElegir: ver servicio.PagoPorElegir.
func (r *Repositorio) PagoPorElegir(ctx context.Context, q db.Ejecutor, pagoID int64, v dominio.VentanaVinculo) (bool, error) {
	pagos, err := pagosDigitalesAMano(ctx, q, "p.id = ?", pagoID)
	if err != nil || len(pagos) == 0 {
		return false, err
	}
	if pagos[0].Esperando {
		return true, nil
	}
	cobros, err := r.cobrosYaFacturados(ctx, q, pagos[0], v)
	return len(cobros) > 0, err
}

const transferenciaSinResolver = "p.id IN (SELECT t.pago_id FROM transferencia_a_elegir t WHERE t.ninguna_en IS NULL)"

// TransferenciasAElegir lista los pagos que esperan que se elija su cobro recibido, con los candidatos.
func (r *Repositorio) TransferenciasAElegir(ctx context.Context, q db.Ejecutor, v dominio.VentanaVinculo) ([]dominio.TransferenciaAElegir, error) {
	pagos, err := pagosDigitalesAMano(ctx, q, transferenciaSinResolver+" AND 0 = ?", 0)
	if err != nil {
		return nil, err
	}
	out := make([]dominio.TransferenciaAElegir, 0, len(pagos))
	for _, p := range pagos {
		cobros, err := r.cobrosSinVinculo(ctx, q, p.CuentaCobroID, []dominio.PagoTransferenciaManual{p}, p.VentanaParaElegir(v))
		if err != nil {
			return nil, err
		}
		t := dominio.TransferenciaAElegir{PagoID: p.ID, CuentaCobroID: p.CuentaCobroID, Monto: p.Monto, CreadoEn: p.CreadoEn, SinSistema: p.SinSistema}
		var venta, ticket sql.NullInt64
		if err := q.QueryRowContext(ctx, `SELECT p.venta_id, v.numero_ticket, COALESCE(cl.nombre, ''), cc.nombre FROM pago p
			JOIN cuenta_cobro cc ON cc.id = p.cuenta_cobro_id
			LEFT JOIN venta v ON v.id = p.venta_id
			LEFT JOIN movimiento_cc m ON m.id = p.movimiento_cc_id
			LEFT JOIN cliente cl ON cl.id = m.cliente_id
			WHERE p.id = ?`, p.ID).Scan(&venta, &ticket, &t.Cliente, &t.CuentaNombre); err != nil {
			return nil, fmt.Errorf("leer el pago %d a elegir: %w", p.ID, err)
		}
		if venta.Valid {
			t.VentaID, t.NumeroTicket = &venta.Int64, &ticket.Int64
		}
		for _, c := range cobros {
			if p.EsCandidato(c, p.VentanaParaElegir(v)) {
				t.Candidatos = append(t.Candidatos, c)
			}
		}
		facturados, err := r.cobrosYaFacturados(ctx, q, p, v)
		if err != nil {
			return nil, err
		}
		for _, c := range facturados {
			if !slices.ContainsFunc(t.Candidatos, func(x dominio.CobroRecibido) bool { return x.ID == c.ID }) {
				t.Candidatos = append(t.Candidatos, c)
			}
		}
		out = append(out, t)
	}
	return out, nil
}

// MarcarSinCobro anota que el pago no es ninguno de los cobros facturados: su factura sale.
func (*Repositorio) MarcarSinCobro(ctx context.Context, tx db.Ejecutor, pagoID int64, ahora time.Time) error {
	if _, err := tx.ExecContext(ctx, "UPDATE transferencia_a_elegir SET ninguna_en = ? WHERE pago_id = ?", db.Fecha(ahora), pagoID); err != nil {
		return fmt.Errorf("resolver el pago %d: %w", pagoID, err)
	}
	return nil
}

// AnotarCobroRecibidoIntegrado anota solo el pago_id en el cobro cuyo
// id_externo es el del PAGO; no toca el estado (RN-12, RN-23).
func (*Repositorio) AnotarCobroRecibidoIntegrado(ctx context.Context, tx db.Ejecutor, pagoID int64) (bool, error) {
	res, err := tx.ExecContext(ctx, `UPDATE cobro_recibido SET pago_id = ? WHERE pago_id IS NULL
		AND id_externo = (SELECT id_externo FROM pago WHERE id = ?)`, pagoID, pagoID)
	if err != nil {
		return false, fmt.Errorf("anotar cobro recibido integrado: %w", err)
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// ObtenerCobroRecibido lee un cobro recibido por ID.
func (r *Repositorio) ObtenerCobroRecibido(ctx context.Context, q db.Ejecutor, id int64) (dominio.CobroRecibido, bool, error) {
	return r.cobroRecibidoPorWhere(ctx, q, "cr.id = ?", id)
}

// CambiarEstadoCobro pasa un cobro de un estado esperado a otro (7.4); false si ya no estaba en el esperado.
func (*Repositorio) CambiarEstadoCobro(ctx context.Context, tx db.Ejecutor, id int64, desde, hacia dominio.EstadoCobroRecibido) (bool, error) {
	res, err := tx.ExecContext(ctx, `UPDATE cobro_recibido SET estado = ? WHERE id = ? AND estado = ?`, string(hacia), id, string(desde))
	if err != nil {
		return false, fmt.Errorf("cambiar estado del cobro %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// ConfigurarFacturacionCuenta guarda la facturación automática de una cuenta MP (RF-81).
// desde y rubro nulos conservan lo guardado.
func (r *Repositorio) ConfigurarFacturacionCuenta(ctx context.Context, tx db.Ejecutor, id int64, activo bool, desde *time.Time, rubroID *int64, ahora time.Time) (dominio.CuentaCobro, error) {
	var d, ru any
	if desde != nil {
		d = db.Fecha(desde.UTC().Truncate(time.Millisecond))
	}
	if rubroID != nil {
		ru = *rubroID
	}
	return r.cambiarMP(ctx, tx, id, `UPDATE cuenta_cobro
		SET facturar_automatico = ?, facturar_desde = COALESCE(?, facturar_desde), rubro_id = COALESCE(?, rubro_id), updated_at = ?
		WHERE id = ? AND activo = 1 AND tipo = 'MP'`,
		boolInt(activo), d, ru, db.Fecha(ahora.UTC().Truncate(time.Millisecond)), id)
}

// RubroHabilitado informa si el CUIT puede facturar el rubro: sin filas en CUIT_RUBRO factura todos (RF-54).
func (*Repositorio) RubroHabilitado(ctx context.Context, q db.Ejecutor, cuit string, rubroID int64) (bool, error) {
	var hay, esta int
	if err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM cuit_rubro WHERE cuit = ?),
		EXISTS (SELECT 1 FROM cuit_rubro WHERE cuit = ? AND rubro_id = ?)`, cuit, cuit, rubroID).Scan(&hay, &esta); err != nil {
		return false, fmt.Errorf("leer rubros del CUIT: %w", err)
	}
	return hay == 0 || esta == 1, nil
}

// RubroExiste informa si el rubro existe y no está dado de baja.
func (*Repositorio) RubroExiste(ctx context.Context, q db.Ejecutor, rubroID int64) (bool, error) {
	return existe(ctx, q, `SELECT 1 FROM rubro WHERE id = ? AND deleted_at IS NULL`, rubroID)
}

// comisionNull convierte la comisión real opcional en NULL o centavos.
func comisionNull(c *dinero.Centavos) sql.NullInt64 {
	if c == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*c), Valid: true}
}
