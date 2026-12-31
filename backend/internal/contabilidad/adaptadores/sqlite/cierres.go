package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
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
		out = dominio.ResumenTurno{
			TurnoID:         turnoID,
			Hasta:           hasta.UTC(),
			VentasPorMedio:  []dominio.VentasMedio{},
			VentasPorCuenta: []dominio.VentasCuenta{},
			LotesTarjeta:    []dominio.LoteTarjetaEsperado{},
		}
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

	if out.VentasDetalle, err = ventasDetalle(ctx, q, turnoID, corte); err != nil {
		return dominio.ResumenTurno{}, err
	}

	filasCta, err := q.QueryContext(ctx, `SELECT x.cuenta, c.nombre, SUM(x.monto) FROM (
			SELECT p.cuenta_cobro_id AS cuenta, p.monto_centavos AS monto FROM pago p
			WHERE p.turno_id = ?1 AND p.cuenta_cobro_id IS NOT NULL
			  AND (p.venta_id IS NOT NULL OR p.movimiento_cc_id IS NOT NULL OR p.devolucion_id IS NOT NULL)
			  AND p.estado = 'APROBADO' AND p.created_at <= ?2
			UNION ALL
			SELECT p.cuenta_cobro_id, -a.monto_centavos FROM anulacion_cobro_cc a JOIN pago p ON p.id = a.pago_id
			WHERE a.turno_id = ?1 AND p.cuenta_cobro_id IS NOT NULL AND a.created_at <= ?2) x
		JOIN cuenta_cobro c ON c.id = x.cuenta
		GROUP BY x.cuenta, c.nombre
		HAVING SUM(x.monto) <> 0
		ORDER BY c.nombre ASC, x.cuenta ASC`, turnoID, corte)
	if err != nil {
		return dominio.ResumenTurno{}, fmt.Errorf("sumar ventas por cuenta del turno %d: %w", turnoID, err)
	}
	for filasCta.Next() {
		var (
			vc    dominio.VentasCuenta
			monto int64
		)
		if err := filasCta.Scan(&vc.CuentaCobroID, &vc.CuentaNombre, &monto); err != nil {
			filasCta.Close()
			return dominio.ResumenTurno{}, fmt.Errorf("leer ventas por cuenta del turno %d: %w", turnoID, err)
		}
		vc.MontoCentavos = dinero.Centavos(monto)
		out.VentasPorCuenta = append(out.VentasPorCuenta, vc)
	}
	if err := filasCta.Err(); err != nil {
		filasCta.Close()
		return dominio.ResumenTurno{}, fmt.Errorf("sumar ventas por cuenta del turno %d: %w", turnoID, err)
	}
	filasCta.Close()

	filasLotes, err := q.QueryContext(ctx, `SELECT x.cuenta, c.nombre, x.lote, max(SUM(x.pagos), 0), SUM(x.monto) FROM (
			SELECT p.cuenta_cobro_id AS cuenta, p.lote, 1 AS pagos, p.monto_centavos AS monto FROM pago p
			WHERE p.turno_id = ?1 AND (p.venta_id IS NOT NULL OR p.movimiento_cc_id IS NOT NULL)
			  AND p.medio = 'TARJETA' AND p.estado = 'APROBADO'
			  AND p.cuenta_cobro_id IS NOT NULL AND p.lote IS NOT NULL
			  AND p.created_at <= ?2
			UNION ALL
			SELECT a.cuenta, a.lote, -a.pagos, -a.monto FROM `+anuladoDeLote+` a WHERE a.turno_id = ?1 AND a.created_at <= ?2) x
		JOIN cuenta_cobro c ON c.id = x.cuenta
		GROUP BY x.cuenta, c.nombre, x.lote
		-- Con anulaciones o devoluciones, un lote en cero o menos no entra en la conciliación por lote (RN-22).
		HAVING SUM(x.monto) > 0 OR MIN(x.pagos) > 0
		ORDER BY x.cuenta ASC, x.lote ASC`, turnoID, corte)
	if err != nil {
		return dominio.ResumenTurno{}, fmt.Errorf("agrupar lotes de tarjeta del turno %d: %w", turnoID, err)
	}
	for filasLotes.Next() {
		var (
			l   dominio.LoteTarjetaEsperado
			esp int64
		)
		if err := filasLotes.Scan(&l.CuentaCobroID, &l.CuentaNombre, &l.Lote, &l.CantidadPagos, &esp); err != nil {
			filasLotes.Close()
			return dominio.ResumenTurno{}, fmt.Errorf("leer lote de tarjeta del turno %d: %w", turnoID, err)
		}
		l.EsperadoCentavos = dinero.Centavos(esp)
		out.LotesTarjeta = append(out.LotesTarjeta, l)
	}
	if err := filasLotes.Err(); err != nil {
		filasLotes.Close()
		return dominio.ResumenTurno{}, fmt.Errorf("agrupar lotes de tarjeta del turno %d: %w", turnoID, err)
	}
	filasLotes.Close()

	if out.CobrosAnulados, err = cobrosAnulados(ctx, q, turnoID, corte); err != nil {
		return dominio.ResumenTurno{}, err
	}
	if out.CobrosDigitales, err = cobrosDigitales(ctx, q, turnoID, corte); err != nil {
		return dominio.ResumenTurno{}, err
	}
	if out.SinSistema, err = ventasSinSistema(ctx, q, turnoID, corte); err != nil {
		return dominio.ResumenTurno{}, err
	}
	if out.Movimientos, err = r.ListarMovimientosTurno(ctx, q, turnoID, hasta); err != nil {
		return dominio.ResumenTurno{}, err
	}
	return out, nil
}

