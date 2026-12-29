package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// pagosDeLote cuenta los pagos de una conciliacion_lote «cl»: los mismos que suma ResumenTurno (ventas y cobros de cuenta,
// menos los anulados en ese turno).
const pagosDeLote = `max(0, (SELECT count(*) FROM pago p WHERE p.turno_id = cl.turno_id AND (p.venta_id IS NOT NULL OR p.movimiento_cc_id IS NOT NULL)
		AND p.medio = 'TARJETA' AND p.estado = 'APROBADO' AND p.cuenta_cobro_id = cl.cuenta_cobro_id AND p.lote = cl.lote)
	- (SELECT count(*) FROM ` + anuladoDeLote + ` a WHERE a.turno_id = cl.turno_id AND a.cuenta = cl.cuenta_cobro_id AND a.lote = cl.lote))`

// HuboLotes dice si alguna vez se cobró con una terminal cargada a mano.
func (*Repositorio) HuboLotes(ctx context.Context, q db.Ejecutor) (bool, error) {
	var hay bool
	if err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pago WHERE lote IS NOT NULL AND cupon IS NOT NULL)`).Scan(&hay); err != nil {
		return false, fmt.Errorf("buscar cobros con lote: %w", err)
	}
	return hay, nil
}

// anuladoDeLote son los cobros con tarjeta a mano que ya no están en su lote, con el turno en que se anularon: los de
// cuenta (ADR 0126) y los de una venta anulada, que devolvió cada medio entero. La devolución se guarda sin lote (ADR 0024):
// se toma el del cobro. Una venta devuelta en varias veces cuenta en la última; devuelta en parte, no cuenta. El turno sale
// de la fecha y no del pago: lo devuelto contra el fiado no deja un pago (sin turno abierto, cuenta en el siguiente).
const anuladoDeLote = `(SELECT a.turno_id, a.created_at, p.turno_id AS turno_cobro, p.cuenta_cobro_id AS cuenta, p.lote, a.monto_centavos AS monto
		FROM anulacion_cobro_cc a JOIN pago p ON p.id = a.pago_id
		WHERE p.medio = 'TARJETA' AND p.cuenta_cobro_id IS NOT NULL AND p.lote IS NOT NULL
	UNION ALL
	SELECT (SELECT t.id FROM caja_turno t WHERE t.cierre IS NULL OR t.cierre >= d.fecha_hora ORDER BY t.id LIMIT 1),
			d.fecha_hora, p.turno_id, p.cuenta_cobro_id, p.lote, p.monto_centavos
		FROM devolucion d JOIN venta v ON v.id = d.venta_id AND v.estado = 'Anulada' JOIN pago p ON p.venta_id = v.id
		WHERE p.medio = 'TARJETA' AND p.estado = 'APROBADO' AND p.cuenta_cobro_id IS NOT NULL AND p.lote IS NOT NULL
			AND NOT EXISTS (SELECT 1 FROM devolucion d2 WHERE d2.venta_id = v.id AND d2.id > d.id))`

// CierresDeLotes devuelve lo que guardó cada Cierre Z de cada lote y, con ConciliacionID 0, el neto de los turnos que lo
// dejaron afuera porque anularon tanto o más de lo que cobraron (RN-22). Sin conPagos no cuenta los pagos conciliados.
func (*Repositorio) CierresDeLotes(ctx context.Context, q db.Ejecutor, conPagos bool) ([]dominio.CierreLote, error) {
	filas, err := q.QueryContext(ctx, `SELECT x.id, x.turno_id, t.orden, x.cuenta_cobro_id, c.nombre, x.lote, x.pagos, x.esperado_centavos,
			x.declarado_centavos, t.cierre,
			(SELECT group_concat(DISTINCT a.turno_cobro) FROM `+anuladoDeLote+` a
				WHERE a.turno_id = x.turno_id AND a.turno_cobro <> x.turno_id AND a.cuenta = x.cuenta_cobro_id AND a.lote = x.lote)
		FROM (SELECT cl.id, cl.turno_id, cl.cuenta_cobro_id, cl.lote, CASE WHEN ? THEN `+pagosDeLote+` ELSE 0 END AS pagos,
				cl.esperado_centavos, cl.declarado_centavos FROM conciliacion_lote cl
			UNION ALL
			SELECT 0, n.turno_id, n.cuenta_cobro_id, n.lote, SUM(n.pagos), SUM(n.monto), NULL FROM (
				SELECT a.turno_id, a.cuenta AS cuenta_cobro_id, a.lote, -1 AS pagos, -a.monto AS monto FROM `+anuladoDeLote+` a
				UNION ALL
				SELECT p.turno_id, p.cuenta_cobro_id, p.lote, 1, p.monto_centavos FROM pago p
				WHERE p.medio = 'TARJETA' AND p.estado = 'APROBADO' AND (p.venta_id IS NOT NULL OR p.movimiento_cc_id IS NOT NULL)
					AND (p.turno_id, p.cuenta_cobro_id, p.lote) IN (SELECT a.turno_id, a.cuenta, a.lote FROM `+anuladoDeLote+` a)) n
			WHERE NOT EXISTS (SELECT 1 FROM conciliacion_lote cl
				WHERE cl.turno_id = n.turno_id AND cl.cuenta_cobro_id = n.cuenta_cobro_id AND cl.lote = n.lote)
			GROUP BY n.turno_id, n.cuenta_cobro_id, n.lote) x
		JOIN (SELECT id, cierre, row_number() OVER (ORDER BY id) AS orden FROM caja_turno) t ON t.id = x.turno_id
		JOIN cuenta_cobro c ON c.id = x.cuenta_cobro_id
		WHERE t.cierre IS NOT NULL ORDER BY x.id, x.turno_id`, conPagos)
	if err != nil {
		return nil, fmt.Errorf("listar lotes de los cierres: %w", err)
	}
	defer filas.Close()
	var out []dominio.CierreLote
	for filas.Next() {
		var (
			c      dominio.CierreLote
			esp    int64
			decl   sql.NullInt64
			cierre string
			turnos sql.NullString
		)
		if err := filas.Scan(&c.ConciliacionID, &c.TurnoID, &c.Orden, &c.CuentaCobroID, &c.CuentaNombre, &c.Lote,
			&c.CantidadPagos, &esp, &decl, &cierre, &turnos); err != nil {
			return nil, fmt.Errorf("leer lote de un cierre: %w", err)
		}
		if turnos.Valid {
			for t := range strings.SplitSeq(turnos.String, ",") {
				id, err := strconv.ParseInt(t, 10, 64)
				if err != nil {
					return nil, fmt.Errorf("leer los cobros anulados de un lote: %w", err)
				}
				c.AnuladosDe = append(c.AnuladosDe, id)
			}
		}
		if c.Cierre, err = db.LeerFecha(cierre); err != nil {
			return nil, fmt.Errorf("turno %d cierre: %w", c.TurnoID, err)
		}
		c.EsperadoCentavos = dinero.Centavos(esp)
		if decl.Valid {
			d := dinero.Centavos(decl.Int64)
			c.DeclaradoCentavos = &d
		}
		out = append(out, c)
	}
	return out, filas.Err()
}

// ControlesDeLotes devuelve todos los controles, con los cierres que abarca cada uno.
func (*Repositorio) ControlesDeLotes(ctx context.Context, q db.Ejecutor) ([]dominio.ControlLote, error) {
	filas, err := q.QueryContext(ctx, `SELECT k.id, k.cuenta_cobro_id, k.lote, k.esperado_centavos, k.declarado_centavos,
			k.diferencia_centavos, k.cerrado, COALESCE(k.nota, ''), k.usuario_id, u.nombre, k.created_at, x.conciliacion_lote_id
		FROM control_lote k JOIN usuario u ON u.id = k.usuario_id JOIN control_lote_cierre x ON x.control_lote_id = k.id
		ORDER BY k.id, x.conciliacion_lote_id`)
	if err != nil {
		return nil, fmt.Errorf("listar controles de lotes: %w", err)
	}
	defer filas.Close()
	var out []dominio.ControlLote
	for filas.Next() {
		var (
			c              dominio.ControlLote
			esp, decl, dif int64
			creado         string
			conciliacion   int64
		)
		if err := filas.Scan(&c.ID, &c.CuentaCobroID, &c.Lote, &esp, &decl, &dif, &c.Cerrado, &c.Nota, &c.UsuarioID,
			&c.UsuarioNombre, &creado, &conciliacion); err != nil {
			return nil, fmt.Errorf("leer control de lote: %w", err)
		}
		if n := len(out); n == 0 || out[n-1].ID != c.ID {
			if c.CreatedAt, err = db.LeerFecha(creado); err != nil {
				return nil, fmt.Errorf("control de lote %d: %w", c.ID, err)
			}
			c.EsperadoCentavos, c.DeclaradoCentavos, c.DiferenciaCentavos = dinero.Centavos(esp), dinero.Centavos(decl), dinero.Centavos(dif)
			out = append(out, c)
		}
		u := &out[len(out)-1]
		u.Conciliaciones = append(u.Conciliaciones, conciliacion)
	}
	return out, filas.Err()
}

// InsertarControlLote agrega un control y los cierres que abarca (solo agregado).
func (*Repositorio) InsertarControlLote(ctx context.Context, tx db.Ejecutor, c dominio.ControlLote) (int64, error) {
	f := db.Fecha(c.CreatedAt.Truncate(time.Millisecond))
	r, err := tx.ExecContext(ctx, `INSERT INTO control_lote (cuenta_cobro_id, lote, esperado_centavos, declarado_centavos,
		diferencia_centavos, cerrado, nota, usuario_id, created_at) VALUES (?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?)`,
		c.CuentaCobroID, c.Lote, int64(c.EsperadoCentavos), int64(c.DeclaradoCentavos), int64(c.DiferenciaCentavos), c.Cerrado, c.Nota, c.UsuarioID, f)
	if err != nil {
		return 0, fmt.Errorf("guardar el control del lote %s: %w", c.Lote, err)
	}
	id, err := r.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("guardar el control del lote %s: %w", c.Lote, err)
	}
	for _, conciliacion := range c.Conciliaciones {
		if _, err := tx.ExecContext(ctx, `INSERT INTO control_lote_cierre (control_lote_id, conciliacion_lote_id, created_at) VALUES (?, ?, ?)`,
			id, conciliacion, f); err != nil {
			return 0, fmt.Errorf("guardar el cierre %d del control %d: %w", conciliacion, id, err)
		}
	}
	return id, nil
}
