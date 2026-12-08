package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// LeerVentaPorID devuelve cualquier venta por ID con sus ítems activos, o nil si no existe.
func (r *Repositorio) LeerVentaPorID(ctx context.Context, q db.Ejecutor, ventaID int64) (*dominio.Venta, error) {
	return r.leerVenta(ctx, q,
		`SELECT `+columnasVenta+` FROM venta WHERE id = ?`,
		ventaID)
}

// ListarVentas devuelve ventas confirmadas, parcialmente devueltas o anuladas
// ordenadas por fecha_hora DESC, id DESC, opcionalmente filtradas por numero_ticket.
func (r *Repositorio) ListarVentas(ctx context.Context, q db.Ejecutor, numeroTicket *int64, limite int) ([]servicio.VentaResumen, error) {
	return r.ListarVentasEntre(ctx, q, nil, nil, numeroTicket, limite)
}

// ListarVentasEntre es ListarVentas acotado a [desde, hasta); nil es sin límite.
func (*Repositorio) ListarVentasEntre(ctx context.Context, q db.Ejecutor, desde, hasta *time.Time, numeroTicket *int64, limite int) ([]servicio.VentaResumen, error) {
	if limite <= 0 {
		limite = 50
	}
	query := `SELECT
		v.id, v.numero_ticket, v.turno_id, v.dispositivo_id, v.cliente_id, c.nombre,
		v.fecha_hora, v.total_final_centavos,
		COALESCE((SELECT SUM(d.monto_centavos) FROM devolucion d WHERE d.venta_id = v.id), 0),
		v.estado
		FROM venta v
		LEFT JOIN cliente c ON c.id = v.cliente_id
		WHERE v.estado IN ('Confirmada', 'DevueltaParcial', 'Anulada')`
	var args []any
	if desde != nil {
		query += ` AND v.fecha_hora >= ?`
		args = append(args, db.Fecha(*desde))
	}
	if hasta != nil {
		query += ` AND v.fecha_hora < ?`
		args = append(args, db.Fecha(*hasta))
	}
	if numeroTicket != nil {
		query += ` AND v.numero_ticket = ?`
		args = append(args, *numeroTicket)
	}
	query += ` ORDER BY v.fecha_hora DESC, v.id DESC LIMIT ?`
	args = append(args, limite)

	filas, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listar ventas: %w", err)
	}
	defer filas.Close()

	out := []servicio.VentaResumen{}
	for filas.Next() {
		var (
			vr         servicio.VentaResumen
			cliID      sql.NullInt64
			cliNombre  sql.NullString
			fechaHora  string
			totalFinal int64
			devuelto   int64
			estado     string
		)
		if err := filas.Scan(&vr.ID, &vr.NumeroTicket, &vr.TurnoID, &vr.DispositivoID,
			&cliID, &cliNombre, &fechaHora, &totalFinal, &devuelto, &estado); err != nil {
			return nil, fmt.Errorf("leer resumen de venta: %w", err)
		}
		vr.ClienteID = enteroNulo(cliID)
		vr.ClienteNombre = textoNulo(cliNombre)
		var err error
		if vr.FechaHora, err = db.LeerFecha(fechaHora); err != nil {
			return nil, fmt.Errorf("venta %d fecha_hora: %w", vr.ID, err)
		}
		vr.TotalFinalCentavos = dinero.Centavos(totalFinal)
		vr.DevueltoCentavos = dinero.Centavos(devuelto)
		rem := vr.TotalFinalCentavos - vr.DevueltoCentavos
		if rem < 0 {
			rem = 0
		}
		vr.RemanenteCentavos = rem
		vr.Estado = dominio.EstadoVenta(estado)
		out = append(out, vr)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("listar ventas: %w", err)
	}
	return out, nil
}

