package sqlite

import (
	"context"
	"fmt"
	"time"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/db"
)

// UsosFondo guarda los usos de «Quitar fondo» en foto_quitar_fondo_uso, de solo agregado (RF-56).
type UsosFondo struct{ base *db.Base }

var _ servicio.RegistroUsosFondo = (*UsosFondo)(nil)

// NuevoUsosFondo arma el registro sobre la base.
func NuevoUsosFondo(base *db.Base) *UsosFondo { return &UsosFondo{base: base} }

// RegistrarUso cuenta y guarda en la misma transacción: el tope no se pasa con pedidos a la vez.
func (r *UsosFondo) RegistrarUso(ctx context.Context, u servicio.UsoFondo, desde, hasta time.Time, tope int) error {
	return r.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var usados int
		if err := tx.QueryRowContext(ctx,
			"SELECT count(*) FROM foto_quitar_fondo_uso WHERE created_at >= ? AND created_at < ?",
			db.Fecha(desde), db.Fecha(hasta)).Scan(&usados); err != nil {
			return fmt.Errorf("contar los usos del día: %w", err)
		}
		if usados >= tope {
			return dominio.ErrTopeQuitarFondo
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO foto_quitar_fondo_uso (producto_id, usuario_id, dispositivo_id, created_at) VALUES (?, ?, ?, ?)`,
			u.ProductoID, u.UsuarioID, u.DispositivoID, db.Fecha(u.FechaHora)); err != nil {
			return fmt.Errorf("registrar el uso de quitar fondo: %w", err)
		}
		return nil
	})
}
