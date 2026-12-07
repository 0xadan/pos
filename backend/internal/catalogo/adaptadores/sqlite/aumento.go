package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// ListarParaAumento selecciona los activos NORMAL y PESABLE que cumplen
// categoría, rubro y proveedor (los dados), con la cantidad de códigos con
// precio de pack propio. La marca la filtra el servicio. RF-13.
func (*Repositorio) ListarParaAumento(ctx context.Context, q db.Ejecutor, f dominio.FiltroAumento) ([]servicio.CandidatoAumento, error) {
	cond := []string{"p.activo = 1", "p.tipo IN ('NORMAL', 'PESABLE')"}
	var args []any
	if f.CategoriaID != 0 {
		cond = append(cond, "p.categoria_id = ?")
		args = append(args, f.CategoriaID)
	}
	if f.RubroID != 0 {
		cond = append(cond, "c.rubro_id = ?")
		args = append(args, f.RubroID)
	}
	if f.ProveedorID != 0 {
		cond = append(cond, "p.proveedor_id = ?")
		args = append(args, f.ProveedorID)
	}
	filas, err := q.QueryContext(ctx, `SELECT p.id, p.nombre, p.tipo, p.marca, p.precio_venta_centavos, p.precio_kg_centavos,
		(SELECT count(*) FROM codigo_barra cb WHERE cb.producto_id = p.id AND cb.precio_pack_centavos IS NOT NULL)
		FROM producto p JOIN categoria c ON c.id = p.categoria_id
		WHERE `+strings.Join(cond, " AND ")+" ORDER BY p.id", args...)
	if err != nil {
		return nil, fmt.Errorf("listar productos para aumento: %w", err)
	}
	defer filas.Close()
	out := []servicio.CandidatoAumento{}
	for filas.Next() {
		var (
			c             servicio.CandidatoAumento
			tipo          string
			marca         sql.NullString
			precio, preKg sql.NullInt64
		)
		if err := filas.Scan(&c.ProductoID, &c.Nombre, &tipo, &marca, &precio, &preKg, &c.PacksConPrecio); err != nil {
			return nil, fmt.Errorf("leer producto para aumento: %w", err)
		}
		c.Tipo = dominio.Tipo(tipo)
		c.Marca = textoNulo(marca)
		c.PrecioVentaCentavos = enteroNulo[dinero.Centavos](precio)
		c.PrecioKgCentavos = enteroNulo[dinero.Centavos](preKg)
		out = append(out, c)
	}
	return out, filas.Err()
}
