package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Conteo de stock (T-AND3-05, RF-97). conteo_stock se cierra una sola vez; conteo_stock_renglon es de solo agregado y vale
// el último renglón de cada producto.

const selConteo = `SELECT c.id, u.nombre, c.created_at, coalesce(c.cierre, '') FROM conteo_stock c JOIN usuario u ON u.id = c.usuario_id `

func leerConteo(fila *sql.Row) (c dominio.ConteoStock, err error) {
	var creado string
	if err = fila.Scan(&c.ID, &c.Empezo, &creado, &c.Cierre); err != nil {
		return c, err
	}
	c.EmpezadoEn, err = db.LeerFecha(creado)
	return c, err
}

// ConteoAbierto da el conteo sin cerrar; nil si no hay.
func (*Repositorio) ConteoAbierto(ctx context.Context, q db.Ejecutor) (*dominio.ConteoStock, error) {
	c, err := leerConteo(q.QueryRowContext(ctx, selConteo+"WHERE c.cierre IS NULL"))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("leer el conteo abierto: %w", err)
	}
	return &c, nil
}

// LeerConteo da un conteo por su id; dominio.ErrNoExiste si no está.
func (*Repositorio) LeerConteo(ctx context.Context, q db.Ejecutor, id int64) (dominio.ConteoStock, error) {
	c, err := leerConteo(q.QueryRowContext(ctx, selConteo+"WHERE c.id = ?", id))
	if err != nil {
		return c, noExiste(err)
	}
	return c, nil
}

// UltimoConteoAplicado da cuándo se aplicó el último; cero si nunca.
func (*Repositorio) UltimoConteoAplicado(ctx context.Context, q db.Ejecutor) (time.Time, error) {
	var f sql.NullString
	if err := q.QueryRowContext(ctx, "SELECT max(cerrado_en) FROM conteo_stock WHERE cierre = 'APLICADO'").Scan(&f); err != nil {
		return time.Time{}, fmt.Errorf("leer el último conteo: %w", err)
	}
	if !f.Valid {
		return time.Time{}, nil
	}
	return db.LeerFecha(f.String)
}

// InsertarConteo empieza un conteo.
func (*Repositorio) InsertarConteo(ctx context.Context, q db.Ejecutor, usuarioID int64, ahora time.Time) (int64, error) {
	r, err := q.ExecContext(ctx, "INSERT INTO conteo_stock (usuario_id, created_at) VALUES (?, ?)", usuarioID, db.Fecha(ahora))
	if err != nil {
		return 0, fmt.Errorf("empezar un conteo: %w", err)
	}
	return r.LastInsertId()
}

// CerrarConteo lo da por aplicado o descartado.
func (*Repositorio) CerrarConteo(ctx context.Context, q db.Ejecutor, id int64, como dominio.CierreConteo, usuarioID int64, autorizo *int64, ahora time.Time) error {
	if _, err := q.ExecContext(ctx, "UPDATE conteo_stock SET cierre = ?, cerrado_por = ?, autorizado_por = ?, cerrado_en = ? WHERE id = ?",
		string(como), usuarioID, entero(autorizo), db.Fecha(ahora), id); err != nil {
		return fmt.Errorf("cerrar el conteo: %w", err)
	}
	return nil
}

