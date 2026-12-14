package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

const columnasCodigo = "codigo, producto_id, unidades_por_pack, precio_pack_centavos, created_at, updated_at"

func leerCodigo(f escaneable) (dominio.CodigoBarra, error) {
	var (
		c            dominio.CodigoBarra
		precio       sql.NullInt64
		creado, modi string
	)
	if err := f.Scan(&c.Codigo, &c.ProductoID, &c.UnidadesPorPack, &precio, &creado, &modi); err != nil {
		return c, err
	}
	c.PrecioPackCentavos = enteroNulo[dinero.Centavos](precio)
	var err error
	if c.CreatedAt, err = db.LeerFecha(creado); err != nil {
		return c, err
	}
	if c.UpdatedAt, err = db.LeerFecha(modi); err != nil {
		return c, err
	}
	return c, nil
}

// LeerCodigo devuelve un código de barras.
func (*Repositorio) LeerCodigo(ctx context.Context, q db.Ejecutor, codigo string) (dominio.CodigoBarra, error) {
	c, err := leerCodigo(q.QueryRowContext(ctx, "SELECT "+columnasCodigo+" FROM codigo_barra WHERE codigo = ?", codigo))
	if err != nil {
		return c, noExiste(err)
	}
	return c, nil
}

// ContarCodigos cuenta los códigos de barras de un producto.
func (*Repositorio) ContarCodigos(ctx context.Context, q db.Ejecutor, productoID int64) (int, error) {
	var n int
	if err := q.QueryRowContext(ctx, "SELECT count(*) FROM codigo_barra WHERE producto_id = ?",
		productoID).Scan(&n); err != nil {
		return 0, fmt.Errorf("contar códigos del producto %d: %w", productoID, err)
	}
	return n, nil
}

// InsertarCodigo agrega un código; uno repetido da ErrCodigoBarraRepetido.
func (*Repositorio) InsertarCodigo(ctx context.Context, q db.Ejecutor, c dominio.CodigoBarra) error {
	_, err := q.ExecContext(ctx, `INSERT INTO codigo_barra (codigo, producto_id, unidades_por_pack,
		precio_pack_centavos, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		c.Codigo, c.ProductoID, c.UnidadesPorPack, entero(c.PrecioPackCentavos),
		db.Fecha(c.CreatedAt), db.Fecha(c.UpdatedAt))
	return traducirUnico(err)
}

// ActualizarCodigo cambia producto, pack y updated_at.
func (*Repositorio) ActualizarCodigo(ctx context.Context, q db.Ejecutor, c dominio.CodigoBarra) error {
	return unaFila(q.ExecContext(ctx, `UPDATE codigo_barra SET producto_id = ?, unidades_por_pack = ?,
		precio_pack_centavos = ?, updated_at = ? WHERE codigo = ?`,
		c.ProductoID, c.UnidadesPorPack, entero(c.PrecioPackCentavos), db.Fecha(c.UpdatedAt), c.Codigo))
}

// BorrarCodigo quita el código (DELETE real, ADR 0007).
func (*Repositorio) BorrarCodigo(ctx context.Context, q db.Ejecutor, codigo string) error {
	return unaFila(q.ExecContext(ctx, "DELETE FROM codigo_barra WHERE codigo = ?", codigo))
}

// BuscarActivoPorCodigoBarra busca un producto activo por código de barras,
// trayendo su rubro, categoría y los datos de pack del código.
func (*Repositorio) BuscarActivoPorCodigoBarra(ctx context.Context, q db.Ejecutor, codigo string) (servicio.ProductoParaVenta, bool, error) {
	var (
		rubroID         int64
		rubroNombre     string
		categoriaNombre string
		unidadesPack    int64
		precioPack      sql.NullInt64
	)
	p, err := leerProductoConExtras(q.QueryRowContext(ctx, `SELECT `+columnasProductoPrefijo("p.")+`, c.rubro_id, r.nombre, c.nombre, cb.unidades_por_pack, cb.precio_pack_centavos
		FROM codigo_barra cb
		JOIN producto p ON p.id = cb.producto_id
		JOIN categoria c ON c.id = p.categoria_id
		JOIN rubro r ON r.id = c.rubro_id
		WHERE cb.codigo = ? AND p.activo = 1 AND p.deleted_at IS NULL AND c.deleted_at IS NULL AND r.deleted_at IS NULL`, codigo),
		&rubroID, &rubroNombre, &categoriaNombre, &unidadesPack, &precioPack)
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.ProductoParaVenta{}, false, nil
	}
	if err != nil {
		return servicio.ProductoParaVenta{}, false, err
	}
	return servicio.ProductoParaVenta{
		Producto:           p,
		RubroID:            rubroID,
		RubroNombre:        rubroNombre,
		CategoriaNombre:    categoriaNombre,
		UnidadesPorPack:    unidadesPack,
		PrecioPackCentavos: enteroNulo[dinero.Centavos](precioPack),
	}, true, nil
}

// BuscarActivoPackPorID busca un producto activo por id con el primer código de
// pack que tenga esas unidades y precio de pack (RF-34).
func (r *Repositorio) BuscarActivoPackPorID(ctx context.Context, q db.Ejecutor, id, unidadesPorPack int64) (servicio.ProductoParaVenta, bool, error) {
	var codigo string
	err := q.QueryRowContext(ctx, `SELECT codigo FROM codigo_barra
		WHERE producto_id = ? AND unidades_por_pack = ? AND precio_pack_centavos IS NOT NULL
		ORDER BY codigo LIMIT 1`, id, unidadesPorPack).Scan(&codigo)
	if errors.Is(err, sql.ErrNoRows) {
		return servicio.ProductoParaVenta{}, false, nil
	}
	if err != nil {
		return servicio.ProductoParaVenta{}, false, err
	}
	return r.BuscarActivoPorCodigoBarra(ctx, q, codigo)
}
