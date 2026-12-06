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

// ResumenTurno arma el resumen del turno hasta "hasta" (inclusive): pagos por
// PAGO.turno_id y created_at, movimientos por turno_id y fecha_hora. Turno
// inexistente: dominio.ErrSinTurno.
func (r *Repositorio) ResumenTurno(ctx context.Context, q db.Ejecutor, turnoID int64, hasta time.Time) (dominio.ResumenTurno, error) {
	var (
		out      = dominio.ResumenTurno{TurnoID: turnoID, Hasta: hasta.UTC(), VentasPorMedio: []dominio.VentasMedio{}}
		apertura string
	)
	err := q.QueryRowContext(ctx, `SELECT t.apertura, u.nombre FROM caja_turno t
		JOIN usuario u ON u.id = t.usuario_id WHERE t.id = ?`, turnoID).Scan(&apertura, &out.Operador)
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.ResumenTurno{}, dominio.ErrSinTurno
	}
	if err != nil {
		return dominio.ResumenTurno{}, fmt.Errorf("leer el turno %d: %w", turnoID, err)
	}
	if out.Apertura, err = db.LeerFecha(apertura); err != nil {
		return dominio.ResumenTurno{}, fmt.Errorf("turno %d apertura: %w", turnoID, err)
	}
	if out.Componentes, err = componentes(ctx, q, turnoID, &hasta); err != nil {
		return dominio.ResumenTurno{}, err
	}
	corte := db.Fecha(hasta)

	if err := q.QueryRowContext(ctx, `SELECT count(DISTINCT venta_id) FROM pago
		WHERE turno_id = ? AND venta_id IS NOT NULL AND estado = 'APROBADO' AND created_at <= ?`, turnoID, corte).
		Scan(&out.CantidadVentas); err != nil {
		return dominio.ResumenTurno{}, fmt.Errorf("contar ventas del turno %d: %w", turnoID, err)
	}

	filas, err := q.QueryContext(ctx, `SELECT medio, SUM(monto_centavos) FROM pago
		WHERE turno_id = ? AND venta_id IS NOT NULL AND estado = 'APROBADO' AND created_at <= ?
		GROUP BY medio HAVING SUM(monto_centavos) <> 0 ORDER BY medio`, turnoID, corte)
	if err != nil {
		return dominio.ResumenTurno{}, fmt.Errorf("sumar ventas por medio del turno %d: %w", turnoID, err)
	}
	defer filas.Close()
	for filas.Next() {
		var (
			medio string
			monto int64
		)
		if err := filas.Scan(&medio, &monto); err != nil {
			return dominio.ResumenTurno{}, fmt.Errorf("leer ventas por medio del turno %d: %w", turnoID, err)
		}
		out.VentasPorMedio = append(out.VentasPorMedio, dominio.VentasMedio{Medio: medio, MontoCentavos: dinero.Centavos(monto)})
	}
	if err := filas.Err(); err != nil {
		return dominio.ResumenTurno{}, fmt.Errorf("sumar ventas por medio del turno %d: %w", turnoID, err)
	}

	if out.Movimientos, err = r.ListarMovimientosTurno(ctx, q, turnoID, hasta); err != nil {
		return dominio.ResumenTurno{}, err
	}
	return out, nil
}

// CerrarTurno pasa el turno ABIERTO a CERRADO con los importes del arqueo. Si
// no está ABIERTO (cerrado o inexistente), dominio.ErrSinTurno.
func (*Repositorio) CerrarTurno(ctx context.Context, q db.Ejecutor, turnoID int64, esperado, contado, diferencia dinero.Centavos, cierre time.Time) error {
	r, err := q.ExecContext(ctx, `UPDATE caja_turno SET estado = 'CERRADO', esperado_efectivo_centavos = ?,
		contado_efectivo_centavos = ?, diferencia_centavos = ?, cierre = ?
		WHERE id = ? AND estado = 'ABIERTO'`, int64(esperado), int64(contado), int64(diferencia), db.Fecha(cierre), turnoID)
	if err != nil {
		return fmt.Errorf("cerrar el turno %d: %w", turnoID, err)
	}
	n, err := r.RowsAffected()
	if err != nil {
		return fmt.Errorf("cerrar el turno %d: %w", turnoID, err)
	}
	if n != 1 {
		return dominio.ErrSinTurno
	}
	return nil
}

