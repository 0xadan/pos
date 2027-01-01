package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// loteIDs es el tamaño máximo de una lista IN (SQLite admite 32.766 variables, sobra margen).
const loteIDs = 500

// ProductosPorTicket devuelve los productos NORMAL activos de cada venta confirmada de [desde, hasta),
// sin líneas devueltas del todo ni suprimidas (RF-85 a). Ordenado por venta e id de producto.
func (*Repositorio) ProductosPorTicket(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.TicketProductos, error) {
	filas, err := q.QueryContext(ctx, `SELECT iv.venta_id, iv.producto_id FROM venta v
		JOIN item_venta iv ON iv.venta_id = v.id
		JOIN producto p ON p.id = iv.producto_id AND p.tipo = 'NORMAL' AND p.activo = 1
		WHERE v.estado IN ('Confirmada','DevueltaParcial') AND v.fecha_hora >= ? AND v.fecha_hora < ?
		AND iv.tipo = 'PRODUCTO' AND iv.cantidad_milesimas > iv.devuelto_milesimas
		GROUP BY iv.venta_id, iv.producto_id ORDER BY 1, 2`, db.Fecha(desde), db.Fecha(hasta))
	if err != nil {
		return nil, fmt.Errorf("productos por ticket: %w", err)
	}
	defer filas.Close()
	var out []dominio.TicketProductos
	for filas.Next() {
		var venta, prod int64
		if err := filas.Scan(&venta, &prod); err != nil {
			return nil, fmt.Errorf("productos por ticket: %w", err)
		}
		if n := len(out); n == 0 || out[n-1].VentaID != venta {
			out = append(out, dominio.TicketProductos{VentaID: venta})
		}
		out[len(out)-1].ProductoIDs = append(out[len(out)-1].ProductoIDs, prod)
	}
	return out, filas.Err()
}

