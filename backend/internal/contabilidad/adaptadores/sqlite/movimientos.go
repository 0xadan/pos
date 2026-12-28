package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// InsertarMovimiento agrega un movimiento de caja (solo agregado, 0008). El
// trigger movimiento_caja_turno_abierto rechaza un turno que no está ABIERTO.
func (*Repositorio) InsertarMovimiento(ctx context.Context, q db.Ejecutor, m dominio.MovimientoCaja) (int64, error) {
	var concepto any
	if m.Concepto != nil {
		concepto = *m.Concepto
	}
	r, err := q.ExecContext(ctx, `INSERT INTO movimiento_caja
		(turno_id, usuario_id, tipo, proveedor_id, monto_centavos, concepto, fecha_hora, created_at, clave_solicitud)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.TurnoID, m.UsuarioID, string(m.Tipo), int64Ptr(m.ProveedorID), int64(m.MontoCentavos), concepto,
		db.Fecha(m.FechaHora), db.Fecha(m.CreatedAt), textoPtr(m.ClaveSolicitud))
	if err != nil {
		return 0, fmt.Errorf("guardar el movimiento de caja: %w", err)
	}
	return r.LastInsertId()
}

// ProveedorActivo devuelve el nombre del proveedor si está activo y sin baja.
// Lee proveedor (solo lectura) sin depender del módulo catálogo.
func (*Repositorio) ProveedorActivo(ctx context.Context, q db.Ejecutor, id int64) (string, error) {
	var nombre string
	err := q.QueryRowContext(ctx, `SELECT nombre FROM proveedor
		WHERE id = ? AND activo = 1 AND deleted_at IS NULL`, id).Scan(&nombre)
	if errors.Is(err, sql.ErrNoRows) {
		return "", dominio.ErrProveedorInvalido
	}
	if err != nil {
		return "", fmt.Errorf("leer el proveedor %d: %w", id, err)
	}
	return nombre, nil
}

const selectMovimiento = `SELECT m.id, m.turno_id, m.usuario_id, m.tipo, m.proveedor_id, m.monto_centavos,
	m.concepto, m.fecha_hora, m.created_at, p.nombre, u.nombre
	FROM movimiento_caja m
	JOIN usuario u ON u.id = m.usuario_id
	LEFT JOIN proveedor p ON p.id = m.proveedor_id`

func escanearMovimiento(s escaner) (dominio.DetalleMovimiento, error) {
	var (
		d                dominio.DetalleMovimiento
		tipo             string
		prov             sql.NullInt64
		monto            int64
		concepto, nomPro sql.NullString
		fecha, creado    string
	)
	if err := s.Scan(&d.ID, &d.TurnoID, &d.UsuarioID, &tipo, &prov, &monto, &concepto, &fecha, &creado, &nomPro, &d.UsuarioNombre); err != nil {
		return dominio.DetalleMovimiento{}, err
	}
	d.Tipo = dominio.TipoMovimiento(tipo)
	d.ProveedorID = int64Nulo(prov)
	d.MontoCentavos = dinero.Centavos(monto)
	if concepto.Valid {
		d.Concepto = &concepto.String
	}
	if nomPro.Valid {
		d.ProveedorNombre = &nomPro.String
	}
	var err error
	if d.FechaHora, err = db.LeerFecha(fecha); err != nil {
		return dominio.DetalleMovimiento{}, fmt.Errorf("movimiento %d fecha_hora: %w", d.ID, err)
	}
	if d.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return dominio.DetalleMovimiento{}, fmt.Errorf("movimiento %d created_at: %w", d.ID, err)
	}
	return d, nil
}

// ObtenerMovimiento devuelve un movimiento con los nombres de proveedor y usuario.
func (*Repositorio) ObtenerMovimiento(ctx context.Context, q db.Ejecutor, id int64) (dominio.DetalleMovimiento, error) {
	d, err := escanearMovimiento(q.QueryRowContext(ctx, selectMovimiento+` WHERE m.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.DetalleMovimiento{}, dominio.ErrMovimientoNoExiste
	}
	if err != nil {
		return dominio.DetalleMovimiento{}, fmt.Errorf("leer el movimiento %d: %w", id, err)
	}
	return d, nil
}

// MovimientoPorClave devuelve el movimiento guardado con esa clave de envío (ADR 0019); false si no hay.
func (*Repositorio) MovimientoPorClave(ctx context.Context, q db.Ejecutor, clave string) (dominio.DetalleMovimiento, bool, error) {
	d, err := escanearMovimiento(q.QueryRowContext(ctx, selectMovimiento+` WHERE m.clave_solicitud = ?`, clave))
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.DetalleMovimiento{}, false, nil
	}
	if err != nil {
		return dominio.DetalleMovimiento{}, false, fmt.Errorf("leer el movimiento por clave: %w", err)
	}
	return d, true, nil
}