// ContarBloqueosCierre cuenta las ventas que impiden el Z, de todos los
// dispositivos: EnCurso con algún ítem activo (devuelto < cantidad) y
// EsperandoPago (cobro abierto).
func (*Repositorio) ContarBloqueosCierre(ctx context.Context, q db.Ejecutor) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM venta v
		WHERE v.estado = 'EsperandoPago'
		   OR (v.estado = 'EnCurso' AND EXISTS (SELECT 1 FROM item_venta i
		       WHERE i.venta_id = v.id AND i.devuelto_milesimas < i.cantidad_milesimas))`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("contar tickets en curso: %w", err)
	}
	return n, nil
}

// ContarPausadas cuenta los tickets en espera de todos los dispositivos.
func (*Repositorio) ContarPausadas(ctx context.Context, q db.Ejecutor) (int, error) {
	var n int
	if err := q.QueryRowContext(ctx, `SELECT count(*) FROM venta WHERE estado = 'Pausada'`).Scan(&n); err != nil {
		return 0, fmt.Errorf("contar tickets en espera: %w", err)
	}
	return n, nil
}

const selectCierre = `SELECT t.id, t.apertura, t.cierre, u.nombre, t.fondo_fijo_centavos,
	t.esperado_efectivo_centavos, t.contado_efectivo_centavos, t.diferencia_centavos
	FROM caja_turno t JOIN usuario u ON u.id = t.usuario_id`

func escanearCierre(s escaner) (dominio.CierreTurno, error) {
	var (
		c                        dominio.CierreTurno
		apertura, cierre         string
		fondo, esp, cont, difere int64
	)
	if err := s.Scan(&c.TurnoID, &apertura, &cierre, &c.Operador, &fondo, &esp, &cont, &difere); err != nil {
		return dominio.CierreTurno{}, err
	}
	var err error
	if c.Apertura, err = db.LeerFecha(apertura); err != nil {
		return dominio.CierreTurno{}, fmt.Errorf("turno %d apertura: %w", c.TurnoID, err)
	}
	if c.Cierre, err = db.LeerFecha(cierre); err != nil {
		return dominio.CierreTurno{}, fmt.Errorf("turno %d cierre: %w", c.TurnoID, err)
	}
	c.FondoFijoCentavos = dinero.Centavos(fondo)
	c.EsperadoCentavos = dinero.Centavos(esp)
	c.ContadoCentavos = dinero.Centavos(cont)
	c.DiferenciaCentavos = dinero.Centavos(difere)
	return c, nil
}

// ListarCerrados devuelve los turnos CERRADO, el más reciente primero.
func (*Repositorio) ListarCerrados(ctx context.Context, q db.Ejecutor, limite int) ([]dominio.CierreTurno, error) {
	filas, err := q.QueryContext(ctx, selectCierre+` WHERE t.estado = 'CERRADO'
		ORDER BY t.cierre DESC, t.id DESC LIMIT ?`, limite)
	if err != nil {
		return nil, fmt.Errorf("listar cierres: %w", err)
	}
	defer filas.Close()
	out := []dominio.CierreTurno{}
	for filas.Next() {
		c, err := escanearCierre(filas)
		if err != nil {
			return nil, fmt.Errorf("leer cierre: %w", err)
		}
		out = append(out, c)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("listar cierres: %w", err)
	}
	return out, nil
}

// ObtenerCierre devuelve un turno CERRADO; abierto o inexistente:
// dominio.ErrCierreNoExiste.
func (*Repositorio) ObtenerCierre(ctx context.Context, q db.Ejecutor, turnoID int64) (dominio.CierreTurno, error) {
	c, err := escanearCierre(q.QueryRowContext(ctx, selectCierre+` WHERE t.id = ? AND t.estado = 'CERRADO'`, turnoID))
	if errors.Is(err, sql.ErrNoRows) {
		return dominio.CierreTurno{}, dominio.ErrCierreNoExiste
	}
	if err != nil {
		return dominio.CierreTurno{}, fmt.Errorf("leer el cierre %d: %w", turnoID, err)
	}
	return c, nil
}

// PausadasAlCerrar devuelve los tickets en espera que había al cerrar el turno
// (detalle "pausadas" de su CIERRE_Z); 0 si no hay auditoría del cierre.
func (*Repositorio) PausadasAlCerrar(ctx context.Context, q db.Ejecutor, turnoID int64) (int, error) {
	var n sql.NullInt64
	err := q.QueryRowContext(ctx, `SELECT json_extract(detalle_json, '$.pausadas') FROM log_auditoria
		WHERE accion = 'CIERRE_Z' AND entidad = 'caja_turno' AND entidad_id = ?
		ORDER BY id DESC LIMIT 1`, turnoID).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("leer los tickets en espera del cierre %d: %w", turnoID, err)
	}
	return int(n.Int64), nil
}
