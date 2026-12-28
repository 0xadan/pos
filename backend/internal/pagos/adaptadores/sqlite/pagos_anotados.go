package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// PagosAnotadosPosibles lista los pagos digitales de venta o de cobro de cuenta aprobados a mano, sin id externo de
// Mercado Pago ni cobro recibido unido y sin anular, de cualquier cuenta, que entran en la búsqueda (RN-23). El más parecido primero.
func (*Repositorio) PagosAnotadosPosibles(ctx context.Context, q db.Ejecutor, b dominio.BusquedaPagoAnotado) ([]dominio.CandidatoPagoAnotado, error) {
	filas, err := q.QueryContext(ctx, `SELECT p.id, p.created_at, p.medio, p.monto_centavos, p.cuenta_cobro_id,
			COALESCE(cc.nombre, ''), v.numero_ticket, p.movimiento_cc_id IS NOT NULL, COALESCE(c.nombre, ''),
			f.estado, f.numero, f.punto_venta
		FROM pago p
		LEFT JOIN cuenta_cobro cc ON cc.id = p.cuenta_cobro_id
		LEFT JOIN venta v ON v.id = p.venta_id
		LEFT JOIN movimiento_cc m ON m.id = p.movimiento_cc_id
		LEFT JOIN cliente c ON c.id = COALESCE(m.cliente_id, v.cliente_id)
		LEFT JOIN comprobante_fiscal f ON f.id = (SELECT x.id FROM comprobante_fiscal x WHERE x.pago_id = p.id AND x.tipo_cbte = 11
			AND x.estado <> 'Descartado' ORDER BY x.estado = 'AnuladaConNC', x.id DESC LIMIT 1) -- una por pago: la vigente gana (ADR 0124)
		WHERE (p.venta_id IS NOT NULL OR p.movimiento_cc_id IS NOT NULL) AND p.devolucion_id IS NULL
			AND p.medio IN ('TRANSFERENCIA', 'QR', 'TARJETA') AND p.estado = 'APROBADO'
			AND p.aprobado_manual = 1 AND p.id_externo IS NULL
			AND p.created_at BETWEEN ?1 AND ?2
			AND (p.monto_centavos = ?3
				OR (p.created_at >= ?4 AND p.created_at < ?5 AND abs(p.monto_centavos - ?3) <= ?6))
			AND NOT EXISTS (SELECT 1 FROM cobro_recibido r WHERE r.pago_id = p.id)
			AND NOT EXISTS (SELECT 1 FROM anulacion_cobro_cc n WHERE n.pago_id = p.id)
		ORDER BY abs(p.monto_centavos - ?3), p.id DESC LIMIT 20`,
		db.Fecha(b.Desde), db.Fecha(b.Hasta), int64(b.Monto), db.Fecha(b.DiaDesde), db.Fecha(b.DiaHasta), int64(b.Margen))
	if err != nil {
		return nil, fmt.Errorf("buscar pagos anotados a mano: %w", err)
	}
	defer filas.Close()
	var out []dominio.CandidatoPagoAnotado
	for filas.Next() {
		var (
			c                             dominio.CandidatoPagoAnotado
			creado                        string
			monto                         int64
			cuenta, ticket, numero, punto sql.NullInt64
			estado                        sql.NullString
		)
		if err := filas.Scan(&c.PagoID, &creado, &c.Medio, &monto, &cuenta, &c.Cuenta, &ticket, &c.DeCuenta, &c.Cliente,
			&estado, &numero, &punto); err != nil {
			return nil, fmt.Errorf("leer el pago anotado: %w", err)
		}
		if c.Fecha, err = db.LeerFecha(creado); err != nil {
			return nil, err
		}
		c.Monto = dinero.Centavos(monto)
		if cuenta.Valid {
			c.CuentaCobroID = &cuenta.Int64
		}
		if ticket.Valid {
			c.VentaTicket = &ticket.Int64
		}
		if estado.Valid {
			c.Factura = &dominio.FacturaDePago{Estado: estado.String, PuntoVenta: int(punto.Int64)}
			if numero.Valid {
				c.Factura.Numero = &numero.Int64
			}
		}
		out = append(out, c)
	}
	return out, filas.Err()
}
