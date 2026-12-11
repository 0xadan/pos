package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

const columnasCobroRecibido = `cr.id, cr.cuenta_cobro_id, cc.nombre, cr.id_externo, cr.monto_centavos,
	cr.fecha_pago, cr.tipo, cr.estado, cr.pago_id, cr.e2e_fin, cr.created_at,
	(SELECT v.numero_ticket FROM pago p JOIN venta v ON v.id = p.venta_id WHERE p.id = cr.pago_id)`

func leerCobroRecibido(scan func(...any) error) (dominio.CobroRecibido, error) {
	var (
		c              dominio.CobroRecibido
		monto          int64
		fechaPago, cre string
		tipo, estado   string
		pagoID         sql.NullInt64
		e2e            sql.NullString
		ticket         sql.NullInt64
	)
	if err := scan(&c.ID, &c.CuentaCobroID, &c.CuentaNombre, &c.IDExterno, &monto,
		&fechaPago, &tipo, &estado, &pagoID, &e2e, &cre, &ticket); err != nil {
		return dominio.CobroRecibido{}, err
	}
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
		INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, pago_id, e2e_fin, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.CuentaCobroID, c.IDExterno, int64(c.Monto),
		db.Fecha(c.FechaPago.UTC().Truncate(time.Millisecond)),
		string(c.Tipo), string(c.Estado), c.PagoID, e2e,
		db.Fecha(c.CreatedAt.UTC().Truncate(time.Millisecond)),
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

// PagoDeIntentoCaja informa si external_reference o mp_order_id corresponde a una orden de caja.
func (*Repositorio) PagoDeIntentoCaja(ctx context.Context, q db.Ejecutor, externalRef, orderID string) (bool, error) {
	switch {
	case externalRef != "" && orderID != "":
		var hay bool
		err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM intento_cobro WHERE external_reference = ? OR mp_order_id = ?)`,
			externalRef, orderID).Scan(&hay)
		return hay, err
	case externalRef != "":
		return existe(ctx, q, `SELECT 1 FROM intento_cobro WHERE external_reference = ?`, externalRef)
	case orderID != "":
		return existe(ctx, q, `SELECT 1 FROM intento_cobro WHERE mp_order_id = ?`, orderID)
	default:
		return false, nil
	}
}

// GuardarConsultaCobros persiste el resultado de la consulta de cobros recibidos;
// conserva ultima_consulta_en intacta ante SIN_CONEXION o TOKEN_RECHAZADO.
func (*Repositorio) GuardarConsultaCobros(ctx context.Context, tx db.Ejecutor, cuentaID int64, estado dominio.EstadoConsultaCobros, intentoEn time.Time) error {
	if !estado.Valido() {
		return fmt.Errorf("estado de consulta inválido: %q", estado)
	}
	intentoStr := db.Fecha(intentoEn.UTC().Truncate(time.Millisecond))
	var ultima any
	if estado == dominio.ConsultaCobrosOK {
		ultima = intentoStr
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
		SELECT cc.id, cc.nombre, cc.ver_cobros, cc.sonido_cobros,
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
			ultima      sql.NullString
			ultimo, est string
		)
		if err := filas.Scan(&e.CuentaCobroID, &e.CuentaNombre, &ver, &sonido, &ultima, &ultimo, &est); err != nil {
			return nil, fmt.Errorf("leer estado de consulta de cobros: %w", err)
		}
		e.VerCobros = ver == 1
		e.SonidoCobros = sonido == 1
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
func (r *Repositorio) ConfigurarCobrosCuenta(ctx context.Context, tx db.Ejecutor, id int64, verCobros, sonidoCobros bool, ahora time.Time) (dominio.CuentaCobro, error) {
	return r.cambiarMP(ctx, tx, id, `UPDATE cuenta_cobro
		SET ver_cobros = ?, sonido_cobros = ?, updated_at = ?
		WHERE id = ? AND activo = 1 AND tipo = 'MP'`,
		boolInt(verCobros), boolInt(sonidoCobros), db.Fecha(ahora.UTC().Truncate(time.Millisecond)), id)
}

// PagosTransferenciaManualPendientes lista los PAGO de venta por transferencia
// pasados a mano y sin id_externo de la cuenta. El inicio es el primer intento
// de la venta o, si no hubo, el propio pago (RN-03).
func (*Repositorio) PagosTransferenciaManualPendientes(ctx context.Context, q db.Ejecutor, cuentaID int64) ([]dominio.PagoTransferenciaManual, error) {
	return pagosPendientes(ctx, q, "p.cuenta_cobro_id = ?", cuentaID)
}

func pagosPendientes(ctx context.Context, q db.Ejecutor, extra string, arg int64) ([]dominio.PagoTransferenciaManual, error) {
	filas, err := q.QueryContext(ctx, `SELECT p.id, p.cuenta_cobro_id, p.monto_centavos, p.created_at,
			COALESCE((SELECT MIN(i.created_at) FROM intento_cobro i WHERE i.venta_id = p.venta_id), p.created_at)
		FROM pago p
		WHERE p.venta_id IS NOT NULL AND p.medio = 'TRANSFERENCIA' AND p.aprobado_manual = 1
		AND p.estado = 'APROBADO' AND p.id_externo IS NULL AND p.cuenta_cobro_id IS NOT NULL AND `+extra+` ORDER BY p.id`, arg)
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
		)
		if err := filas.Scan(&p.ID, &p.CuentaCobroID, &monto, &creado, &inic); err != nil {
			return nil, fmt.Errorf("leer transferencia manual: %w", err)
		}
		p.Monto = dinero.Centavos(monto)
		if p.CreadoEn, err = db.LeerFecha(creado); err != nil {
			return nil, err
		}
		if p.InicioCobro, err = db.LeerFecha(inic); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, filas.Err()
}

// cobrosSinVinculo lista los cobros Recibido o ARevisar de la cuenta sin pago y fuera de un
// tramo integrado ya aprobado (ese pago es de su venta, RN-12).
func (r *Repositorio) cobrosSinVinculo(ctx context.Context, q db.Ejecutor, cuentaID int64) ([]dominio.CobroRecibido, error) {
	filas, err := q.QueryContext(ctx, `SELECT `+columnasCobroRecibido+`
		FROM cobro_recibido cr JOIN cuenta_cobro cc ON cc.id = cr.cuenta_cobro_id
		WHERE cr.cuenta_cobro_id = ? AND cr.pago_id IS NULL AND cr.estado IN ('Recibido', 'ARevisar')
		AND NOT EXISTS (SELECT 1 FROM intento_cobro i WHERE i.estado = 'Aprobado'
			AND CAST(json_extract(i.respuesta_json, '$.`+dominio.ClaveRespuestaIDExterno+`') AS TEXT) = cr.id_externo)
		AND NOT EXISTS (SELECT 1 FROM pago p WHERE p.id_externo = cr.id_externo)
		ORDER BY cr.id`, cuentaID)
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
		out = append(out, c)
	}
	return out, filas.Err()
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
	res, err = tx.ExecContext(ctx, `UPDATE cobro_recibido SET pago_id = ?, estado = 'ARevisar'
		WHERE id = ? AND pago_id IS NULL AND estado IN ('Recibido', 'ARevisar')`, pagoID, cobroID)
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
	cobros, err := r.cobrosSinVinculo(ctx, tx, cuentaID)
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
	for _, par := range res.Pares {
		if err := r.VincularCobroRecibido(ctx, tx, par.PagoID, par.CobroID, porID[par.CobroID].IDExterno); err != nil {
			return dominio.ResultadoVinculo{}, err
		}
	}
	return res, r.MarcarCobrosARevisar(ctx, tx, res.ARevisar)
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
	pagos, err := pagosPendientes(ctx, tx, "p.id = ?", pagoID)
	if err != nil || len(pagos) == 0 {
		return dominio.ResultadoVinculo{}, err
	}
	cobros, err := r.cobrosSinVinculo(ctx, tx, cuentaID.Int64)
	if err != nil {
		return dominio.ResultadoVinculo{}, err
	}
	return r.aplicar(ctx, tx, pagos, cobros, v)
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
