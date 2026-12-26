package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// ListarProductosParaImportar devuelve un snapshot de todos los productos
// activos para resolver idempotencia y cambios de precios.
func (*Repositorio) ListarProductosParaImportar(ctx context.Context, q db.Ejecutor) ([]dominio.ProductoImportable, error) {
	filas, err := q.QueryContext(ctx, `SELECT id, referencia, nombre, tipo, categoria_id,
		costo_centavos, precio_venta_centavos, precio_kg_centavos
		FROM producto WHERE activo = 1 ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("listar productos para importar: %w", err)
	}
	defer filas.Close()

	ps := []dominio.ProductoImportable{}
	for filas.Next() {
		var (
			p                dominio.ProductoImportable
			ref              sql.NullString
			tipo             string
			costo            int64
			precio, precioKg sql.NullInt64
		)
		if err := filas.Scan(&p.ID, &ref, &p.Nombre, &tipo, &p.CategoriaID, &costo, &precio, &precioKg); err != nil {
			return nil, fmt.Errorf("leer producto para importar: %w", err)
		}
		p.Referencia = textoNulo(ref)
		p.Tipo = dominio.Tipo(tipo)
		p.CostoCentavos = dinero.Centavos(costo)
		p.PrecioVentaCentavos = enteroNulo[dinero.Centavos](precio)
		p.PrecioKgCentavos = enteroNulo[dinero.Centavos](precioKg)
		ps = append(ps, p)
	}
	return ps, filas.Err()
}

// ListarCodigosParaImportar devuelve mapa codigo → producto_id de toda la
// tabla codigo_barra (activos y dados de baja, porque codigo es PK global) y cuáles son de un pack.
func (*Repositorio) ListarCodigosParaImportar(ctx context.Context, q db.Ejecutor) (map[string]int64, map[string]bool, error) {
	filas, err := q.QueryContext(ctx, "SELECT codigo, producto_id, unidades_por_pack > 1 FROM codigo_barra")
	if err != nil {
		return nil, nil, fmt.Errorf("listar códigos para importar: %w", err)
	}
	defer filas.Close()

	cods, packs := map[string]int64{}, map[string]bool{}
	for filas.Next() {
		var (
			codigo string
			prodID int64
			pack   bool
		)
		if err := filas.Scan(&codigo, &prodID, &pack); err != nil {
			return nil, nil, fmt.Errorf("leer código para importar: %w", err)
		}
		cods[codigo] = prodID
		if pack {
			packs[codigo] = true
		}
	}
	return cods, packs, filas.Err()
}

// ListarMapeosImportacion devuelve mapa clave_origen → producto_id solo para
// productos activos en importacion_mapeo.
func (*Repositorio) ListarMapeosImportacion(ctx context.Context, q db.Ejecutor, origen string) (map[string]int64, error) {
	filas, err := q.QueryContext(ctx, `SELECT m.clave_origen, m.producto_id
		FROM importacion_mapeo m
		JOIN producto p ON p.id = m.producto_id
		WHERE m.origen = ? AND p.activo = 1`, origen)
	if err != nil {
		return nil, fmt.Errorf("listar mapeos de importación: %w", err)
	}
	defer filas.Close()

	mapeos := map[string]int64{}
	for filas.Next() {
		var (
			clave  string
			prodID int64
		)
		if err := filas.Scan(&clave, &prodID); err != nil {
			return nil, fmt.Errorf("leer mapeo de importación: %w", err)
		}
		mapeos[clave] = prodID
	}
	return mapeos, filas.Err()
}

// GuardarMapeoImportacion registra o actualiza el vínculo clave_origen → producto_id.
func (*Repositorio) GuardarMapeoImportacion(ctx context.Context, q db.Ejecutor, origen, claveOrigen string, productoID int64, ahora time.Time) error {
	_, err := q.ExecContext(ctx, `INSERT INTO importacion_mapeo (origen, clave_origen, producto_id, created_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(origen, clave_origen) DO UPDATE SET
			producto_id = excluded.producto_id,
			created_at  = excluded.created_at`,
		origen, claveOrigen, productoID, db.Fecha(ahora))
	if err != nil {
		return fmt.Errorf("guardar mapeo de importación: %w", err)
	}
	return nil
}
