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

const (
	ventasDelPeriodo     = `v.estado IN ('Confirmada', 'DevueltaParcial', 'Anulada') AND v.fecha_hora >= ? AND v.fecha_hora < ?`
	devsDelPeriodo       = `d.tipo = 'VENTA' AND d.fecha_hora >= ? AND d.fecha_hora < ?`
	consultaItemsInforme = `SELECT ` + columnasItem + ` FROM item_venta iv
		JOIN venta v ON v.id = iv.venta_id
		WHERE ` + ventasDelPeriodo + ` AND iv.cantidad_milesimas > 0
		ORDER BY iv.venta_id, iv.id`
)

// recorrerFilas corre la consulta y llama a fila por cada resultado; que nombra la lectura en el error.
func recorrerFilas(ctx context.Context, q db.Ejecutor, que, query string, args []any, fila func(*sql.Rows) error) error {
	filas, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: %w", que, err)
	}
	defer filas.Close()
	for filas.Next() {
		if err := fila(filas); err != nil {
			return fmt.Errorf("%s: %w", que, err)
		}
	}
	if err := filas.Err(); err != nil {
		return fmt.Errorf("%s: %w", que, err)
	}
	return nil
}

// DatosInforme lee en lote lo que necesita el informe de ventas de
// [desde, hasta) (RF-64). No completa la zona horaria. Es todo el período de una vez: el informe lo pide por tramos
// con VentasInforme y DatosInformeSinVentas.
func (r *Repositorio) DatosInforme(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) (dominio.DatosInforme, error) {
	d, err := r.DatosInformeSinVentas(ctx, q, desde, hasta)
	if err != nil {
		return d, err
	}
	d.Ventas, err = r.VentasInforme(ctx, q, desde, hasta)
	return d, err
}

