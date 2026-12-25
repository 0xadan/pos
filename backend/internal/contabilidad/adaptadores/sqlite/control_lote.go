package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// pagosDeLote cuenta los pagos de una conciliacion_lote «cl»: los mismos que suma ResumenTurno (ventas y cobros de cuenta,
// menos los anulados en ese turno).
const pagosDeLote = `max(0, (SELECT count(*) FROM pago p WHERE p.turno_id = cl.turno_id AND (p.venta_id IS NOT NULL OR p.movimiento_cc_id IS NOT NULL)
		AND p.medio = 'TARJETA' AND p.estado = 'APROBADO' AND p.cuenta_cobro_id = cl.cuenta_cobro_id AND p.lote = cl.lote)
	- (SELECT count(*) FROM anulacion_cobro_cc a JOIN pago p ON p.id = a.pago_id WHERE a.turno_id = cl.turno_id
		AND p.medio = 'TARJETA' AND p.cuenta_cobro_id = cl.cuenta_cobro_id AND p.lote = cl.lote))`

// HuboLotes dice si alguna vez se cobró con una terminal cargada a mano.
func (*Repositorio) HuboLotes(ctx context.Context, q db.Ejecutor) (bool, error) {
	var hay bool
	if err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pago WHERE lote IS NOT NULL AND cupon IS NOT NULL)`).Scan(&hay); err != nil {
		return false, fmt.Errorf("buscar cobros con lote: %w", err)
	}
	return hay, nil
}

// CierresDeLotes devuelve lo que guardó cada Cierre Z de cada lote. Sin conPagos no cuenta los pagos.
func (*Repositorio) CierresDeLotes(ctx context.Context, q db.Ejecutor, conPagos bool) ([]dominio.CierreLote, error) {
	filas, err := q.QueryContext(ctx, `SELECT cl.id, cl.turno_id, t.orden, cl.cuenta_cobro_id, c.nombre, cl.lote,
			CASE WHEN ? THEN `+pagosDeLote+` ELSE 0 END, cl.esperado_centavos, cl.declarado_centavos, t.cierre
		FROM conciliacion_lote cl
		JOIN (SELECT id, cierre, row_number() OVER (ORDER BY id) AS orden FROM caja_turno) t ON t.id = cl.turno_id
		JOIN cuenta_cobro c ON c.id = cl.cuenta_cobro_id
		WHERE t.cierre IS NOT NULL ORDER BY cl.id`, conPagos)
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
		)
		if err := filas.Scan(&c.ConciliacionID, &c.TurnoID, &c.Orden, &c.CuentaCobroID, &c.CuentaNombre, &c.Lote,
			&c.CantidadPagos, &esp, &decl, &cierre); err != nil {
			return nil, fmt.Errorf("leer lote de un cierre: %w", err)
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