// ventasSinSistema suma las ventas de contingencia pasadas en el turno. Solo mira los cierres anteriores a pasarlas: reimprimir
// un Z viejo da siempre lo mismo.
func ventasSinSistema(ctx context.Context, q db.Ejecutor, turnoID int64, corte string) (dominio.VentasSinSistema, error) {
	out := dominio.VentasSinSistema{PorMedio: []dominio.VentasMedio{}}
	filas, err := q.QueryContext(ctx, `SELECT p.medio, count(DISTINCT v.id), SUM(p.monto_centavos),
			SUM(CASE WHEN p.medio = 'EFECTIVO' AND EXISTS (SELECT 1 FROM caja_turno t WHERE t.estado = 'CERRADO' AND t.id <> v.turno_id
				AND t.cierre >= v.fecha_hora AND t.cierre <= v.created_at) THEN p.monto_centavos ELSE 0 END)
		FROM pago p JOIN venta v ON v.id = p.venta_id
		WHERE p.turno_id = ? AND v.origen = 'CONTINGENCIA' AND p.estado = 'APROBADO' AND p.created_at <= ?
		GROUP BY p.medio
		ORDER BY CASE p.medio WHEN 'EFECTIVO' THEN 1 WHEN 'TRANSFERENCIA' THEN 2 WHEN 'QR' THEN 3 WHEN 'TARJETA' THEN 4 ELSE 5 END`, turnoID, corte)
	if err != nil {
		return out, fmt.Errorf("sumar las ventas sin sistema del turno %d: %w", turnoID, err)
	}
	defer filas.Close()
	for filas.Next() {
		var (
			medio             string
			cantidad          int
			monto, yaContados int64
		)
		if err := filas.Scan(&medio, &cantidad, &monto, &yaContados); err != nil {
			return out, fmt.Errorf("leer las ventas sin sistema del turno %d: %w", turnoID, err)
		}
		out.Cantidad += cantidad // cada una lleva un solo medio
		out.MontoCentavos += dinero.Centavos(monto)
		out.EfectivoYaContado += dinero.Centavos(yaContados)
		out.PorMedio = append(out.PorMedio, dominio.VentasMedio{Medio: medio, MontoCentavos: dinero.Centavos(monto)})
	}
	return out, filas.Err()
}

// cobrosDigitales agrupa por medio y cuenta las deudas cobradas en el turno sin efectivo, en el orden en que se muestran (RF-20).
func cobrosDigitales(ctx context.Context, q db.Ejecutor, turnoID int64, corte string) ([]dominio.CobrosMedioCuenta, error) {
	filas, err := q.QueryContext(ctx, `SELECT p.medio, p.cuenta_cobro_id, COALESCE(c.nombre, ''), SUM(p.monto_centavos)
		FROM pago p LEFT JOIN cuenta_cobro c ON c.id = p.cuenta_cobro_id
		WHERE p.turno_id = ? AND p.movimiento_cc_id IS NOT NULL AND p.medio <> 'EFECTIVO' AND p.estado = 'APROBADO' AND p.created_at <= ?
		GROUP BY p.medio, p.cuenta_cobro_id, c.nombre
		ORDER BY CASE p.medio WHEN 'TRANSFERENCIA' THEN 1 WHEN 'QR' THEN 2 WHEN 'TARJETA' THEN 3 ELSE 4 END,
			c.nombre, p.cuenta_cobro_id`, turnoID, corte)
	if err != nil {
		return nil, fmt.Errorf("sumar las deudas cobradas del turno %d: %w", turnoID, err)
	}
	defer filas.Close()
	out := []dominio.CobrosMedioCuenta{}
	for filas.Next() {
		var (
			c      dominio.CobrosMedioCuenta
			cuenta sql.NullInt64
			monto  int64
		)
		if err := filas.Scan(&c.Medio, &cuenta, &c.CuentaNombre, &monto); err != nil {
			return nil, fmt.Errorf("leer las deudas cobradas del turno %d: %w", turnoID, err)
		}
		c.CuentaCobroID, c.MontoCentavos = int64Nulo(cuenta), dinero.Centavos(monto)
		out = append(out, c)
	}
	return out, filas.Err()
}

