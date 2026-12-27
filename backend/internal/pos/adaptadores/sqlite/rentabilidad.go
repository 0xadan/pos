package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

const columnasPagoRent = `p.medio, p.cuenta_cobro_id, p.cuotas, p.monto_centavos, p.comision_real_centavos, p.created_at`

func escanearPagoRent(f *sql.Rows, extra ...any) (dominio.PagoRentabilidad, error) {
	var p dominio.PagoRentabilidad
	var cuenta, cuotas, real sql.NullInt64
	var fecha string
	dst := append(extra, &p.Medio, &cuenta, &cuotas, &p.MontoCentavos, &real, &fecha)
	if err := f.Scan(dst...); err != nil {
		return p, err
	}
	p.CuentaCobroID = enteroNulo(cuenta)
	if cuotas.Valid {
		c := int(cuotas.Int64)
		p.Cuotas = &c
	}
	if real.Valid {
		v := dinero.Centavos(real.Int64)
		p.ComisionReal = &v
	}
	var err error
	p.Fecha, err = db.LeerFecha(fecha)
	return p, err
}

// DatosRentabilidad lee en lote lo que necesita la rentabilidad de [desde, hasta)
// (RF-22, RN-26). Las tarifas las pone el servicio (vienen del módulo pagos). Es todo el período de una vez: la
// rentabilidad lo pide por tramos con VentasRentabilidad y DatosRentabilidadSinVentas.
func (r *Repositorio) DatosRentabilidad(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) (dominio.DatosRentabilidad, error) {
	d, err := r.DatosRentabilidadSinVentas(ctx, q, desde, hasta)
	if err != nil {
		return d, err
	}
	d.Ventas, err = r.VentasRentabilidad(ctx, q, desde, hasta)
	return d, err
}

// VentasRentabilidad lee las ventas de [desde, hasta) con sus ítems y pagos aprobados, por fecha: la misma lectura que
// el informe de ventas (misma clave, mismos importes). La rentabilidad la llama por tramos de días para no tener en
// memoria las de todo el período (auditoría 2026-12-26, B-016).
func (*Repositorio) VentasRentabilidad(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.VentaRentabilidad, error) {
	rango := []any{db.Fecha(desde), db.Fecha(hasta)}
	lista, ventas, err := ventasConItems(ctx, q, "informe", rango)
	if err != nil {
		return nil, err
	}
	out := make([]dominio.VentaRentabilidad, len(lista))
	for i, v := range lista {
		out[i].Venta = v
	}
	err = recorrerFilas(ctx, q, "rentabilidad, pagos", `SELECT p.venta_id, `+columnasPagoRent+` FROM pago p
		JOIN venta v ON v.id = p.venta_id
		WHERE p.estado = 'APROBADO' AND `+ventasDelPeriodo+` ORDER BY p.id`, rango, func(f *sql.Rows) error {
		var ventaID int64
		p, err := escanearPagoRent(f, &ventaID)
		if err != nil {
			return err
		}
		if i, ok := ventas[ventaID]; ok {
			out[i].Pagos = append(out[i].Pagos, p)
		}
		return nil
	})
	return out, err
}

