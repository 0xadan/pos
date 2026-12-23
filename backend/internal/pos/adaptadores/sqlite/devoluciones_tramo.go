package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

const columnasDevolucionTramo = `d.id, d.venta_id, v.numero_ticket, d.intento_id, d.turno_id, d.dispositivo_id,
	d.usuario_id, d.autorizado_por, d.cuenta_cobro_id, c.nombre, d.medio, d.monto_centavos, d.modo, d.estado,
	d.clave_idempotencia, d.created_at
	FROM devolucion_tramo d JOIN venta v ON v.id = d.venta_id JOIN cuenta_cobro c ON c.id = d.cuenta_cobro_id`

// IntentoConFacturaVigente busca la factura del cobro recibido de la misma plata que el intento.
func (*Repositorio) IntentoConFacturaVigente(ctx context.Context, q db.Ejecutor, intentoID int64) (bool, error) {
	var hay bool
	err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM intento_cobro i
		JOIN cobro_recibido cr ON cr.id_externo = CAST(json_extract(i.respuesta_json, '$.id_externo') AS TEXT)
		JOIN comprobante_fiscal f ON f.cobro_recibido_id = cr.id AND f.tipo_cbte = 11
		WHERE i.id = ? AND f.estado NOT IN ('Descartado', 'AnuladaConNC'))`, intentoID).Scan(&hay)
	if err != nil {
		return false, fmt.Errorf("buscar la factura del intento %d: %w", intentoID, err)
	}
	return hay, nil
}

// InsertarDevolucionTramo agrega la devolución de una parte ya cobrada; la base impide dos del mismo intento.
func (*Repositorio) InsertarDevolucionTramo(ctx context.Context, tx db.Ejecutor, d servicio.DevolucionTramo) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO devolucion_tramo (venta_id, intento_id, turno_id, dispositivo_id,
		usuario_id, autorizado_por, cuenta_cobro_id, medio, monto_centavos, modo, estado, clave_idempotencia, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		d.VentaID, d.IntentoID, d.TurnoID, d.DispositivoID, d.UsuarioID, d.AutorizadoPor, d.CuentaCobroID, d.Medio,
		int64(d.MontoCentavos), d.Modo, d.Estado, d.Clave, db.Fecha(d.CreadaEn))
	if err != nil {
		return fmt.Errorf("guardar devolución del intento %d: %w", d.IntentoID, err)
	}
	return nil
}

// CambiarDevolucionTramo pasa de desde a hacia; false si ya no estaba en desde.
func (*Repositorio) CambiarDevolucionTramo(ctx context.Context, tx db.Ejecutor, id int64, desde, hacia string, en time.Time) (bool, error) {
	res, err := tx.ExecContext(ctx, `UPDATE devolucion_tramo SET estado = ?, resuelta_at = ? WHERE id = ? AND estado = ?`,
		hacia, db.Fecha(en), id, desde)
	if err != nil {
		return false, fmt.Errorf("cambiar devolución %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// DevolucionesTramoDeVenta lista las devoluciones de la venta, por id.
func (*Repositorio) DevolucionesTramoDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) ([]servicio.DevolucionTramo, error) {
	return listarDevolucionesTramo(ctx, q, "d.venta_id = ?", ventaID)
}

// DevolucionesTramoSinResolver lista las que faltan: en duda o a devolver a mano.
func (*Repositorio) DevolucionesTramoSinResolver(ctx context.Context, q db.Ejecutor) ([]servicio.DevolucionTramo, error) {
	return listarDevolucionesTramo(ctx, q, "d.estado IN ('PENDIENTE', 'A_MANO')")
}

// LeerDevolucionTramo lee una devolución.
func (*Repositorio) LeerDevolucionTramo(ctx context.Context, q db.Ejecutor, id int64) (servicio.DevolucionTramo, bool, error) {
	d, err := escanearDevolucionTramo(q.QueryRowContext(ctx,
		"SELECT "+columnasDevolucionTramo+" WHERE d.id = ?", id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.DevolucionTramo{}, false, nil
	}
	return d, err == nil, err
}

func listarDevolucionesTramo(ctx context.Context, q db.Ejecutor, condicion string, args ...any) ([]servicio.DevolucionTramo, error) {
	filas, err := q.QueryContext(ctx, "SELECT "+columnasDevolucionTramo+" WHERE "+condicion+" ORDER BY d.id", args...)
	if err != nil {
		return nil, fmt.Errorf("listar devoluciones de partes: %w", err)
	}
	defer filas.Close()
	out := []servicio.DevolucionTramo{}
	for filas.Next() {
		d, err := escanearDevolucionTramo(filas.Scan)
		if err != nil {
			return nil, fmt.Errorf("leer devolución de parte: %w", err)
		}
		out = append(out, d)
	}
	return out, filas.Err()
}

func escanearDevolucionTramo(scan func(...any) error) (servicio.DevolucionTramo, error) {
	var (
		d     servicio.DevolucionTramo
		monto int64
		cre   string
	)
	if err := scan(&d.ID, &d.VentaID, &d.VentaNumeroTicket, &d.IntentoID, &d.TurnoID, &d.DispositivoID, &d.UsuarioID,
		&d.AutorizadoPor, &d.CuentaCobroID, &d.CuentaNombre, &d.Medio, &monto, &d.Modo, &d.Estado, &d.Clave, &cre); err != nil {
		return d, err
	}
	d.MontoCentavos = dinero.Centavos(monto)
	var err error
	d.CreadaEn, err = db.LeerFecha(cre)
	return d, err
}