// InsertarFilaConteo agrega un renglón.
func (*Repositorio) InsertarFilaConteo(ctx context.Context, q db.Ejecutor, f servicio.FilaConteo) error {
	var contado any
	if f.Contado != nil {
		contado = int64(*f.Contado)
	}
	if _, err := q.ExecContext(ctx, `INSERT INTO conteo_stock_renglon (conteo_id, producto_id, clave_solicitud, modo, cantidad_milesimas,
		contado_milesimas, sistema_milesimas, tras_movimiento_id, usuario_id, dispositivo_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		f.ConteoID, f.ProductoID, f.Clave, string(f.Modo), int64(f.Cantidad), contado, int64(f.Sistema), f.TrasMovimiento,
		f.UsuarioID, f.DispositivoID, db.Fecha(f.CreatedAt)); err != nil {
		return fmt.Errorf("anotar en el conteo: %w", err)
	}
	return nil
}

// LeerFilaConteo busca un renglón por su clave: solo lo que hace falta para saber si es el mismo pedido.
func (*Repositorio) LeerFilaConteo(ctx context.Context, q db.Ejecutor, clave string) (f servicio.FilaConteo, hay bool, err error) {
	err = q.QueryRowContext(ctx, "SELECT conteo_id, producto_id, modo, cantidad_milesimas FROM conteo_stock_renglon WHERE clave_solicitud = ?", clave).
		Scan(&f.ConteoID, &f.ProductoID, &f.Modo, &f.Cantidad)
	if errors.Is(err, sql.ErrNoRows) {
		return f, false, nil
	}
	if err != nil {
		return f, false, fmt.Errorf("leer renglón del conteo: %w", err)
	}
	return f, true, nil
}

// UltimaFilaConteo da el id del último renglón; 0 si no tiene.
func (*Repositorio) UltimaFilaConteo(ctx context.Context, q db.Ejecutor, conteoID int64) (id int64, err error) {
	if err = q.QueryRowContext(ctx, "SELECT coalesce(max(id), 0) FROM conteo_stock_renglon WHERE conteo_id = ?", conteoID).Scan(&id); err != nil {
		return 0, fmt.Errorf("leer el último renglón del conteo: %w", err)
	}
	return id, nil
}

// UltimoMovimientoStock da el id del último movimiento del producto; 0 si no tiene.
func (*Repositorio) UltimoMovimientoStock(ctx context.Context, q db.Ejecutor, productoID int64) (id int64, err error) {
	if err = q.QueryRowContext(ctx, "SELECT coalesce(max(id), 0) FROM movimiento_stock WHERE producto_id = ?", productoID).Scan(&id); err != nil {
		return 0, fmt.Errorf("leer el último movimiento de stock: %w", err)
	}
	return id, nil
}

// ContarAjustesDeConteo cuenta los ajustes que dejó un conteo aplicado.
func (*Repositorio) ContarAjustesDeConteo(ctx context.Context, q db.Ejecutor, conteoID int64) (n int, err error) {
	desde := fmt.Sprintf("conteo:%d:", conteoID)
	// «;» es el carácter que sigue a «:».
	if err = q.QueryRowContext(ctx, "SELECT count(*) FROM movimiento_stock WHERE tipo = 'AJUSTE' AND clave_solicitud > ? AND clave_solicitud < ?",
		desde, desde[:len(desde)-1]+";").Scan(&n); err != nil {
		return 0, fmt.Errorf("contar los ajustes del conteo: %w", err)
	}
	return n, nil
}

// RenglonesConteo da lo contado, lo último primero. global es el interruptor general del control de stock.
func (*Repositorio) RenglonesConteo(ctx context.Context, q db.Ejecutor, conteoID int64, global bool) ([]dominio.RenglonConteo, error) {
	return renglonesConteo(ctx, q, conteoID, 0, global)
}

// RenglonConteo da lo contado de un producto; false si no está o se sacó.
func (*Repositorio) RenglonConteo(ctx context.Context, q db.Ejecutor, conteoID, productoID int64) (dominio.RenglonConteo, bool, error) {
	rs, err := renglonesConteo(ctx, q, conteoID, productoID, true)
	if err != nil || len(rs) == 0 {
		return dominio.RenglonConteo{}, false, err
	}
	return rs[0], true, nil
}

// Un ajuste a mano es el que no lleva «:» en la clave (las del sistema sí: merma, compra anulada, conteo).
func renglonesConteo(ctx context.Context, q db.Ejecutor, conteoID, productoID int64, global bool) ([]dominio.RenglonConteo, error) {
	filas, err := q.QueryContext(ctx, `SELECT r.id, r.producto_id, p.nombre, p.tipo, r.contado_milesimas, r.sistema_milesimas, r.tras_movimiento_id,
			p.activo, p.controla_stock, k.controla_stock AND p.stock_excluido = 0,
			EXISTS (SELECT 1 FROM movimiento_stock m WHERE m.producto_id = r.producto_id AND m.id > r.tras_movimiento_id
				AND m.tipo = 'AJUSTE' AND instr(m.clave_solicitud, ':') = 0)
		FROM conteo_stock_renglon r JOIN producto p ON p.id = r.producto_id JOIN categoria k ON k.id = p.categoria_id
		WHERE r.conteo_id = ? AND (? = 0 OR r.producto_id = ?) AND r.contado_milesimas IS NOT NULL
			AND r.id = (SELECT max(u.id) FROM conteo_stock_renglon u WHERE u.conteo_id = r.conteo_id AND u.producto_id = r.producto_id)
		ORDER BY r.id DESC`, conteoID, productoID, productoID)
	if err != nil {
		return nil, fmt.Errorf("leer el conteo: %w", err)
	}
	defer filas.Close()
	out := []dominio.RenglonConteo{}
	for filas.Next() {
		var (
			r                               dominio.RenglonConteo
			tipo                            dominio.Tipo
			contado, sistema                int64
			activo, marca, deCateg, corrigo bool
		)
		if err := filas.Scan(&r.ID, &r.ProductoID, &r.Nombre, &tipo, &contado, &sistema, &r.TrasMovimiento, &activo, &marca, &deCateg, &corrigo); err != nil {
			return nil, fmt.Errorf("leer renglón del conteo: %w", err)
		}
		r.Pesable, r.Contado, r.Sistema = tipo == dominio.TipoPesable, dinero.Milesimas(contado), dinero.Milesimas(sistema)
		switch {
		case !activo || !dominio.ControlaStockEfectivo(global, marca, deCateg, tipo):
			r.Estado = dominio.RenglonConteoNoControla
		case corrigo:
			r.Estado = dominio.RenglonConteoDeNuevo
		default:
			r.Estado = dominio.RenglonConteoBien
		}
		out = append(out, r)
	}
	return out, filas.Err()
}
