package sqlite

import (
	"context"
	"fmt"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/db"
)

// SinVentas cumple servicio.VentasRecientes mientras no existan las tablas
// de venta (decisión 7): no hay ventas, así que Más usados sale solo con el
// relleno de genéricos y pesables (RF-63). Se mantiene para pruebas unitarias
// sin migración de ventas.
type SinVentas struct{}

var _ servicio.VentasRecientes = SinVentas{}

// Listar no devuelve filas.
func (SinVentas) Listar(context.Context, db.Ejecutor, time.Time, time.Time) ([]dominio.VentaProducto, error) {
	return nil, nil
}

// Ventas cumple servicio.VentasRecientes consultando las tablas reales venta e
// item_venta (RF-63, ADR 0011).
type Ventas struct{}

var _ servicio.VentasRecientes = (*Ventas)(nil)

// NuevoVentas arma el adaptador real de ventas recientes.
func NuevoVentas() *Ventas { return &Ventas{} }

// Listar devuelve cada línea vendida en la ventana [desde, hasta) de ventas
// Confirmada o DevueltaParcial, sin agrupar, excluyendo ajustes/señas/envases,
// líneas puestas en 0 por Supr y líneas devueltas por completo.
func (*Ventas) Listar(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.VentaProducto, error) {
	filas, err := q.QueryContext(ctx, `SELECT v.id, iv.producto_id, v.fecha_hora
		FROM venta v
		JOIN item_venta iv ON iv.venta_id = v.id
		WHERE v.estado IN ('Confirmada', 'DevueltaParcial')
		  AND v.fecha_hora >= ? AND v.fecha_hora < ?
		  AND iv.tipo IN ('PRODUCTO', 'GENERICO', 'PESABLE')
		  AND iv.producto_id IS NOT NULL
		  AND iv.cantidad_milesimas > 0
		  AND iv.devuelto_milesimas < iv.cantidad_milesimas
		ORDER BY v.id, iv.id`, db.Fecha(desde), db.Fecha(hasta))
	if err != nil {
		return nil, fmt.Errorf("listar ventas recientes: %w", err)
	}
	defer filas.Close()

	var out []dominio.VentaProducto
	for filas.Next() {
		var (
			vp    dominio.VentaProducto
			fecha string
		)
		if err := filas.Scan(&vp.VentaID, &vp.ProductoID, &fecha); err != nil {
			return nil, fmt.Errorf("leer venta reciente: %w", err)
		}
		if vp.Fecha, err = db.LeerFecha(fecha); err != nil {
			return nil, fmt.Errorf("fecha de venta %d: %w", vp.VentaID, err)
		}
		out = append(out, vp)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("listar ventas recientes: %w", err)
	}
	return out, nil
}
