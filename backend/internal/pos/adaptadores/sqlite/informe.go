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

// DatosInforme lee en lote lo que necesita el informe de ventas de
// [desde, hasta) (RF-64). No completa la zona horaria.
func (*Repositorio) DatosInforme(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) (dominio.DatosInforme, error) {
	d := dominio.DatosInforme{Rubros: map[int64]string{}}
	rango := []any{db.Fecha(desde), db.Fecha(hasta)}

	// recorrer corre la consulta y llama a fila por cada resultado.
	recorrer := func(que, query string, args []any, fila func(*sql.Rows) error) error {
		filas, err := q.QueryContext(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("informe, %s: %w", que, err)
		}
		defer filas.Close()
		for filas.Next() {
			if err := fila(filas); err != nil {
				return fmt.Errorf("informe, %s: %w", que, err)
			}
		}
		if err := filas.Err(); err != nil {
			return fmt.Errorf("informe, %s: %w", que, err)
		}
		return nil
	}

	ventas := map[int64]int{}
	err := recorrer("ventas", `SELECT `+columnasVenta+` FROM venta v WHERE `+ventasDelPeriodo+`
		ORDER BY v.fecha_hora, v.id`, rango, func(f *sql.Rows) error {
		v, err := escanearVenta(f)
		if err != nil {
			return err
		}
		ventas[v.ID] = len(d.Ventas)
		d.Ventas = append(d.Ventas, dominio.VentaInforme{Venta: v})
		return nil
	})
	if err != nil {
		return d, err
	}
	err = recorrer("ítems", consultaItemsInforme, rango, func(f *sql.Rows) error {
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
	err = recorrer("pagos", `SELECT p.venta_id, p.medio, p.monto_centavos FROM pago p
		JOIN venta v ON v.id = p.venta_id
		WHERE p.estado = 'APROBADO' AND `+ventasDelPeriodo, rango, func(f *sql.Rows) error {
		var ventaID int64
		var t dominio.TramoDevolucion
		if err := f.Scan(&ventaID, &t.Medio, &t.MontoCentavos); err != nil {
			return err
		}
		if i, ok := ventas[ventaID]; ok {
			d.Ventas[i].Pagos = append(d.Ventas[i].Pagos, t)
		}
		return nil
	})
	if err != nil {
		return d, err
	}

	devs := map[int64]int{}
	var sinPago []dinero.Centavos // monto de cada devolución que no salió como pago
	err = recorrer("devoluciones", `SELECT d.id, d.fecha_hora, d.monto_centavos FROM devolucion d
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

	err = recorrer("rubros", "SELECT id, nombre FROM rubro", nil, func(f *sql.Rows) error {
		var id int64
		var nombre string
		if err := f.Scan(&id, &nombre); err != nil {
			return err
		}
		d.Rubros[id] = nombre
		return nil
	})
	return d, err
}