// DatosRentabilidadSinVentas lee lo que la rentabilidad de [desde, hasta) necesita además de las ventas: devoluciones,
// cobros de cuenta, cobros recibidos, rubros, márgenes y cuentas.
func (*Repositorio) DatosRentabilidadSinVentas(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) (dominio.DatosRentabilidad, error) {
	d := dominio.DatosRentabilidad{Margenes: map[int64]dinero.PuntosBasicos{}, Cuentas: map[int64]string{}}
	rango := []any{db.Fecha(desde), db.Fecha(hasta)}
	recorrer := func(que, query string, args []any, fila func(*sql.Rows) error) error {
		return recorrerFilas(ctx, q, "rentabilidad, "+que, query, args, fila)
	}
	var err error
	if d.Rubros, err = leerRubros(ctx, q, "informe"); err != nil {
		return d, err
	}

	devs := map[int64]int{}
	ventaDe := map[int64]int64{}
	err = recorrer("devoluciones", `SELECT d.id, d.venta_id, d.fecha_hora, d.monto_centavos FROM devolucion d
		WHERE `+devsDelPeriodo+` ORDER BY d.fecha_hora, d.id`, rango, func(f *sql.Rows) error {
		var id, ventaID int64
		var fecha string
		var dev dominio.DevolucionRentabilidad
		if err := f.Scan(&id, &ventaID, &fecha, &dev.MontoCentavos); err != nil {
			return err
		}
		var err error
		if dev.FechaHora, err = db.LeerFecha(fecha); err != nil {
			return err
		}
		devs[id] = len(d.Devoluciones)
		ventaDe[id] = ventaID
		d.Devoluciones = append(d.Devoluciones, dev)
		return nil
	})
	if err != nil {
		return d, err
	}
	err = recorrer("líneas devueltas", `SELECT di.devolucion_id, iv.tipo, iv.producto_id, iv.rubro_id,
		iv.descripcion, di.cantidad_milesimas, iv.unidades_por_pack, di.monto_centavos,
		iv.costo_unitario_centavos, iv.costo_estimado
		FROM devolucion d
		JOIN devolucion_item di ON di.devolucion_id = d.id
		JOIN item_venta iv ON iv.id = di.item_venta_id
		WHERE `+devsDelPeriodo+` ORDER BY di.id`, rango, func(f *sql.Rows) error {
		var id int64
		var producto, rubro sql.NullInt64
		var l dominio.LineaDevolucionRentabilidad
		var est int64
		if err := f.Scan(&id, &l.Tipo, &producto, &rubro, &l.Descripcion, &l.CantidadMilesimas, &l.UnidadesPorPack,
			&l.MontoCentavos, &l.CostoUnitarioCentavos, &est); err != nil {
			return err
		}
		l.ProductoID, l.RubroID, l.CostoEstimado = enteroNulo(producto), enteroNulo(rubro), est == 1
		if i, ok := devs[id]; ok {
			d.Devoluciones[i].Lineas = append(d.Devoluciones[i].Lineas, l)
		}
		return nil
	})
	if err != nil {
		return d, err
	}
	err = recorrer("reintegros", `SELECT p.devolucion_id, p.medio, -SUM(p.monto_centavos) FROM devolucion d
		JOIN pago p ON p.devolucion_id = d.id
		WHERE p.estado = 'APROBADO' AND `+devsDelPeriodo+` GROUP BY p.devolucion_id, p.medio ORDER BY MIN(p.id)`, rango, func(f *sql.Rows) error {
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
	// Pagos de la venta original (pueden ser de antes del período): de ahí sale la comisión que se revierte.
	err = recorrer("pagos de la venta devuelta", `SELECT d.id, `+columnasPagoRent+` FROM devolucion d
		JOIN pago p ON p.venta_id = d.venta_id
		WHERE p.estado = 'APROBADO' AND `+devsDelPeriodo+` ORDER BY p.id`, rango, func(f *sql.Rows) error {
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

	// De un cobro anulado cuenta solo la comisión que Mercado Pago cobró de verdad, nunca una estimada (ADR 0126).
	err = recorrer("pagos de cuenta corriente", `SELECT p.medio, p.cuenta_cobro_id, p.cuotas, p.monto_centavos, p.real, p.created_at FROM (
			SELECT x.*, n.id IS NOT NULL AS anulado, COALESCE(x.comision_real_centavos, CASE WHEN n.id IS NOT NULL THEN
				(SELECT r.comision_real_centavos FROM cobro_recibido r WHERE r.pago_id = x.id) END) AS real
			FROM pago x LEFT JOIN anulacion_cobro_cc n ON n.pago_id = x.id) p
		WHERE p.movimiento_cc_id IS NOT NULL AND p.estado = 'APROBADO' AND p.created_at >= ? AND p.created_at < ?
			AND (p.anulado = 0 OR p.real IS NOT NULL)
		ORDER BY p.id`, rango, func(f *sql.Rows) error {
		p, err := escanearPagoRent(f)
		if err != nil {
			return err
		}
		d.PagosCC = append(d.PagosCC, p)
		return nil
	})
	if err != nil {
		return d, err
	}
	err = recorrer("cobros recibidos", `SELECT tipo, cuenta_cobro_id, monto_centavos, comision_real_centavos, fecha_pago
		FROM cobro_recibido WHERE pago_id IS NULL AND estado <> 'NoEsVenta' AND fecha_pago >= ? AND fecha_pago < ?
		ORDER BY id`, rango, func(f *sql.Rows) error {
		var c dominio.CobroRecibidoRentabilidad
		var real sql.NullInt64
		var fecha string
		if err := f.Scan(&c.Tipo, &c.CuentaCobroID, &c.MontoCentavos, &real, &fecha); err != nil {
			return err
		}
		if real.Valid {
			v := dinero.Centavos(real.Int64)
			c.ComisionReal = &v
		}
		var err error
		if c.Fecha, err = db.LeerFecha(fecha); err != nil {
			return err
		}
		d.CobrosRecibidos = append(d.CobrosRecibidos, c)
		return nil
	})
	if err != nil {
		return d, err
	}

	err = recorrer("márgenes", `SELECT p.id, COALESCE(p.margen_estimado_pb, c.margen_objetivo_pb)
		FROM producto p JOIN categoria c ON c.id = p.categoria_id`, nil, func(f *sql.Rows) error {
		var id, pb int64
		if err := f.Scan(&id, &pb); err != nil {
			return err
		}
		d.Margenes[id] = dinero.PuntosBasicos(pb)
		return nil
	})
	if err != nil {
		return d, err
	}
	err = recorrer("cuentas", "SELECT id, nombre FROM cuenta_cobro", nil, func(f *sql.Rows) error {
		var id int64
		var nombre string
		if err := f.Scan(&id, &nombre); err != nil {
			return err
		}
		d.Cuentas[id] = nombre
		return nil
	})
	return d, err
}

// ProductosMapa lee el catálogo que necesita el mapa de productos (RF-22).
func (*Repositorio) ProductosMapa(ctx context.Context, q db.Ejecutor) ([]dominio.ProductoMapa, error) {
	// ControlaStock sale con la marca propia o la de la categoría (sin genéricos); el servicio le aplica el global.
	filas, err := q.QueryContext(ctx, `SELECT p.id, p.nombre, p.activo, p.tipo = 'PRECIO_LIBRE', p.created_at,
		(p.tipo <> 'PRECIO_LIBRE' AND (p.controla_stock = 1 OR c.controla_stock = 1)), p.stock_milesimas, p.costo_centavos, p.costo_real,
		p.tipo = 'PESABLE'
		FROM producto p JOIN categoria c ON c.id = p.categoria_id ORDER BY p.id`)
	if err != nil {
		return nil, fmt.Errorf("mapa de productos: %w", err)
	}
	defer filas.Close()
	var out []dominio.ProductoMapa
	for filas.Next() {
		var p dominio.ProductoMapa
		var activo, generico, controla, stock, costo, costoReal, pesable int64
		var alta string
		if err := filas.Scan(&p.ID, &p.Nombre, &activo, &generico, &alta, &controla, &stock, &costo, &costoReal, &pesable); err != nil {
			return nil, fmt.Errorf("mapa de productos: %w", err)
		}
		p.Activo, p.Generico, p.Pesable = activo == 1, generico == 1, pesable == 1
		p.ControlaStock, p.StockMilesimas = controla == 1, dinero.Milesimas(stock)
		p.CostoCentavos, p.CostoReal = dinero.Centavos(costo), costoReal == 1
		if p.CreatedAt, err = db.LeerFecha(alta); err != nil {
			return nil, fmt.Errorf("mapa de productos: %w", err)
		}
		out = append(out, p)
	}
	return out, filas.Err()
}