// ventasConItems lee las ventas de [desde, hasta) con sus ítems, por fecha, y dónde quedó cada una.
func ventasConItems(ctx context.Context, q db.Ejecutor, que string, rango []any) ([]dominio.Venta, map[int64]int, error) {
	var out []dominio.Venta
	ventas := map[int64]int{}
	err := recorrerFilas(ctx, q, que+", ventas", `SELECT `+columnasVenta+` FROM venta v WHERE `+ventasDelPeriodo+`
		ORDER BY v.fecha_hora, v.id`, rango, func(f *sql.Rows) error {
		v, err := escanearVenta(f)
		if err != nil {
			return err
		}
		ventas[v.ID] = len(out)
		out = append(out, v)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	err = recorrerFilas(ctx, q, que+", ítems", consultaItemsInforme, rango, func(f *sql.Rows) error {
		it, err := escanearItem(f)
		if err != nil {
			return err
		}
		if i, ok := ventas[it.VentaID]; ok {
			out[i].Items = append(out[i].Items, it)
		}
		return nil
	})
	return out, ventas, err
}

// VentasInforme lee las ventas de [desde, hasta) con sus ítems y pagos aprobados, por fecha. El informe la llama por
// tramos de días para no tener en memoria las de todo el período (auditoría 2026-12-26, B-016).
func (*Repositorio) VentasInforme(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.VentaInforme, error) {
	rango := []any{db.Fecha(desde), db.Fecha(hasta)}
	lista, ventas, err := ventasConItems(ctx, q, "informe", rango)
	if err != nil {
		return nil, err
	}
	out := make([]dominio.VentaInforme, len(lista))
	for i, v := range lista {
		out[i].Venta = v
	}
	err = recorrerFilas(ctx, q, "informe, pagos", `SELECT p.venta_id, p.medio, p.monto_centavos FROM pago p
		JOIN venta v ON v.id = p.venta_id
		WHERE p.estado = 'APROBADO' AND `+ventasDelPeriodo, rango, func(f *sql.Rows) error {
		var ventaID int64
		var t dominio.TramoDevolucion
		if err := f.Scan(&ventaID, &t.Medio, &t.MontoCentavos); err != nil {
			return err
		}
		if i, ok := ventas[ventaID]; ok {
			out[i].Pagos = append(out[i].Pagos, t)
		}
		return nil
	})
	return out, err
}

// leerRubros devuelve el nombre de cada rubro.
func leerRubros(ctx context.Context, q db.Ejecutor, que string) (map[int64]string, error) {
	rubros := map[int64]string{}
	err := recorrerFilas(ctx, q, que+", rubros", "SELECT id, nombre FROM rubro", nil, func(f *sql.Rows) error {
		var id int64
		var nombre string
		if err := f.Scan(&id, &nombre); err != nil {
			return err
		}
		rubros[id] = nombre
		return nil
	})
	return rubros, err
}

// DatosInformeSinVentas lee las devoluciones de venta de [desde, hasta) y los rubros: lo que el informe necesita
// además de las ventas.
func (*Repositorio) DatosInformeSinVentas(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) (dominio.DatosInforme, error) {
	d := dominio.DatosInforme{}
	rango := []any{db.Fecha(desde), db.Fecha(hasta)}
	recorrer := func(que, query string, args []any, fila func(*sql.Rows) error) error {
		return recorrerFilas(ctx, q, "informe, "+que, query, args, fila)
	}

	devs := map[int64]int{}
	var sinPago []dinero.Centavos // monto de cada devolución que no salió como pago
	err := recorrer("devoluciones", `SELECT d.id, d.fecha_hora, d.monto_centavos FROM devolucion d
		WHERE `+devsDelPeriodo+` ORDER BY d.fecha_hora, d.id`, rango, func(f *sql.Rows) error {
		var id int64
		var fecha string
		var dev dominio.DevolucionInforme
		if err := f.Scan(&id, &fecha, &dev.MontoCentavos); err != nil {
			return err
		}
		var err error
		if dev.FechaHora, err = db.LeerFecha(fecha); err != nil {
			return err
		}
		devs[id] = len(d.Devoluciones)
		d.Devoluciones = append(d.Devoluciones, dev)
		sinPago = append(sinPago, dev.MontoCentavos)
		return nil
	})
	if err != nil {
		return d, err
	}
	err = recorrer("líneas devueltas", `SELECT di.devolucion_id, iv.tipo, iv.producto_id, iv.rubro_id,
		iv.descripcion, di.cantidad_milesimas, iv.unidades_por_pack, di.monto_centavos
		FROM devolucion d
		JOIN devolucion_item di ON di.devolucion_id = d.id
		JOIN item_venta iv ON iv.id = di.item_venta_id
		WHERE `+devsDelPeriodo+` ORDER BY di.id`, rango, func(f *sql.Rows) error {
		var id int64
		var producto, rubro sql.NullInt64
		var l dominio.LineaDevolucionInforme
		if err := f.Scan(&id, &l.Tipo, &producto, &rubro, &l.Descripcion,
			&l.CantidadMilesimas, &l.UnidadesPorPack, &l.MontoCentavos); err != nil {
			return err
		}
		l.ProductoID, l.RubroID = enteroNulo(producto), enteroNulo(rubro)
		if i, ok := devs[id]; ok {
			d.Devoluciones[i].Lineas = append(d.Devoluciones[i].Lineas, l)
		}
		return nil
	})
	if err != nil {
		return d, err
	}
	err = recorrer("reintegros", `SELECT p.devolucion_id, p.medio, -p.monto_centavos FROM devolucion d
		JOIN pago p ON p.devolucion_id = d.id
		WHERE p.estado = 'APROBADO' AND `+devsDelPeriodo+` ORDER BY p.id`, rango, func(f *sql.Rows) error {
		var id int64
		var t dominio.TramoDevolucion
		if err := f.Scan(&id, &t.Medio, &t.MontoCentavos); err != nil {
			return err
		}
		if i, ok := devs[id]; ok {
			d.Devoluciones[i].Tramos = append(d.Devoluciones[i].Tramos, t)
			sinPago[i] -= t.MontoCentavos
		}
		return nil
	})
	if err != nil {
		return d, err
	}
	// Lo devuelto sin PAGO es lo que bajó de la cuenta corriente (el AJUSTE de
	// movimiento_cc no guarda a qué devolución pertenece).
	for i, resto := range sinPago {
		if resto != 0 {
			d.Devoluciones[i].Tramos = append(d.Devoluciones[i].Tramos,
				dominio.TramoDevolucion{Medio: dominio.MedioFiado, MontoCentavos: resto})
		}
	}

	d.Rubros, err = leerRubros(ctx, q, "informe")
	return d, err
}