// cobrosAnulados agrupa por medio y cuenta los cobros de cuenta anulados en el turno (RN-22).
func cobrosAnulados(ctx context.Context, q db.Ejecutor, turnoID int64, corte string) ([]dominio.CobrosAnulados, error) {
	filas, err := q.QueryContext(ctx, `SELECT p.medio, p.cuenta_cobro_id, COALESCE(c.nombre, ''), count(*), SUM(a.monto_centavos)
		FROM anulacion_cobro_cc a JOIN pago p ON p.id = a.pago_id LEFT JOIN cuenta_cobro c ON c.id = p.cuenta_cobro_id
		WHERE a.turno_id = ? AND a.created_at <= ? GROUP BY p.medio, p.cuenta_cobro_id, c.nombre
		ORDER BY c.nombre, p.cuenta_cobro_id, p.medio`, turnoID, corte)
	if err != nil {
		return nil, fmt.Errorf("sumar los cobros anulados del turno %d: %w", turnoID, err)
	}
	defer filas.Close()
	out := []dominio.CobrosAnulados{}
	for filas.Next() {
		var (
			a      dominio.CobrosAnulados
			cuenta sql.NullInt64
			monto  int64
		)
		if err := filas.Scan(&a.Medio, &cuenta, &a.CuentaNombre, &a.Cantidad, &monto); err != nil {
			return nil, fmt.Errorf("leer los cobros anulados del turno %d: %w", turnoID, err)
		}
		a.CuentaCobroID, a.MontoCentavos = int64Nulo(cuenta), dinero.Centavos(monto)
		out = append(out, a)
	}
	return out, filas.Err()
}

// ventasDetalle agrupa las ventas del turno por medio y cuenta, en el orden en que se muestran.
func ventasDetalle(ctx context.Context, q db.Ejecutor, turnoID int64, corte string) ([]dominio.VentasMedioCuenta, error) {
	filas, err := q.QueryContext(ctx, `SELECT p.medio, p.cuenta_cobro_id, c.nombre, count(DISTINCT p.venta_id), SUM(p.monto_centavos),
		GROUP_CONCAT(DISTINCT p.lote)
		FROM pago p LEFT JOIN cuenta_cobro c ON c.id = p.cuenta_cobro_id
		WHERE p.turno_id = ? AND p.venta_id IS NOT NULL AND p.estado = 'APROBADO' AND p.created_at <= ?
		GROUP BY p.medio, p.cuenta_cobro_id, c.nombre HAVING SUM(p.monto_centavos) <> 0
		ORDER BY CASE p.medio WHEN 'EFECTIVO' THEN 1 WHEN 'TRANSFERENCIA' THEN 2 WHEN 'QR' THEN 3 WHEN 'TARJETA' THEN 4 ELSE 5 END,
			c.nombre, p.cuenta_cobro_id`, turnoID, corte)
	if err != nil {
		return nil, fmt.Errorf("detallar las ventas del turno %d: %w", turnoID, err)
	}
	defer filas.Close()
	out := []dominio.VentasMedioCuenta{}
	for filas.Next() {
		var (
			v             dominio.VentasMedioCuenta
			cuenta        sql.NullInt64
			nombre, lotes sql.NullString
			monto         int64
		)
		if err := filas.Scan(&v.Medio, &cuenta, &nombre, &v.CantidadVentas, &monto, &lotes); err != nil {
			return nil, fmt.Errorf("leer el detalle de ventas del turno %d: %w", turnoID, err)
		}
		if cuenta.Valid {
			v.CuentaCobroID = &cuenta.Int64
		}
		v.CuentaNombre, v.MontoCentavos, v.Lotes = nombre.String, dinero.Centavos(monto), []string{}
		if lotes.String != "" {
			v.Lotes = strings.Split(lotes.String, ",")
			slices.Sort(v.Lotes)
		}
		out = append(out, v)
	}
	return out, filas.Err()
}

