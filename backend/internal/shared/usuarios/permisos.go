package usuarios

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
)

// AccionUsuarioPermisosCambiados es la acción de auditoría de cambiar lo que un cajero puede hacer sin PIN.
const AccionUsuarioPermisosCambiados = "USUARIO_PERMISOS_CAMBIADOS"

// Permiso es una acción de RN-21 que un cajero puede tener habilitada sin el PIN del Dueño. Son tres y no más.
type Permiso string

const (
	PermisoDescuentos   Permiso = "descuentos"
	PermisoAbrirCajon   Permiso = "abrir_cajon"
	PermisoDevoluciones Permiso = "devoluciones"
)

// columnaPermiso es la columna de usuario de cada permiso; uno desconocido no tiene columna y queda negado.
var columnaPermiso = map[Permiso]string{
	PermisoDescuentos:   "puede_descuentos",
	PermisoAbrirCajon:   "puede_abrir_cajon",
	PermisoDevoluciones: "puede_devoluciones",
}

// Permisos es lo que un cajero puede hacer sin el PIN del Dueño.
type Permisos struct {
	Descuentos   bool `json:"descuentos"`
	AbrirCajon   bool `json:"abrir_cajon"`
	Devoluciones bool `json:"devoluciones"`
	// Compras: «Hace las compras» (RF-94). No reemplaza ningún PIN: deja recibir compras encargadas en el celular.
	Compras bool `json:"compras"`
}

func leerPermisos(ctx context.Context, q db.Ejecutor, id int64) (Permisos, error) {
	var p Permisos
	err := q.QueryRowContext(ctx, `SELECT puede_descuentos, puede_abrir_cajon, puede_devoluciones, puede_comprar FROM usuario
		WHERE id = ?`, id).Scan(&p.Descuentos, &p.AbrirCajon, &p.Devoluciones, &p.Compras)
	if err != nil {
		return Permisos{}, fmt.Errorf("leer los permisos: %w", err)
	}
	return p, nil
}

// soloCajero es cajeroActivo para lo que no vale para el Encargado: ErrSoloCajero.
func soloCajero(ctx context.Context, q db.Ejecutor, id int64) error {
	if err := cajeroActivo(ctx, q, id); err != nil {
		return err
	}
	var rol string
	if err := q.QueryRowContext(ctx, "SELECT rol FROM usuario WHERE id = ?", id).Scan(&rol); err != nil {
		return fmt.Errorf("buscar el usuario: %w", err)
	}
	if rol != rolCajero {
		return ErrSoloCajero
	}
	return nil
}

// PermisosDe devuelve los permisos de un cajero activo (ErrNoExiste; ErrEsDueno si es el Dueño; ErrSoloCajero).
func (s *Servicio) PermisosDe(ctx context.Context, id int64) (Permisos, error) {
	q := s.base.Lector()
	if err := soloCajero(ctx, q, id); err != nil {
		return Permisos{}, err
	}
	return leerPermisos(ctx, q, id)
}

// FijarPermisos reemplaza los permisos de un cajero y audita el cambio (RN-21). aut es la autorización del Dueño.
func (s *Servicio) FijarPermisos(ctx context.Context, id int64, p Permisos, aut Autorizacion, operadorID, dispositivoID int64) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := soloCajero(ctx, tx, id); err != nil {
			return err
		}
		antes, err := leerPermisos(ctx, tx, id)
		if err != nil || antes == p {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE usuario SET puede_descuentos = ?, puede_abrir_cajon = ?, puede_devoluciones = ?,
			puede_comprar = ?, updated_at = ? WHERE id = ?`, p.Descuentos, p.AbrirCajon, p.Devoluciones, p.Compras, db.Fecha(s.reloj.Ahora()), id); err != nil {
			return fmt.Errorf("guardar los permisos: %w", err)
		}
		return s.auditarUsuario(ctx, tx, AccionUsuarioPermisosCambiados, aut, operadorID, dispositivoID, id,
			map[string]Permisos{"antes": antes, "despues": p})
	})
}

// CajeroPuede dice si quien opera es un Cajero activo con ese permiso. El operador sale del contexto (lo pone el
// servidor desde la sesión) y el permiso se lee de la base en cada acción: nunca lo manda la pantalla. q es el
// ejecutor de quien llama (nil = lector), para volver a mirarlo dentro de la transacción.
func (s *Servicio) CajeroPuede(ctx context.Context, q db.Ejecutor, permiso Permiso) (bool, error) {
	op, ok := operador.De(ctx)
	columna := columnaPermiso[permiso]
	if !ok || op.Rol != rolCajero || op.UsuarioID == 0 || columna == "" {
		return false, nil
	}
	if q == nil {
		q = s.base.Lector()
	}
	var puede bool
	err := q.QueryRowContext(ctx, "SELECT "+columna+" FROM usuario WHERE id = ? AND rol = 'CAJERO' AND activo = 1 AND deleted_at IS NULL",
		op.UsuarioID).Scan(&puede)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("leer el permiso: %w", err)
	}
	return puede, nil
}