// ListarMovimientosTurno lista los movimientos del turno con fecha_hora <=
// hasta, en orden fecha_hora, id.
func (*Repositorio) ListarMovimientosTurno(ctx context.Context, q db.Ejecutor, turnoID int64, hasta time.Time) ([]dominio.DetalleMovimiento, error) {
	filas, err := q.QueryContext(ctx, selectMovimiento+`
		WHERE m.turno_id = ? AND m.fecha_hora <= ?
		ORDER BY m.fecha_hora, m.id`, turnoID, db.Fecha(hasta))
	if err != nil {
		return nil, fmt.Errorf("listar movimientos del turno %d: %w", turnoID, err)
	}
	defer filas.Close()
	out := []dominio.DetalleMovimiento{}
	for filas.Next() {
		d, err := escanearMovimiento(filas)
		if err != nil {
			return nil, fmt.Errorf("leer movimiento del turno %d: %w", turnoID, err)
		}
		out = append(out, d)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("listar movimientos del turno %d: %w", turnoID, err)
	}
	return out, nil
}

// componentes suma RN-22 del turno: pagos APROBADO por PAGO.turno_id y
// movimientos por movimiento_caja.turno_id, menos los cobros de cuenta anulados en él. Con hasta, solo lo registrado
// hasta ese momento (inclusive). Turno inexistente: dominio.ErrSinTurno.
func componentes(ctx context.Context, q db.Ejecutor, turnoID int64, hasta *time.Time) (dominio.ComponentesEsperado, error) {
	var c dominio.ComponentesEsperado
	var fondo int64
	err := q.QueryRowContext(ctx, `SELECT fondo_fijo_centavos FROM caja_turno WHERE id = ?`, turnoID).Scan(&fondo)
	if errors.Is(err, sql.ErrNoRows) {
		return c, dominio.ErrSinTurno
	}
	if err != nil {
		return c, fmt.Errorf("leer fondo del turno %d: %w", turnoID, err)
	}
	// Sin corte se usa un tope que ninguna fecha válida supera.
	corte := "9999-12-31T23:59:59.999Z"
	if hasta != nil {
		corte = db.Fecha(*hasta)
	}

	var ventas, cc, dev int64
	if err := q.QueryRowContext(ctx, `SELECT
		COALESCE(SUM(CASE WHEN venta_id IS NOT NULL THEN monto_centavos ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN movimiento_cc_id IS NOT NULL THEN monto_centavos ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN devolucion_id IS NOT NULL THEN monto_centavos ELSE 0 END), 0)
		FROM pago
		WHERE turno_id = ? AND medio = 'EFECTIVO' AND estado = 'APROBADO' AND created_at <= ?`, turnoID, corte).
		Scan(&ventas, &cc, &dev); err != nil {
		return c, fmt.Errorf("sumar efectivo del turno %d: %w", turnoID, err)
	}

	var anulados int64
	if err := q.QueryRowContext(ctx, `SELECT COALESCE(SUM(a.monto_centavos), 0) FROM anulacion_cobro_cc a JOIN pago p ON p.id = a.pago_id
		WHERE a.turno_id = ? AND p.medio = 'EFECTIVO' AND a.created_at <= ?`, turnoID, corte).Scan(&anulados); err != nil {
		return c, fmt.Errorf("sumar los cobros anulados del turno %d: %w", turnoID, err)
	}

	var ing, ret, prov, gas int64
	if err := q.QueryRowContext(ctx, `SELECT
		COALESCE(SUM(CASE WHEN tipo = 'INGRESO' THEN monto_centavos ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN tipo = 'RETIRO' THEN monto_centavos ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN tipo = 'PAGO_PROVEEDOR' THEN monto_centavos ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN tipo = 'GASTO' THEN monto_centavos ELSE 0 END), 0)
		FROM movimiento_caja
		WHERE turno_id = ? AND fecha_hora <= ?`, turnoID, corte).
		Scan(&ing, &ret, &prov, &gas); err != nil {
		return c, fmt.Errorf("sumar movimientos del turno %d: %w", turnoID, err)
	}

	return dominio.ComponentesEsperado{
		FondoFijoCentavos:            dinero.Centavos(fondo),
		PagosEfectivoVentasCentavos:  dinero.Centavos(ventas),
		CobrosCCEfectivoCentavos:     dinero.Centavos(cc),
		CobrosCCAnuladosCentavos:     dinero.Centavos(anulados),
		IngresosCentavos:             dinero.Centavos(ing),
		RetirosCentavos:              dinero.Centavos(ret),
		PagosProveedorCentavos:       dinero.Centavos(prov),
		GastosCentavos:               dinero.Centavos(gas),
		DevolucionesEfectivoCentavos: dinero.Centavos(dev),
	}, nil
}
