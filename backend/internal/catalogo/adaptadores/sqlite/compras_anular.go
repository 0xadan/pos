package sqlite

import (
	"context"
	"fmt"
	"slices"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// sinAnular filtra las compras anuladas; la tabla compra va con el alias c.
const sinAnular = " AND NOT EXISTS (SELECT 1 FROM compra_anulacion ca WHERE ca.compra_id = c.id)"

// InsertarAnulacionCompra marca la compra como anulada.
func (*Repositorio) InsertarAnulacionCompra(ctx context.Context, q db.Ejecutor, compraID, usuarioID int64, ahora time.Time) error {
	if _, err := q.ExecContext(ctx, "INSERT INTO compra_anulacion (compra_id, usuario_id, created_at) VALUES (?, ?, ?)",
		compraID, usuarioID, db.Fecha(ahora)); err != nil {
		return fmt.Errorf("anular compra: %w", err)
	}
	return nil
}

// AnularPagoDeCompra anula el pago de la agenda nacido de la compra si sigue PENDIENTE; dice si lo hizo.
func (*Repositorio) AnularPagoDeCompra(ctx context.Context, q db.Ejecutor, compraID, usuarioID int64, ahora time.Time) (bool, error) {
	r, err := q.ExecContext(ctx, `UPDATE pago_pendiente_proveedor SET estado = 'ANULADO', cerrado_por_usuario_id = ?, cerrado_en = ?
		WHERE compra_id = ? AND estado = 'PENDIENTE'`, usuarioID, db.Fecha(ahora), compraID)
	if err != nil {
		return false, fmt.Errorf("anular el pago de la compra: %w", err)
	}
	n, err := r.RowsAffected()
	return n > 0, err
}

// HistoriaCostos lee lo que pudo fijar el costo de los productos y de todos los que compartieron un grupo de precio
// con ellos, directa o indirectamente (RF-93). Los ingresos y salidas de los grupos salen de la auditoría.
func (*Repositorio) HistoriaCostos(ctx context.Context, q db.Ejecutor, productos []int64) (dominio.HistoriaCostos, error) {
	h := dominio.HistoriaCostos{Cambios: map[int64][]dominio.CambioDeCosto{}, Actual: map[int64]dinero.Centavos{}}
	membresias, err := leerMembresias(ctx, q)
	if err != nil {
		return h, err
	}
	grupos := map[int64]bool{}
	pendientes := slices.Clone(productos)
	for len(pendientes) > 0 {
		id := pendientes[0]
		pendientes = pendientes[1:]
		if _, leido := h.Actual[id]; leido {
			continue
		}
		if err := leerCostosDe(ctx, q, id, &h); err != nil {
			return h, fmt.Errorf("leer los costos del producto %d: %w", id, err)
		}
		for _, m := range membresias {
			if m.ProductoID != id {
				continue
			}
			h.Membresias = append(h.Membresias, m)
			if grupos[m.GrupoID] {
				continue
			}
			grupos[m.GrupoID] = true
			for _, o := range membresias {
				if o.GrupoID == m.GrupoID {
					pendientes = append(pendientes, o.ProductoID)
				}
			}
		}
	}
	return h, nil
}

func leerMembresias(ctx context.Context, q db.Ejecutor) (out []dominio.MembresiaGrupo, err error) {
	filas, err := q.QueryContext(ctx, `SELECT json_extract(detalle_json, '$.producto_id'), entidad_id, fecha_hora, accion = 'GRUPO_PRECIO_PRODUCTO_SUMADO'
		FROM log_auditoria WHERE accion IN ('GRUPO_PRECIO_PRODUCTO_SUMADO', 'GRUPO_PRECIO_PRODUCTO_SACADO') AND entidad = 'grupo_precio' ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("leer los grupos de precio en la auditoría: %w", err)
	}
	defer filas.Close()
	abierta := map[int64]int{} // producto -> posición en out
	for filas.Next() {
		var producto, grupo int64
		var f string
		var entra bool
		if err := filas.Scan(&producto, &grupo, &f, &entra); err != nil {
			return nil, err
		}
		t, err := db.LeerFecha(f)
		if err != nil {
			return nil, err
		}
		if i, ok := abierta[producto]; ok {
			out[i].Hasta = t
			delete(abierta, producto)
		}
		if entra {
			abierta[producto] = len(out)
			out = append(out, dominio.MembresiaGrupo{ProductoID: producto, GrupoID: grupo, Desde: t})
		}
	}
	return out, filas.Err()
}

func leerCostosDe(ctx context.Context, q db.Ejecutor, id int64, h *dominio.HistoriaCostos) error {
	var actual int64
	if err := q.QueryRowContext(ctx, "SELECT costo_centavos FROM producto WHERE id = ?", id).Scan(&actual); err != nil {
		return err
	}
	h.Actual[id] = dinero.Centavos(actual)
	filas, err := q.QueryContext(ctx, `SELECT c.id, ci.id, ci.costo_unitario_centavos, c.created_at,
			EXISTS (SELECT 1 FROM compra_anulacion ca WHERE ca.compra_id = c.id)
		FROM compra_item ci JOIN compra c ON c.id = ci.compra_id WHERE ci.producto_id = ? ORDER BY ci.id`, id)
	if err != nil {
		return err
	}
	defer filas.Close()
	for filas.Next() {
		c := dominio.CostoDeCompra{ProductoID: id}
		var costo int64
		var f string
		if err := filas.Scan(&c.CompraID, &c.RenglonID, &costo, &f, &c.Anulada); err != nil {
			return err
		}
		if c.En, err = db.LeerFecha(f); err != nil {
			return err
		}
		c.Costo = dinero.Centavos(costo)
		h.Compras = append(h.Compras, c)
	}
	if err := filas.Err(); err != nil {
		return err
	}
	cambios, err := q.QueryContext(ctx, `SELECT valor_anterior_centavos, valor_nuevo_centavos, fecha_hora, origen IN ('COMPRA', 'BOLETA_IA')
		FROM historial_precio WHERE producto_id = ? AND campo = 'COSTO' ORDER BY id`, id)
	if err != nil {
		return err
	}
	defer cambios.Close()
	for cambios.Next() {
		var c dominio.CambioDeCosto
		var anterior, nuevo int64
		var f string
		if err := cambios.Scan(&anterior, &nuevo, &f, &c.DeCompra); err != nil {
			return err
		}
		if c.En, err = db.LeerFecha(f); err != nil {
			return err
		}
		c.Anterior, c.Nuevo = dinero.Centavos(anterior), dinero.Centavos(nuevo)
		h.Cambios[id] = append(h.Cambios[id], c)
	}
	return cambios.Err()
}
