package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// precioCopia es el precio de venta de «p»: el del kilo en un pesable, ninguno en uno de precio libre.
const precioCopia = `CASE p.tipo WHEN 'PESABLE' THEN p.precio_kg_centavos WHEN 'NORMAL' THEN p.precio_venta_centavos END`

const cambiadosDesde = `(p.updated_at >= ?1 OR p.id IN (SELECT producto_id FROM codigo_barra WHERE updated_at >= ?1))`

// ProductosCambiados trae los productos (también los de baja) que cambiaron, ellos o uno de sus códigos, desde la fecha;
// cero = todos. Los activos vienen con todos sus códigos, en orden.
func (*Repositorio) ProductosCambiados(ctx context.Context, q db.Ejecutor, desde time.Time) ([]servicio.ProductoCopia, error) {
	corte := ""
	if !desde.IsZero() {
		corte = db.Fecha(desde)
	}
	filas, err := q.QueryContext(ctx, `SELECT p.id, p.nombre, p.marca, p.tipo, p.categoria_id, p.proveedor_id, p.codigo_generico, p.plu,
		p.costo_centavos, `+precioCopia+`, p.activo FROM producto p WHERE `+cambiadosDesde+` ORDER BY p.id`, corte)
	if err != nil {
		return nil, fmt.Errorf("leer productos de la copia: %w", err)
	}
	defer filas.Close()
	var out []servicio.ProductoCopia
	pos := map[int64]int{}
	for filas.Next() {
		var (
			p                      servicio.ProductoCopia
			marca, generico        sql.NullString
			proveedor, plu, precio sql.NullInt64
		)
		if err := filas.Scan(&p.ID, &p.Nombre, &marca, &p.Tipo, &p.CategoriaID, &proveedor, &generico, &plu,
			&p.Costo, &precio, &p.Activo); err != nil {
			return nil, fmt.Errorf("leer productos de la copia: %w", err)
		}
		p.Marca, p.CodigoGenerico = textoNulo(marca), textoNulo(generico)
		p.ProveedorID, p.PLU, p.Precio = enteroNulo[int64](proveedor), enteroNulo[int64](plu), enteroNulo[dinero.Centavos](precio)
		pos[p.ID] = len(out)
		out = append(out, p)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("leer productos de la copia: %w", err)
	}
	_ = filas.Close()
	if len(out) == 0 {
		return nil, nil
	}
	cods, err := q.QueryContext(ctx, "SELECT "+columnasCodigo+` FROM codigo_barra
		WHERE producto_id IN (SELECT p.id FROM producto p WHERE p.activo = 1 AND `+cambiadosDesde+") ORDER BY producto_id, codigo", corte)
	if err != nil {
		return nil, fmt.Errorf("leer códigos de la copia: %w", err)
	}
	defer cods.Close()
	for cods.Next() {
		c, err := leerCodigo(cods)
		if err != nil {
			return nil, fmt.Errorf("leer códigos de la copia: %w", err)
		}
		p := &out[pos[c.ProductoID]]
		p.Codigos = append(p.Codigos, c)
	}
	return out, cods.Err()
}

// ControlCopia cuenta lo que una copia al día tiene que tener: solo productos activos.
func (*Repositorio) ControlCopia(ctx context.Context, q db.Ejecutor) (servicio.ControlCopia, error) {
	var c servicio.ControlCopia
	err := q.QueryRowContext(ctx, `SELECT
		(SELECT count(*) FROM producto WHERE activo = 1),
		(SELECT count(*) FROM codigo_barra c JOIN producto p ON p.id = c.producto_id WHERE p.activo = 1),
		(SELECT COALESCE(SUM(`+precioCopia+`), 0) FROM producto p WHERE p.activo = 1)`).Scan(&c.Productos, &c.Codigos, &c.SumaPrecios)
	if err != nil {
		return c, fmt.Errorf("controlar la copia: %w", err)
	}
	return c, nil
}

// MarcarCambioProducto actualiza updated_at sin tocar nada más: un código que se va no deja otro rastro para la copia.
func (*Repositorio) MarcarCambioProducto(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error {
	return unaFila(q.ExecContext(ctx, "UPDATE producto SET updated_at = ? WHERE id = ?", db.Fecha(ahora), id))
}
