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
	cr.fecha_pago, cr.tipo, cr.estado, cr.pago_id, cr.e2e_fin, cr.created_at`

func leerCobroRecibido(scan func(...any) error) (dominio.CobroRecibido, error) {
	var (
		c              dominio.CobroRecibido
		monto          int64
		fechaPago, cre string
		tipo, estado   string
		pagoID         sql.NullInt64
		e2e            sql.NullString
	)
	if err := scan(&c.ID, &c.CuentaCobroID, &c.CuentaNombre, &c.IDExterno, &monto,
		&fechaPago, &tipo, &estado, &pagoID, &e2e, &cre); err != nil {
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