// ActualizarDevueltoItem actualiza devuelto_milesimas de un ítem de una venta
// Confirmada o DevueltaParcial (debe ejecutarse antes de pasar venta.estado a Anulada).
func (*Repositorio) ActualizarDevueltoItem(ctx context.Context, tx db.Ejecutor, ventaID, itemID int64, devueltoMilesimas dinero.Milesimas) error {
	res, err := tx.ExecContext(ctx, `UPDATE item_venta
		SET devuelto_milesimas = ?
		WHERE id = ? AND venta_id = ?`,
		int64(devueltoMilesimas), itemID, ventaID)
	return exigirUnaFila(res, err, fmt.Sprintf("actualizar devuelto de ítem %d", itemID), dominio.ErrNoExiste)
}

// InsertarDevolucion inserta un registro en devolucion (solo agregado) y devuelve su id.
func (*Repositorio) InsertarDevolucion(ctx context.Context, tx db.Ejecutor, d servicio.Devolucion) (int64, error) {
	res, err := tx.ExecContext(ctx, `INSERT INTO devolucion
		(venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		entero(d.VentaID), string(d.Tipo), d.UsuarioID, entero(d.AutorizadoPor),
		d.Motivo, bit(d.Total), int64(d.MontoCentavos), db.Fecha(d.FechaHora), db.Fecha(d.CreatedAt))
	if err != nil {
		return 0, fmt.Errorf("guardar devolución: %w", err)
	}
	return res.LastInsertId()
}

// InsertarDevolucionItems guarda las líneas de una devolución (solo agregado).
func (*Repositorio) InsertarDevolucionItems(ctx context.Context, tx db.Ejecutor, devolucionID int64, items []dominio.ItemADevolver, creado time.Time) error {
	for _, it := range items {
		if _, err := tx.ExecContext(ctx, `INSERT INTO devolucion_item
			(devolucion_id, item_venta_id, cantidad_milesimas, monto_centavos, created_at)
			VALUES (?, ?, ?, ?, ?)`,
			devolucionID, it.ItemID, int64(it.CantidadMilesimas), int64(it.MontoCentavos), db.Fecha(creado)); err != nil {
			return fmt.Errorf("guardar línea de la devolución %d: %w", devolucionID, err)
		}
	}
	return nil
}

// ListarDevolucionesDeVenta devuelve las devoluciones de una venta ordenadas por id ASC.
func (*Repositorio) ListarDevolucionesDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) ([]servicio.Devolucion, error) {
	filas, err := q.QueryContext(ctx, `SELECT
		id, venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at
		FROM devolucion
		WHERE venta_id = ?
		ORDER BY id ASC`, ventaID)
	if err != nil {
		return nil, fmt.Errorf("listar devoluciones de venta %d: %w", ventaID, err)
	}
	defer filas.Close()

	out := []servicio.Devolucion{}
	for filas.Next() {
		var (
			d                 servicio.Devolucion
			vID, autPor       sql.NullInt64
			tipo              string
			totalInt, monto   int64
			fechaHora, creado string
		)
		if err := filas.Scan(&d.ID, &vID, &tipo, &d.UsuarioID, &autPor, &d.Motivo, &totalInt, &monto, &fechaHora, &creado); err != nil {
			return nil, fmt.Errorf("leer devolución de venta %d: %w", ventaID, err)
		}
		d.VentaID = enteroNulo(vID)
		d.Tipo = servicio.TipoDevolucion(tipo)
		d.AutorizadoPor = enteroNulo(autPor)
		d.Total = totalInt == 1
		d.MontoCentavos = dinero.Centavos(monto)
		var err error
		if d.FechaHora, err = db.LeerFecha(fechaHora); err != nil {
			return nil, fmt.Errorf("devolución %d fecha_hora: %w", d.ID, err)
		}
		if d.CreatedAt, err = db.LeerFecha(creado); err != nil {
			return nil, fmt.Errorf("devolución %d created_at: %w", d.ID, err)
		}
		out = append(out, d)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("listar devoluciones de venta %d: %w", ventaID, err)
	}
	return out, nil
}
