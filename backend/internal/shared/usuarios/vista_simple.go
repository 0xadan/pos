package usuarios

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/backend/internal/shared/db"
)

// AccionUsuarioVistaSimple es la acción de auditoría de prender o apagar la vista simple de una persona.
const AccionUsuarioVistaSimple = "USUARIO_VISTA_SIMPLE"

// FijarVistaSimple prende o apaga la vista simple de cualquier usuario activo, también el Dueño (RF-99). Cambia solo
// cómo se ve el celular. Audita el cambio; sin cambio no hace nada. aut es la autorización del Dueño.
func (s *Servicio) FijarVistaSimple(ctx context.Context, id int64, valor bool, aut Autorizacion, operadorID, dispositivoID int64) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var antes bool
		err := tx.QueryRowContext(ctx, "SELECT vista_simple FROM usuario WHERE id = ? AND activo = 1 AND deleted_at IS NULL", id).Scan(&antes)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNoExiste
		}
		if err != nil {
			return fmt.Errorf("buscar el usuario: %w", err)
		}
		if antes == valor {
			return nil
		}
		if _, err := tx.ExecContext(ctx, "UPDATE usuario SET vista_simple = ?, updated_at = ? WHERE id = ?",
			valor, db.Fecha(s.reloj.Ahora()), id); err != nil {
			return fmt.Errorf("guardar la vista simple: %w", err)
		}
		return s.auditarUsuario(ctx, tx, AccionUsuarioVistaSimple, aut, operadorID, dispositivoID, id,
			map[string]bool{"antes": antes, "despues": valor})
	})
}