// CerrarTurno pasa el turno ABIERTO a CERRADO con los importes del arqueo. Si
// no está ABIERTO (cerrado o inexistente), dominio.ErrSinTurno.
func (*Repositorio) CerrarTurno(ctx context.Context, q db.Ejecutor, turnoID int64, esperado, contado, diferencia dinero.Centavos, cierre time.Time, nota string) error {
	r, err := q.ExecContext(ctx, `UPDATE caja_turno SET estado = 'CERRADO', esperado_efectivo_centavos = ?,
		contado_efectivo_centavos = ?, diferencia_centavos = ?, cierre = ?, nota_cierre = NULLIF(?, '')
		WHERE id = ? AND estado = 'ABIERTO'`, int64(esperado), int64(contado), int64(diferencia), db.Fecha(cierre), nota, turnoID)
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

// InsertarConteo guarda el conteo billete por billete del cierre (solo agregado).
func (*Repositorio) InsertarConteo(ctx context.Context, q db.Ejecutor, turnoID int64, conteo []dominio.RenglonConteo, ahora time.Time) error {
	b, err := json.Marshal(conteo)
	if err != nil {
		return fmt.Errorf("conteo del turno %d: %w", turnoID, err)
	}
	if _, err := q.ExecContext(ctx, `INSERT INTO arqueo_detalle (turno_id, detalle_json, created_at) VALUES (?, ?, ?)`,
		turnoID, string(b), db.Fecha(ahora)); err != nil {
		return fmt.Errorf("guardar el conteo del turno %d: %w", turnoID, err)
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

// ContarParcialesCierre cuenta las ventas EsperandoPago con un tramo ya cobrado
// (un intento de cobro Aprobado): el Z responde con un mensaje propio (RF-33).
func (*Repositorio) ContarParcialesCierre(ctx context.Context, q db.Ejecutor) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM venta v
		WHERE v.estado = 'EsperandoPago'
		  AND EXISTS (SELECT 1 FROM intento_cobro i WHERE i.venta_id = v.id AND i.estado = 'Aprobado'
		    AND NOT EXISTS (SELECT 1 FROM devolucion_tramo d WHERE d.intento_id = i.id))`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("contar ventas con una parte cobrada: %w", err)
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

// Lo vendido es todo lo del turno, sin cortar por la hora del cierre: es lo mismo que contó el Z (B-008).
const selectCierre = `SELECT t.id, t.apertura, t.cierre, u.nombre, t.fondo_fijo_centavos,
	t.esperado_efectivo_centavos, t.contado_efectivo_centavos, t.diferencia_centavos, a.detalle_json,
	cz.nombre, t.usuario_id, cz.usuario_id, t.nota_cierre,
	(SELECT COALESCE(SUM(p.monto_centavos), 0) FROM pago p
		WHERE p.turno_id = t.id AND p.venta_id IS NOT NULL AND p.estado = 'APROBADO'),
	(SELECT count(DISTINCT p.venta_id) FROM pago p
		WHERE p.turno_id = t.id AND p.venta_id IS NOT NULL AND p.estado = 'APROBADO')
	FROM caja_turno t JOIN usuario u ON u.id = t.usuario_id
	LEFT JOIN arqueo_detalle a ON a.turno_id = t.id
	LEFT JOIN (SELECT l.entidad_id, l.usuario_id, uz.nombre, MAX(l.id) FROM log_auditoria l JOIN usuario uz ON uz.id = l.usuario_id
		WHERE l.accion = 'CIERRE_Z' AND l.entidad = 'caja_turno' GROUP BY l.entidad_id) cz ON cz.entidad_id = t.id`

func escanearCierre(s escaner) (dominio.CierreTurno, error) {
	var (
		c                        dominio.CierreTurno
		apertura, cierre         string
		fondo, esp, cont, difere int64
		conteo, cerro, nota      sql.NullString
		vendido                  int64
		cerroID                  sql.NullInt64
	)
	if err := s.Scan(&c.TurnoID, &apertura, &cierre, &c.Operador, &fondo, &esp, &cont, &difere, &conteo, &cerro, &c.AbrioID, &cerroID, &nota, &vendido, &c.CantidadVentas); err != nil {
		return dominio.CierreTurno{}, err
	}
	var err error
	if c.Apertura, err = db.LeerFecha(apertura); err != nil {
		return dominio.CierreTurno{}, fmt.Errorf("turno %d apertura: %w", c.TurnoID, err)
	}
	if c.Cierre, err = db.LeerFecha(cierre); err != nil {
		return dominio.CierreTurno{}, fmt.Errorf("turno %d cierre: %w", c.TurnoID, err)
	}
	c.VendidoCentavos = dinero.Centavos(vendido)
	c.Nota = nota.String
	c.CerradoPor, c.CerroID = c.Operador, c.AbrioID
	if cerro.Valid {
		c.CerradoPor, c.CerroID = cerro.String, cerroID.Int64
	}
	c.FondoFijoCentavos = dinero.Centavos(fondo)
	c.EsperadoCentavos = dinero.Centavos(esp)
	c.ContadoCentavos = dinero.Centavos(cont)
	c.DiferenciaCentavos = dinero.Centavos(difere)
	if conteo.Valid {
		if err := json.Unmarshal([]byte(conteo.String), &c.Conteo); err != nil {
			return dominio.CierreTurno{}, fmt.Errorf("turno %d conteo: %w", c.TurnoID, err)
		}
	}
	return c, nil
}

// ListarCerrados devuelve los turnos CERRADO, el más reciente primero; con deUsuario distinto de 0, solo los que abrió
// o cerró esa persona.
func (*Repositorio) ListarCerrados(ctx context.Context, q db.Ejecutor, limite int, deUsuario int64) ([]dominio.CierreTurno, error) {
	filas, err := q.QueryContext(ctx, selectCierre+` WHERE t.estado = 'CERRADO' AND (? = 0 OR t.usuario_id = ? OR cz.usuario_id = ?)
		ORDER BY t.cierre DESC, t.id DESC LIMIT ?`, deUsuario, deUsuario, deUsuario, limite)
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

// PausadasAlCerrar devuelve los tickets en espera que quedaron al cerrar el turno y los que canceló el
// cierre (detalle de su CIERRE_Z); 0 si no hay auditoría del cierre.
func (*Repositorio) PausadasAlCerrar(ctx context.Context, q db.Ejecutor, turnoID int64) (int, int, error) {
	var quedaron, canceladas sql.NullInt64
	err := q.QueryRowContext(ctx, `SELECT json_extract(detalle_json, '$.pausadas'), json_extract(detalle_json, '$.en_espera_cancelados')
		FROM log_auditoria WHERE accion = 'CIERRE_Z' AND entidad = 'caja_turno' AND entidad_id = ?
		ORDER BY id DESC LIMIT 1`, turnoID).Scan(&quedaron, &canceladas)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, fmt.Errorf("leer los tickets en espera del cierre %d: %w", turnoID, err)
	}
	return int(quedaron.Int64), int(canceladas.Int64), nil
}

// InsertarConciliacionesLote persiste las conciliaciones por lote de tarjeta
// del turno (solo agregado, debe ejecutarse antes de pasar el turno a CERRADO).
func (*Repositorio) InsertarConciliacionesLote(ctx context.Context, tx db.Ejecutor, turnoID, usuarioID int64, lotes []dominio.ConciliacionLote, ahora time.Time) error {
	f := db.Fecha(ahora)
	for _, l := range lotes {
		var decl, dif any
		if l.DeclaradoCentavos != nil {
			decl = int64(*l.DeclaradoCentavos)
		}
		if l.DiferenciaCentavos != nil {
			dif = int64(*l.DiferenciaCentavos)
		}
		conc := 0
		if l.Conciliado {
			conc = 1
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO conciliacion_lote
			(turno_id, cuenta_cobro_id, lote, esperado_centavos, declarado_centavos, diferencia_centavos, conciliado, usuario_id, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			turnoID, l.CuentaCobroID, l.Lote, int64(l.EsperadoCentavos), decl, dif, conc, usuarioID, f); err != nil {
			return fmt.Errorf("guardar conciliación de lote %s: %w", l.Lote, err)
		}
	}
	return nil
}

// ListarConciliacionesLote devuelve las conciliaciones de lote de tarjeta guardadas para un turno.
func (*Repositorio) ListarConciliacionesLote(ctx context.Context, q db.Ejecutor, turnoID int64) ([]dominio.ConciliacionLote, error) {
	filas, err := q.QueryContext(ctx, `SELECT cl.cuenta_cobro_id, c.nombre, cl.lote,
		`+pagosDeLote+`,
		cl.esperado_centavos, cl.declarado_centavos, cl.diferencia_centavos, cl.conciliado
		FROM conciliacion_lote cl
		JOIN cuenta_cobro c ON c.id = cl.cuenta_cobro_id
		WHERE cl.turno_id = ?
		ORDER BY cl.cuenta_cobro_id ASC, cl.lote ASC`, turnoID)
	if err != nil {
		return nil, fmt.Errorf("listar conciliaciones de lote del turno %d: %w", turnoID, err)
	}
	defer filas.Close()

	out := []dominio.ConciliacionLote{}
	for filas.Next() {
		var (
			l         dominio.ConciliacionLote
			esp       int64
			decl, dif sql.NullInt64
			conc      int
		)
		if err := filas.Scan(&l.CuentaCobroID, &l.CuentaNombre, &l.Lote, &l.CantidadPagos, &esp, &decl, &dif, &conc); err != nil {
			return nil, fmt.Errorf("leer conciliación de lote del turno %d: %w", turnoID, err)
		}
		l.EsperadoCentavos = dinero.Centavos(esp)
		if decl.Valid {
			v := dinero.Centavos(decl.Int64)
			l.DeclaradoCentavos = &v
		}
		if dif.Valid {
			v := dinero.Centavos(dif.Int64)
			l.DiferenciaCentavos = &v
		}
		l.Conciliado = conc == 1
		out = append(out, l)
	}
	return out, filas.Err()
}

// NumeroTicket devuelve el número de ticket de una venta.
func (*Repositorio) NumeroTicket(ctx context.Context, q db.Ejecutor, ventaID int64) (int64, error) {
	var n int64
	if err := q.QueryRowContext(ctx, `SELECT numero_ticket FROM venta WHERE id = ?`, ventaID).Scan(&n); err != nil {
		return 0, fmt.Errorf("leer el número de la venta %d: %w", ventaID, err)
	}
	return n, nil
}

// TicketsEnCurso lista las ventas que cuenta ContarBloqueosCierre, con sus renglones activos.
func (*Repositorio) TicketsEnCurso(ctx context.Context, q db.Ejecutor) ([]dominio.TicketAbierto, error) {
	filas, err := q.QueryContext(ctx, `SELECT v.numero_ticket,
		(SELECT count(*) FROM item_venta i WHERE i.venta_id = v.id AND i.devuelto_milesimas < i.cantidad_milesimas),
		v.id, d.nombre, d.tipo = 'PWA', d.activo = 0 OR d.deleted_at IS NOT NULL, v.estado, v.total_final_centavos,
		u.nombre, v.created_at, COALESCE(c.medio, ''), COALESCE(c.monto_centavos, 0)
		FROM venta v JOIN dispositivo d ON d.id = v.dispositivo_id JOIN usuario u ON u.id = v.usuario_id
		LEFT JOIN intento_cobro c ON c.id = (SELECT max(e.id) FROM intento_cobro e WHERE e.venta_id = v.id
			AND e.medio IN ('QR', 'TRANSFERENCIA') AND e.estado IN ('Creado', 'EsperandoPago', 'Timeout')
			AND COALESCE(json_extract(e.respuesta_json, '$.pasado_manual'), 0) = 0)
		WHERE v.estado = 'EsperandoPago'
		   OR (v.estado = 'EnCurso' AND EXISTS (SELECT 1 FROM item_venta i
		       WHERE i.venta_id = v.id AND i.devuelto_milesimas < i.cantidad_milesimas))
		ORDER BY v.id`)
	if err != nil {
		return nil, fmt.Errorf("listar tickets en curso: %w", err)
	}
	defer filas.Close()
	var out []dominio.TicketAbierto
	for filas.Next() {
		var (
			t     dominio.TicketAbierto
			desde string
		)
		if err := filas.Scan(&t.NumeroTicket, &t.Productos, &t.VentaID, &t.DispositivoNombre, &t.EsCelular,
			&t.DadoDeBaja, &t.Estado, &t.TotalCentavos, &t.UsuarioNombre, &desde, &t.Medio, &t.MontoCentavos); err != nil {
			return nil, fmt.Errorf("leer ticket en curso: %w", err)
		}
		if t.Desde, err = db.LeerFecha(desde); err != nil {
			return nil, fmt.Errorf("leer el inicio del ticket %d: %w", t.NumeroTicket, err)
		}
		out = append(out, t)
	}
	return out, filas.Err()
}
