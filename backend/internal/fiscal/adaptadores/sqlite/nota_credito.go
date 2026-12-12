package sqlite

import (
	"context"
	"fmt"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

var _ servicio.RepoNC = (*Repositorio)(nil)

// LeerNC lee lo que necesita el reparto y los bloqueos de una devolución: las facturas tipo 11 de la venta con su saldo
// reservable (monto − NC en PendienteCAE o FacturadaCAE), las NC esperando o rechazadas y los pagos digitales aprobados
// por medio (RF-38, E4).
func (*Repositorio) LeerNC(ctx context.Context, q db.Ejecutor, ventaID int64) (servicio.DatosNC, error) {
	var out servicio.DatosNC
	filas, err := q.QueryContext(ctx, `SELECT c.id, COALESCE(c.pago_id, 0), COALESCE(p.medio, ''), c.cuit, c.estado, c.monto_centavos,
			c.monto_centavos - COALESCE((SELECT SUM(n.monto_centavos) FROM comprobante_fiscal n
				WHERE n.cbte_asociado_id = c.id AND n.tipo_cbte = 13 AND n.estado IN ('PendienteCAE', 'FacturadaCAE')), 0)
		FROM comprobante_fiscal c LEFT JOIN pago p ON p.id = c.pago_id
		WHERE c.venta_id = ? AND c.tipo_cbte = 11 AND c.estado <> 'Descartado' ORDER BY c.id`, ventaID)
	if err != nil {
		return out, fmt.Errorf("fiscal: leer las facturas de la venta: %w", err)
	}
	for filas.Next() {
		var f dominio.FacturaNC
		var estado string
		var monto, saldo int64
		if err := filas.Scan(&f.ComprobanteID, &f.PagoID, &f.Medio, &f.CUIT, &estado, &monto, &saldo); err != nil {
			filas.Close()
			return out, err
		}
		f.Estado, f.MontoCentavos, f.SaldoReservable = dominio.EstadoComprobante(estado), dinero.Centavos(monto), dinero.Centavos(saldo)
		out.Facturas = append(out.Facturas, f)
	}
	if err := filas.Err(); err != nil {
		filas.Close()
		return out, err
	}
	filas.Close()

	filas, err = q.QueryContext(ctx, `SELECT estado FROM comprobante_fiscal
		WHERE venta_id = ? AND tipo_cbte = 13 AND estado IN ('PendienteCAE', 'RechazadaARCA')`, ventaID)
	if err != nil {
		return out, fmt.Errorf("fiscal: leer las notas de crédito de la venta: %w", err)
	}
	for filas.Next() {
		var e string
		if err := filas.Scan(&e); err != nil {
			filas.Close()
			return out, err
		}
		if dominio.EstadoComprobante(e) == dominio.PendienteCAE {
			out.NCPendientes++
		} else {
			out.NCRechazadas++
		}
	}
	if err := filas.Err(); err != nil {
		filas.Close()
		return out, err
	}
	filas.Close()

	out.PagosAprobados = map[string]int{}
	filas, err = q.QueryContext(ctx, `SELECT medio, count(*) FROM pago
		WHERE venta_id = ? AND devolucion_id IS NULL AND estado = 'APROBADO' AND medio NOT IN ('EFECTIVO', 'FIADO') GROUP BY medio`, ventaID)
	if err != nil {
		return out, fmt.Errorf("fiscal: leer los pagos de la venta: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var m string
		var n int
		if err := filas.Scan(&m, &n); err != nil {
			return out, err
		}
		out.PagosAprobados[m] = n
	}
	return out, filas.Err()
}

// InsertarNC crea la NC PendienteCAE contra la factura copiando CUIT, punto de venta, venta, receptor y condición IVA
// de ella (RN-16, decisión 8). Sin número ni fecha: los pone el Emisor. El trigger de 0025 es la red del tope.
func (*Repositorio) InsertarNC(ctx context.Context, tx db.Ejecutor, asociadoID int64, monto dinero.Centavos, ahora time.Time) (int64, error) {
	f := db.Fecha(ahora)
	r, err := tx.ExecContext(ctx, `INSERT INTO comprobante_fiscal (venta_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
			condicion_iva_receptor, monto_centavos, cbte_asociado_id, estado, intentos, created_at, updated_at)
		SELECT venta_id, cuit, punto_venta, 13, doc_tipo, doc_nro, condicion_iva_receptor, ?, id, 'PendienteCAE', 0, ?, ?
		FROM comprobante_fiscal WHERE id = ?`, int64(monto), f, f, asociadoID)
	if err != nil {
		return 0, fmt.Errorf("fiscal: crear la nota de crédito: %w", err)
	}
	return r.LastInsertId()
}

// VincularNC guarda el vínculo devolución ↔ NC (tabla devolucion_nc, de solo agregado).
func (*Repositorio) VincularNC(ctx context.Context, tx db.Ejecutor, devolucionID, comprobanteID, ncID int64, monto dinero.Centavos, ahora time.Time) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO devolucion_nc (devolucion_id, comprobante_id, nota_credito_id, monto_centavos, created_at)
		VALUES (?, ?, ?, ?, ?)`, devolucionID, comprobanteID, ncID, int64(monto), db.Fecha(ahora)); err != nil {
		return fmt.Errorf("fiscal: vincular la nota de crédito: %w", err)
	}
	return nil
}
