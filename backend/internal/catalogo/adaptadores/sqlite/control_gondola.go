package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
)

// InsertarControl agrega un control de góndola (RF-96).
func (*Repositorio) InsertarControl(ctx context.Context, q db.Ejecutor, f servicio.FilaControl) error {
	if _, err := q.ExecContext(ctx, `INSERT INTO control_gondola (producto_id, coincide, precio_centavos, usuario_id, controlado_en, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`, f.ProductoID, f.Coincide, int64(f.PrecioVisto), f.UsuarioID, db.Fecha(f.ControladoEn), db.Fecha(f.CreatedAt)); err != nil {
		return fmt.Errorf("anotar control de góndola: %w", err)
	}
	return nil
}

// ListarParaControlar trae los productos activos con precio fijo: los que llevan etiqueta.
func (*Repositorio) ListarParaControlar(ctx context.Context, q db.Ejecutor, rubroID int64, limite int) ([]dominio.ParaControlar, error) {
	filas, err := q.QueryContext(ctx, `SELECT p.id, p.nombre, p.tipo = 'PESABLE', coalesce(p.precio_kg_centavos, p.precio_venta_centavos) AS precio,
			(SELECT max(c.controlado_en) FROM control_gondola c WHERE c.producto_id = p.id) AS ultimo
		FROM producto p JOIN categoria k ON k.id = p.categoria_id
		WHERE p.activo = 1 AND p.tipo IN ('NORMAL', 'PESABLE') AND precio > 0 AND (? = 0 OR k.rubro_id = ?)
		ORDER BY ultimo, p.nombre COLLATE NOCASE, p.id LIMIT ?`, rubroID, rubroID, limite)
	if err != nil {
		return nil, fmt.Errorf("listar para controlar: %w", err)
	}
	defer filas.Close()
	out := []dominio.ParaControlar{}
	for filas.Next() {
		var p dominio.ParaControlar
		var ultimo sql.NullString
		if err := filas.Scan(&p.ProductoID, &p.Nombre, &p.Pesable, &p.Precio, &ultimo); err != nil {
			return nil, fmt.Errorf("leer para controlar: %w", err)
		}
		if ultimo.Valid {
			if p.ControladoEn, err = db.LeerFecha(ultimo.String); err != nil {
				return nil, err
			}
		}
		out = append(out, p)
	}
	return out, filas.Err()
}
