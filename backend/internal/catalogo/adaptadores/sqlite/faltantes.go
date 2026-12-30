package sqlite

import (
	"context"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// «Se acabó» (T-NUE-136, RF-18, ADR 0118; migración 0117). faltante_anotado no se borra: solo se quita.

// ListarFaltantes trae la marca vigente de cada producto activo que se puede pedir (productoID 0 = todos), de la más
// nueva a la más vieja. Vigente: nadie la quitó, no venció y no hay una compra sin anular, cargada después, con ese
// producto. Si quedaron dos (se anotó de nuevo y después se anuló la compra), vale la última.
func (*Repositorio) ListarFaltantes(ctx context.Context, q db.Ejecutor, productoID int64, ahora time.Time) ([]dominio.Faltante, error) {
	filas, err := q.QueryContext(ctx, `SELECT f.producto_id, p.nombre, f.usuario_id, u.nombre, f.nivel, f.created_at
		FROM faltante_anotado f JOIN usuario u ON u.id = f.usuario_id JOIN producto p ON p.id = f.producto_id
		WHERE f.quitado_en IS NULL AND f.created_at > ? AND (? = 0 OR f.producto_id = ?)
			AND p.activo = 1 AND p.tipo IN ('NORMAL', 'PESABLE')
			AND NOT EXISTS (SELECT 1 FROM compra_item ci JOIN compra c ON c.id = ci.compra_id
				WHERE ci.producto_id = f.producto_id AND c.created_at > f.created_at
				AND NOT EXISTS (SELECT 1 FROM compra_anulacion ca WHERE ca.compra_id = c.id))
		ORDER BY f.id DESC`, db.Fecha(ahora.Add(-dominio.VigenciaFaltante)), productoID, productoID)
	if err != nil {
		return nil, fmt.Errorf("listar faltantes: %w", err)
	}
	defer filas.Close()
	out := []dominio.Faltante{}
	vistos := map[int64]bool{}
	for filas.Next() {
		var (
			f      dominio.Faltante
			creado string
		)
		if err := filas.Scan(&f.ProductoID, &f.ProductoNombre, &f.UsuarioID, &f.UsuarioNombre, &f.Nivel, &creado); err != nil {
			return nil, fmt.Errorf("leer faltante: %w", err)
		}
		if vistos[f.ProductoID] {
			continue
		}
		vistos[f.ProductoID] = true
		if f.AnotadoEn, err = db.LeerFecha(creado); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, filas.Err()
}

// InsertarFaltante agrega una marca.
func (*Repositorio) InsertarFaltante(ctx context.Context, q db.Ejecutor, productoID, usuarioID int64, nivel dominio.NivelFaltante, ahora time.Time) error {
	if _, err := q.ExecContext(ctx, "INSERT INTO faltante_anotado (producto_id, usuario_id, nivel, created_at) VALUES (?, ?, ?, ?)",
		productoID, usuarioID, string(nivel), db.Fecha(ahora)); err != nil {
		return fmt.Errorf("insertar faltante: %w", err)
	}
	return nil
}

// QuitarFaltante cierra las marcas del producto que no vencieron, también las que tapó una compra: si después se anula
// esa compra, lo que se quitó no vuelve.
func (*Repositorio) QuitarFaltante(ctx context.Context, q db.Ejecutor, productoID, usuarioID int64, ahora time.Time) error {
	if _, err := q.ExecContext(ctx, `UPDATE faltante_anotado SET quitado_por = ?, quitado_en = ?
		WHERE producto_id = ? AND quitado_en IS NULL AND created_at > ?`,
		usuarioID, db.Fecha(ahora), productoID, db.Fecha(ahora.Add(-dominio.VigenciaFaltante))); err != nil {
		return fmt.Errorf("quitar faltante: %w", err)
	}
	return nil
}
