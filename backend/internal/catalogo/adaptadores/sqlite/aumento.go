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
	return consultarAumento(ctx, q, strings.Join(cond, " AND "), args)
}

// ListarActivosDeGrupos trae los productos activos NORMAL de esos grupos, en orden de id (RF-13, RF-93:
// el aumento alcanza al grupo entero). Sin ids no consulta.
func (*Repositorio) ListarActivosDeGrupos(ctx context.Context, q db.Ejecutor, grupoIDs []int64) ([]servicio.CandidatoAumento, error) {
	if len(grupoIDs) == 0 {
		return []servicio.CandidatoAumento{}, nil
	}
	args := make([]any, len(grupoIDs))
	for i, id := range grupoIDs {
		args[i] = id
	}
	return consultarAumento(ctx, q, "p.activo = 1 AND p.tipo = 'NORMAL' AND p.grupo_precio_id IN ("+strings.Repeat("?,", len(grupoIDs)-1)+"?)", args)
}

func consultarAumento(ctx context.Context, q db.Ejecutor, donde string, args []any) ([]servicio.CandidatoAumento, error) {
	filas, err := q.QueryContext(ctx, `SELECT p.id, p.nombre, p.tipo, p.marca, p.precio_venta_centavos, p.precio_kg_centavos,
		(SELECT count(*) FROM codigo_barra cb WHERE cb.producto_id = p.id AND cb.precio_pack_centavos IS NOT NULL),
		p.grupo_precio_id, g.nombre, p.costo_centavos,
		COALESCE((SELECT min(cb.unidades_por_pack) FROM codigo_barra cb WHERE cb.producto_id = p.id AND cb.precio_pack_centavos IS NOT NULL), 0)
		FROM producto p JOIN categoria c ON c.id = p.categoria_id
		LEFT JOIN grupo_precio g ON g.id = p.grupo_precio_id
		WHERE `+donde+" ORDER BY p.id", args...)
	if err != nil {
		return nil, fmt.Errorf("listar productos para aumento: %w", err)
	}
	defer filas.Close()
	out := []servicio.CandidatoAumento{}
	for filas.Next() {
		var (
			c             servicio.CandidatoAumento
			tipo          string
			marca, gnom   sql.NullString
			precio, preKg sql.NullInt64
			gid           sql.NullInt64
		)
		if err := filas.Scan(&c.ProductoID, &c.Nombre, &tipo, &marca, &precio, &preKg, &c.PacksConPrecio, &gid, &gnom, &c.CostoCentavos, &c.PackUnidades); err != nil {
			return nil, fmt.Errorf("leer producto para aumento: %w", err)
		}
		c.Tipo = dominio.Tipo(tipo)
		c.Marca = textoNulo(marca)
		c.PrecioVentaCentavos = enteroNulo[dinero.Centavos](precio)
		c.PrecioKgCentavos = enteroNulo[dinero.Centavos](preKg)
		c.GrupoPrecioID, c.GrupoNombre = gid.Int64, gnom.String
		out = append(out, c)
	}
	return out, filas.Err()
}
