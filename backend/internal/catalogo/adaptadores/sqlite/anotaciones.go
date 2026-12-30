package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
)

// LeerAnotacion busca por su clave una anotación de un celular ya aplicada (RN-29).
func (*Repositorio) LeerAnotacion(ctx context.Context, q db.Ejecutor, clave string) (servicio.FilaAnotacion, bool, error) {
	f := servicio.FilaAnotacion{Clave: clave}
	var anotada, creada string
	err := q.QueryRowContext(ctx, `SELECT tipo, huella, usuario_id, subida_por, dispositivo_id, anotada_en, created_at
		FROM anotacion_celular WHERE clave = ?`, clave).Scan(&f.Tipo, &f.Huella, &f.UsuarioID, &f.SubidaPor, &f.DispositivoID, &anotada, &creada)
	if errors.Is(err, sql.ErrNoRows) {
		return f, false, nil
	}
	if err != nil {
		return f, false, fmt.Errorf("leer anotación: %w", err)
	}
	if f.AnotadaEn, err = db.LeerFecha(anotada); err != nil {
		return f, false, err
	}
	f.CreatedAt, err = db.LeerFecha(creada)
	return f, err == nil, err
}

// InsertarAnotacion registra la clave de una anotación aplicada.
func (*Repositorio) InsertarAnotacion(ctx context.Context, q db.Ejecutor, f servicio.FilaAnotacion) error {
	if _, err := q.ExecContext(ctx, `INSERT INTO anotacion_celular (clave, tipo, huella, usuario_id, subida_por, dispositivo_id, anotada_en, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, f.Clave, f.Tipo, f.Huella, f.UsuarioID, f.SubidaPor, f.DispositivoID,
		db.Fecha(f.AnotadaEn), db.Fecha(f.CreatedAt)); err != nil {
		return fmt.Errorf("registrar anotación: %w", err)
	}
	return nil
}

// RolDeUsuario devuelve el rol, también de uno dado de baja; vacío si no está en la base.
func (*Repositorio) RolDeUsuario(ctx context.Context, q db.Ejecutor, id int64) (string, error) {
	var rol string
	if err := q.QueryRowContext(ctx, "SELECT coalesce((SELECT rol FROM usuario WHERE id = ?), '')", id).Scan(&rol); err != nil {
		return "", fmt.Errorf("buscar usuario: %w", err)
	}
	return rol, nil
}

// FaltanteResueltoDesde dice si desde esa hora alguien quitó una marca del producto.
func (*Repositorio) FaltanteResueltoDesde(ctx context.Context, q db.Ejecutor, productoID int64, desde time.Time) (bool, error) {
	var hay bool
	if err := q.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM faltante_anotado WHERE producto_id = ? AND quitado_en >= ?)",
		productoID, db.Fecha(desde)).Scan(&hay); err != nil {
		return false, fmt.Errorf("buscar faltante quitado: %w", err)
	}
	return hay, nil
}