// VentasDeOferta devuelve los ids de las ventas con alguna línea de la oferta (índice item_venta_oferta).
func (*Repositorio) VentasDeOferta(ctx context.Context, q db.Ejecutor, ofertaID int64) ([]int64, error) {
	filas, err := q.QueryContext(ctx, `SELECT DISTINCT venta_id FROM item_venta WHERE oferta_id = ? ORDER BY venta_id`, ofertaID)
	if err != nil {
		return nil, fmt.Errorf("ventas de la oferta: %w", err)
	}
	defer filas.Close()
	var ids []int64
	for filas.Next() {
		var id int64
		if err := filas.Scan(&id); err != nil {
			return nil, fmt.Errorf("ventas de la oferta: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, filas.Err()
}

func listaIN(ids []int64) (string, []any) {
	marcas := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		marcas[i], args[i] = "?", id
	}
	return "(" + strings.Join(marcas, ",") + ")", args
}

// DatosRentabilidadVentas lee, para esas ventas, lo mismo que DatosRentabilidad: ítems, pagos y todas
// sus devoluciones hasta ahora (sin rango de fechas). Las tarifas las pone el servicio (T-PC5-12).
func (r *Repositorio) DatosRentabilidadVentas(ctx context.Context, q db.Ejecutor, ids []int64) (dominio.DatosRentabilidad, error) {
	d := dominio.DatosRentabilidad{Rubros: map[int64]string{}, Margenes: map[int64]dinero.PuntosBasicos{}, Cuentas: map[int64]string{}}
	if len(ids) == 0 {
		return d, nil
	}
	recorrer := func(que, query string, args []any, fila func(*sql.Rows) error) error {
		filas, err := q.QueryContext(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("rentabilidad de oferta, %s: %w", que, err)
		}
		defer filas.Close()
		for filas.Next() {
			if err := fila(filas); err != nil {
				return fmt.Errorf("rentabilidad de oferta, %s: %w", que, err)
			}
		}
		return filas.Err()
	}
	ventas := map[int64]int{}
	for ini := 0; ini < len(ids); ini += loteIDs {
		lote := ids[ini:min(ini+loteIDs, len(ids))]
		in, args := listaIN(lote)
		estados := `v.estado IN ('Confirmada', 'DevueltaParcial', 'Anulada') AND v.id IN ` + in
		err := recorrer("ventas", `SELECT `+columnasVenta+` FROM venta v WHERE `+estados+` ORDER BY v.fecha_hora, v.id`, args, func(f *sql.Rows) error {
			v, err := escanearVenta(f)
			if err != nil {
				return err
			}
			ventas[v.ID] = len(d.Ventas)
			d.Ventas = append(d.Ventas, dominio.VentaRentabilidad{Venta: v})
			return nil
		})
		if err != nil {
			return d, err
		}
		err = recorrer("ítems", `SELECT `+columnasItem+` FROM item_venta iv JOIN venta v ON v.id = iv.venta_id
			WHERE `+estados+` AND iv.cantidad_milesimas > 0 ORDER BY iv.venta_id, iv.id`, args, func(f *sql.Rows) error {
			it, err := escanearItem(f)
			if err != nil {
				return err
			}
			if i, ok := ventas[it.VentaID]; ok {
				d.Ventas[i].Venta.Items = append(d.Ventas[i].Venta.Items, it)
			}
			return nil
		})
		if err != nil {
			return d, err
		}
		err = recorrer("pagos", `SELECT p.venta_id, `+columnasPagoRent+` FROM pago p JOIN venta v ON v.id = p.venta_id
			WHERE p.estado = 'APROBADO' AND `+estados+` ORDER BY p.id`, args, func(f *sql.Rows) error {
			var ventaID int64
			p, err := escanearPagoRent(f, &ventaID)
			if err != nil {
				return err
			}
			if i, ok := ventas[ventaID]; ok {
				d.Ventas[i].Pagos = append(d.Ventas[i].Pagos, p)
			}
			return nil
		})
		if err != nil {
			return d, err
		}

		devs := map[int64]int{}
		devsDe := `d.tipo = 'VENTA' AND d.venta_id IN ` + in
		err = recorrer("devoluciones", `SELECT d.id, d.fecha_hora, d.monto_centavos FROM devolucion d WHERE `+devsDe+` ORDER BY d.fecha_hora, d.id`, args, func(f *sql.Rows) error {
			var id int64
			var fecha string
			var dev dominio.DevolucionRentabilidad
			if err := f.Scan(&id, &fecha, &dev.MontoCentavos); err != nil {
				return err
			}
			var err error
			if dev.FechaHora, err = db.LeerFecha(fecha); err != nil {
				return err
			}
			devs[id] = len(d.Devoluciones)
			d.Devoluciones = append(d.Devoluciones, dev)
			return nil
		})
		if err != nil {
			return d, err
		}
		err = recorrer("líneas devueltas", `SELECT di.devolucion_id, iv.tipo, iv.producto_id, iv.rubro_id,
			iv.descripcion, di.cantidad_milesimas, iv.unidades_por_pack, di.monto_centavos,
			iv.costo_unitario_centavos, iv.costo_estimado,
			COALESCE(iv.oferta_id, (SELECT aj.oferta_id FROM item_venta aj WHERE aj.item_ajustado_id = iv.id
				AND aj.cantidad_milesimas > 0 AND aj.oferta_id IS NOT NULL LIMIT 1))
			FROM devolucion d
			JOIN devolucion_item di ON di.devolucion_id = d.id
			JOIN item_venta iv ON iv.id = di.item_venta_id
			WHERE `+devsDe+` ORDER BY di.id`, args, func(f *sql.Rows) error {
			var id int64
			var producto, rubro, oferta sql.NullInt64
			var l dominio.LineaDevolucionRentabilidad
			var est int64
			if err := f.Scan(&id, &l.Tipo, &producto, &rubro, &l.Descripcion, &l.CantidadMilesimas, &l.UnidadesPorPack,
				&l.MontoCentavos, &l.CostoUnitarioCentavos, &est, &oferta); err != nil {
				return err
			}
			l.ProductoID, l.RubroID, l.CostoEstimado, l.OfertaID = enteroNulo(producto), enteroNulo(rubro), est == 1, enteroNulo(oferta)
			if i, ok := devs[id]; ok {
				d.Devoluciones[i].Lineas = append(d.Devoluciones[i].Lineas, l)
			}
			return nil
		})
		if err != nil {
			return d, err
		}
		err = recorrer("reintegros", `SELECT p.devolucion_id, p.medio, -p.monto_centavos FROM devolucion d
			JOIN pago p ON p.devolucion_id = d.id WHERE p.estado = 'APROBADO' AND `+devsDe+` ORDER BY p.id`, args, func(f *sql.Rows) error {
			var id int64
			var t dominio.TramoDevolucion
			if err := f.Scan(&id, &t.Medio, &t.MontoCentavos); err != nil {
				return err
			}
			if i, ok := devs[id]; ok {
				d.Devoluciones[i].Tramos = append(d.Devoluciones[i].Tramos, t)
			}
			return nil
		})
		if err != nil {
			return d, err
		}
		err = recorrer("pagos de la venta devuelta", `SELECT d.id, `+columnasPagoRent+` FROM devolucion d
			JOIN pago p ON p.venta_id = d.venta_id WHERE p.estado = 'APROBADO' AND `+devsDe+` ORDER BY p.id`, args, func(f *sql.Rows) error {
			var id int64
			p, err := escanearPagoRent(f, &id)
			if err != nil {
				return err
			}
			if i, ok := devs[id]; ok {
				d.Devoluciones[i].PagosVenta = append(d.Devoluciones[i].PagosVenta, p)
			}
			return nil
		})
		if err != nil {
			return d, err
		}
	}
	for _, c := range []struct {
		que, sql string
		fila     func(*sql.Rows) error
	}{
		{"rubros", "SELECT id, nombre FROM rubro", func(f *sql.Rows) error {
			var id int64
			var n string
			if err := f.Scan(&id, &n); err != nil {
				return err
			}
			d.Rubros[id] = n
			return nil
		}},
		{"márgenes", `SELECT p.id, COALESCE(p.margen_estimado_pb, c.margen_objetivo_pb) FROM producto p JOIN categoria c ON c.id = p.categoria_id`, func(f *sql.Rows) error {
			var id, pb int64
			if err := f.Scan(&id, &pb); err != nil {
				return err
			}
			d.Margenes[id] = dinero.PuntosBasicos(pb)
			return nil
		}},
		{"cuentas", "SELECT id, nombre FROM cuenta_cobro", func(f *sql.Rows) error {
			var id int64
			var n string
			if err := f.Scan(&id, &n); err != nil {
				return err
			}
			d.Cuentas[id] = n
			return nil
		}},
	} {
		if err := recorrer(c.que, c.sql, nil, c.fila); err != nil {
			return d, err
		}
	}
	return d, nil
}

// VendidoPorOferta suma lo vendido (sin lo devuelto) en las líneas de cada oferta: las que llevan su id o
// las ajustadas por un AJUSTE suyo, de ventas confirmadas (RF-85 b, T-NUE-32).
func (*Repositorio) VendidoPorOferta(ctx context.Context, q db.Ejecutor) (map[int64]dinero.Milesimas, error) {
	filas, err := q.QueryContext(ctx, `SELECT x.oferta_id, SUM((l.cantidad_milesimas - l.devuelto_milesimas) * l.unidades_por_pack)
		FROM (SELECT DISTINCT oferta_id, COALESCE(item_ajustado_id, id) AS linea FROM item_venta
			WHERE oferta_id IS NOT NULL AND cantidad_milesimas > 0) x
		JOIN item_venta l ON l.id = x.linea AND l.tipo IN ('PRODUCTO', 'PESABLE')
		JOIN venta v ON v.id = l.venta_id AND v.estado IN ('Confirmada', 'DevueltaParcial')
		GROUP BY x.oferta_id`)
	if err != nil {
		return nil, fmt.Errorf("vendido por oferta: %w", err)
	}
	defer filas.Close()
	out := map[int64]dinero.Milesimas{}
	for filas.Next() {
		var id, n int64
		if err := filas.Scan(&id, &n); err != nil {
			return nil, fmt.Errorf("vendido por oferta: %w", err)
		}
		out[id] = dinero.Milesimas(n)
	}
	return out, filas.Err()
}

// VentasConOfertas devuelve, por oferta, las ventas confirmadas de [desde, hasta) con alguna línea suya.
func (*Repositorio) VentasConOfertas(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) (map[int64][]int64, error) {
	filas, err := q.QueryContext(ctx, `SELECT DISTINCT iv.oferta_id, v.id FROM venta v JOIN item_venta iv ON iv.venta_id = v.id
		WHERE v.estado IN ('Confirmada', 'DevueltaParcial') AND v.fecha_hora >= ? AND v.fecha_hora < ? AND iv.oferta_id IS NOT NULL
		ORDER BY 1, 2`, db.Fecha(desde), db.Fecha(hasta))
	if err != nil {
		return nil, fmt.Errorf("ventas con ofertas: %w", err)
	}
	defer filas.Close()
	out := map[int64][]int64{}
	for filas.Next() {
		var oferta, venta int64
		if err := filas.Scan(&oferta, &venta); err != nil {
			return nil, fmt.Errorf("ventas con ofertas: %w", err)
		}
		out[oferta] = append(out[oferta], venta)
	}
	return out, filas.Err()
}

// UnidadesPorTicketDeOferta suma, por venta confirmada, las unidades (sin lo devuelto) de las líneas que llevan la
// oferta o que ajusta un AJUSTE suyo.
func (*Repositorio) UnidadesPorTicketDeOferta(ctx context.Context, q db.Ejecutor, ofertaID int64) ([]int64, error) {
	filas, err := q.QueryContext(ctx, `SELECT SUM((l.cantidad_milesimas - l.devuelto_milesimas) * l.unidades_por_pack) / 1000
		FROM (SELECT DISTINCT COALESCE(item_ajustado_id, id) AS linea FROM item_venta
			WHERE oferta_id = ? AND cantidad_milesimas > 0) x
		JOIN item_venta l ON l.id = x.linea AND l.tipo = 'PRODUCTO'
		JOIN venta v ON v.id = l.venta_id AND v.estado IN ('Confirmada', 'DevueltaParcial')
		GROUP BY l.venta_id HAVING SUM(l.cantidad_milesimas - l.devuelto_milesimas) > 0`, ofertaID)
	if err != nil {
		return nil, fmt.Errorf("unidades por ticket de la oferta %d: %w", ofertaID, err)
	}
	defer filas.Close()
	var out []int64
	for filas.Next() {
		var n int64
		if err := filas.Scan(&n); err != nil {
			return nil, fmt.Errorf("unidades por ticket de la oferta %d: %w", ofertaID, err)
		}
		out = append(out, n)
	}
	return out, filas.Err()
}

// VendidoEnOferta separa las unidades de los gramos vendidos en las líneas de una oferta.
func (*Repositorio) VendidoEnOferta(ctx context.Context, q db.Ejecutor, ofertaID int64) (dinero.Milesimas, dinero.Milesimas, error) {
	var unidades, gramos int64
	err := q.QueryRowContext(ctx, `SELECT
		COALESCE(SUM(CASE WHEN l.tipo = 'PRODUCTO' THEN (l.cantidad_milesimas - l.devuelto_milesimas) * l.unidades_por_pack END), 0),
		COALESCE(SUM(CASE WHEN l.tipo = 'PESABLE' THEN l.cantidad_milesimas - l.devuelto_milesimas END), 0)
		FROM (SELECT DISTINCT COALESCE(item_ajustado_id, id) AS linea FROM item_venta WHERE oferta_id = ? AND cantidad_milesimas > 0) x
		JOIN item_venta l ON l.id = x.linea AND l.tipo IN ('PRODUCTO', 'PESABLE')
		JOIN venta v ON v.id = l.venta_id AND v.estado IN ('Confirmada', 'DevueltaParcial')`, ofertaID).Scan(&unidades, &gramos)
	if err != nil {
		return 0, 0, fmt.Errorf("vendido en la oferta %d: %w", ofertaID, err)
	}
	return dinero.Milesimas(unidades), dinero.Milesimas(gramos), nil
}

// VendidoDeProductos es VendidoDeProducto de varios, en una sola consulta.
func (*Repositorio) VendidoDeProductos(ctx context.Context, q db.Ejecutor, ids []int64, desde, hasta time.Time) (map[int64]dinero.Milesimas, error) {
	out := map[int64]dinero.Milesimas{}
	if len(ids) == 0 {
		return out, nil
	}
	args := []any{db.Fecha(desde), db.Fecha(hasta)}
	for _, id := range ids {
		args = append(args, id)
	}
	filas, err := q.QueryContext(ctx, `SELECT iv.producto_id, SUM((iv.cantidad_milesimas - iv.devuelto_milesimas) * iv.unidades_por_pack)
		FROM item_venta iv JOIN venta v ON v.id = iv.venta_id
		WHERE iv.tipo IN ('PRODUCTO', 'PESABLE') AND v.estado IN ('Confirmada', 'DevueltaParcial')
		AND v.fecha_hora >= ? AND v.fecha_hora < ? AND iv.producto_id IN (`+strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")+`)
		GROUP BY iv.producto_id`, args...)
	if err != nil {
		return nil, fmt.Errorf("vendido de los productos: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var id, n int64
		if err := filas.Scan(&id, &n); err != nil {
			return nil, fmt.Errorf("vendido de los productos: %w", err)
		}
		out[id] = dinero.Milesimas(n)
	}
	return out, filas.Err()
}

// VendidoDeProducto suma lo vendido del producto en [desde, hasta), sin lo devuelto.
func (*Repositorio) VendidoDeProducto(ctx context.Context, q db.Ejecutor, productoID int64, desde, hasta time.Time) (dinero.Milesimas, error) {
	var n int64
	err := q.QueryRowContext(ctx, `SELECT COALESCE(SUM((iv.cantidad_milesimas - iv.devuelto_milesimas) * iv.unidades_por_pack), 0)
		FROM item_venta iv JOIN venta v ON v.id = iv.venta_id
		WHERE iv.producto_id = ? AND iv.tipo IN ('PRODUCTO', 'PESABLE') AND v.estado IN ('Confirmada', 'DevueltaParcial')
		AND v.fecha_hora >= ? AND v.fecha_hora < ?`, productoID, db.Fecha(desde), db.Fecha(hasta)).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("vendido del producto %d: %w", productoID, err)
	}
	return dinero.Milesimas(n), nil
}
