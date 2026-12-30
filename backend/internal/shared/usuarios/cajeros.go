package usuarios

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

const maxNombre = 40

// CrearUsuario da de alta un Cajero o un Encargado con PIN y audita USUARIO_CREADO (RF-26, RF-99). El Encargado nace
// con la vista simple. aut es la autorización del Dueño (RequierePIN); operadorID es quien opera.
func (s *Servicio) CrearUsuario(ctx context.Context, rol, nombre string, pin registro.Secreto, aut Autorizacion, operadorID, dispositivoID int64) (Usuario, error) {
	if rol != rolCajero && rol != rolEncargado {
		return Usuario{}, ErrRolInvalido
	}
	nombre = strings.TrimSpace(nombre)
	if n := utf8.RuneCountInString(nombre); n < 1 || n > maxNombre {
		return Usuario{}, ErrNombreInvalido
	}
	if err := ValidarFormatoPIN(pin); err != nil {
		return Usuario{}, err
	}
	// El nombre se mira antes: un alta que va a fallar no tiene por qué decir nada del PIN.
	if repetido, err := nombreEnUso(ctx, s.base.Lector(), nombre); err != nil || repetido {
		if err == nil {
			err = ErrNombreRepetido
		}
		return Usuario{}, err
	}
	if err := s.exigirPINLibre(ctx, pin, 0, AccionUsuarioCreado, operadorID, dispositivoID); err != nil {
		return Usuario{}, err
	}
	phc, err := s.hash.Hashear(pin)
	if err != nil {
		return Usuario{}, err
	}
	var u Usuario
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		repetido, err := nombreEnUso(ctx, tx, nombre)
		if err != nil {
			return err
		}
		if repetido {
			return ErrNombreRepetido
		}
		ahora := db.Fecha(s.reloj.Ahora())
		simple := rol == rolEncargado
		r, err := tx.ExecContext(ctx, `INSERT INTO usuario (nombre, rol, pin_hash, activo, created_at, updated_at, vista_simple)
			VALUES (?, ?, ?, 1, ?, ?, ?)`, nombre, rol, phc, ahora, ahora, simple)
		if err != nil {
			return fmt.Errorf("crear el Cajero: %w", err)
		}
		id, err := r.LastInsertId()
		if err != nil {
			return fmt.Errorf("crear el Cajero: %w", err)
		}
		u = Usuario{ID: id, Nombre: nombre, Rol: rol, TienePIN: true, Activo: true, VistaSimple: simple}
		return s.auditarUsuario(ctx, tx, AccionUsuarioCreado, aut, operadorID, dispositivoID, id, map[string]string{"nombre": nombre, "rol": rol})
	})
	if err != nil {
		return Usuario{}, err
	}
	return u, nil
}

func (s *Servicio) auditarUsuario(ctx context.Context, tx db.Ejecutor, accion string, aut Autorizacion, operadorID, dispositivoID, id int64, detalle any) error {
	por := aut.AutorizadoPor
	_, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID: operadorID, AutorizadoPor: &por, DispositivoID: dispositivoID,
		Accion: accion, Entidad: entidadAudito, EntidadID: &id, Detalle: detalle,
	})
	return err
}

// esEncargado dice si ese usuario es un Encargado, para nombrarlo bien en un mensaje.
func (s *Servicio) esEncargado(ctx context.Context, id int64) bool {
	var n int
	err := s.base.Lector().QueryRowContext(ctx, "SELECT count(*) FROM usuario WHERE id = ? AND rol = ?", id, rolEncargado).Scan(&n)
	return err == nil && n == 1
}

// cajeroActivo confirma un usuario activo que no es el Dueño (Cajero o Encargado): ErrNoExiste si no hay; ErrEsDueno.
func cajeroActivo(ctx context.Context, tx db.Ejecutor, id int64) error {
	var rol string
	err := tx.QueryRowContext(ctx, "SELECT rol FROM usuario WHERE id = ? AND activo = 1 AND deleted_at IS NULL", id).Scan(&rol)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNoExiste
	}
	if err != nil {
		return fmt.Errorf("buscar el usuario: %w", err)
	}
	if rol == rolDueno {
		return ErrEsDueno
	}
	return nil
}

// DarDeBajaCajero da de baja (activo = 0) a un Cajero, deja en NULL el operador de
// los dispositivos que lo tenían y audita USUARIO_DESACTIVADO. No tiene vuelta atrás.
func (s *Servicio) DarDeBajaCajero(ctx context.Context, id int64, aut Autorizacion, operadorID, dispositivoID int64) error {
	var celulares []int64 // los que operaba
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := cajeroActivo(ctx, tx, id); err != nil {
			return err
		}
		ahora := db.Fecha(s.reloj.Ahora())
		if _, err := tx.ExecContext(ctx, "UPDATE usuario SET activo = 0, updated_at = ? WHERE id = ?", ahora, id); err != nil {
			return fmt.Errorf("dar de baja al Cajero: %w", err)
		}
		var err error
		if celulares, err = celularesDe(ctx, tx, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE dispositivo SET operador_usuario_id = NULL, updated_at = ? WHERE operador_usuario_id = ?", ahora, id); err != nil {
			return fmt.Errorf("limpiar el operador de los dispositivos: %w", err)
		}
		return s.auditarUsuario(ctx, tx, AccionUsuarioDesactivado, aut, operadorID, dispositivoID, id, nil)
	})
	if err != nil {
		return err
	}
	for _, c := range celulares {
		s.avisarCambioCelular(c)
	}
	return nil
}

// celularesDe devuelve los celulares que está operando un usuario.
func celularesDe(ctx context.Context, q db.Ejecutor, usuarioID int64) ([]int64, error) {
	rows, err := q.QueryContext(ctx, "SELECT id FROM dispositivo WHERE operador_usuario_id = ? AND tipo = ?", usuarioID, tipoCelular)
	if err != nil {
		return nil, fmt.Errorf("leer los celulares del usuario: %w", err)
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("leer los celulares del usuario: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("leer los celulares del usuario: %w", err)
	}
	return ids, nil
}

// CambiarPINCajero cambia el PIN de un Cajero, limpia su contador y su bloqueo, lo saca de los celulares donde esté
// y audita USUARIO_PIN_CAMBIADO (sin el PIN).
func (s *Servicio) CambiarPINCajero(ctx context.Context, id int64, nuevo registro.Secreto, aut Autorizacion, operadorID, dispositivoID int64) error {
	if err := ValidarFormatoPIN(nuevo); err != nil {
		return err
	}
	if err := s.exigirPINLibre(ctx, nuevo, id, AccionUsuarioPINCambiado, operadorID, dispositivoID); err != nil {
		return err
	}
	phc, err := s.hash.Hashear(nuevo)
	if err != nil {
		return err
	}
	var celulares []int64 // los que operaba
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := cajeroActivo(ctx, tx, id); err != nil {
			return err
		}
		ahora := db.Fecha(s.reloj.Ahora())
		if _, err := tx.ExecContext(ctx, `UPDATE usuario SET pin_hash = ?, intentos_fallidos = 0, bloqueado_hasta = NULL, updated_at = ?
			WHERE id = ?`, phc, ahora, id); err != nil {
			return fmt.Errorf("cambiar el PIN del Cajero: %w", err)
		}
		var err error
		if celulares, err = celularesDe(ctx, tx, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE dispositivo SET operador_usuario_id = NULL, updated_at = ?
			WHERE operador_usuario_id = ? AND tipo = ?`, ahora, id, tipoCelular); err != nil {
			return fmt.Errorf("sacar al Cajero de los celulares: %w", err)
		}
		return s.auditarUsuario(ctx, tx, AccionUsuarioPINCambiado, aut, operadorID, dispositivoID, id, nil)
	})
	if err != nil {
		return err
	}
	for _, c := range celulares {
		s.avisarCambioCelular(c)
	}
	return nil
}

// AccionUsuarioDesbloqueado es la acción de auditoría de levantar el bloqueo de un cajero.
const AccionUsuarioDesbloqueado = "USUARIO_DESBLOQUEADO"

// DesbloquearCajero borra los intentos fallidos y el bloqueo de un cajero, también el de los celulares, y audita
// USUARIO_DESBLOQUEADO.
func (s *Servicio) DesbloquearCajero(ctx context.Context, id int64, aut Autorizacion, operadorID, dispositivoID int64) error {
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := cajeroActivo(ctx, tx, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE usuario SET intentos_fallidos = 0, bloqueado_hasta = NULL, updated_at = ? WHERE id = ?",
			db.Fecha(s.reloj.Ahora()), id); err != nil {
			return fmt.Errorf("desbloquear al Cajero: %w", err)
		}
		return s.auditarUsuario(ctx, tx, AccionUsuarioDesbloqueado, aut, operadorID, dispositivoID, id, nil)
	})
	if err != nil {
		return err
	}
	s.borrarCuentaCelular(id)
	return nil
}

// AccionUsuarioReactivado es la acción de auditoría de volver a dar de alta a un cajero.
const AccionUsuarioReactivado = "USUARIO_REACTIVADO"

// ReactivarCajero vuelve a activar un cajero dado de baja y audita USUARIO_REACTIVADO. Vuelve con su PIN, sin
// intentos ni bloqueo y sin permisos (hay que dárselos de nuevo). Ya activo: no hace nada. ErrNombreRepetido si
// mientras tanto se creó otro con su nombre.
func (s *Servicio) ReactivarCajero(ctx context.Context, id int64, aut Autorizacion, operadorID, dispositivoID int64) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var rol, nombre string
		var activo bool
		err := tx.QueryRowContext(ctx, "SELECT rol, nombre, activo FROM usuario WHERE id = ? AND deleted_at IS NULL", id).Scan(&rol, &nombre, &activo)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNoExiste
		}
		if err != nil {
			return fmt.Errorf("buscar el usuario: %w", err)
		}
		if rol == rolDueno {
			return ErrEsDueno
		}
		if activo {
			return nil
		}
		repetido, err := nombreEnUso(ctx, tx, nombre)
		if err != nil {
			return err
		}
		if repetido {
			return ErrNombreRepetido
		}
		if _, err := tx.ExecContext(ctx, `UPDATE usuario SET activo = 1, intentos_fallidos = 0, bloqueado_hasta = NULL,
			puede_descuentos = 0, puede_abrir_cajon = 0, puede_devoluciones = 0, puede_comprar = 0, updated_at = ? WHERE id = ?`,
			db.Fecha(s.reloj.Ahora()), id); err != nil {
			return fmt.Errorf("reactivar al Cajero: %w", err)
		}
		return s.auditarUsuario(ctx, tx, AccionUsuarioReactivado, aut, operadorID, dispositivoID, id, nil)
	})
}

// ListarActivos trae los usuarios activos: el Dueño primero y después por nombre.
// BloqueadoHasta es nil si el bloqueo ya venció.
func (s *Servicio) ListarActivos(ctx context.Context) ([]Usuario, error) {
	return s.listar(ctx, false)
}

// ListarConBajas suma los usuarios dados de baja (RF-32).
func (s *Servicio) ListarConBajas(ctx context.Context) ([]Usuario, error) {
	return s.listar(ctx, true)
}

func (s *Servicio) listar(ctx context.Context, conBajas bool) ([]Usuario, error) {
	rows, err := s.base.Lector().QueryContext(ctx, `SELECT id, nombre, rol, pin_hash IS NOT NULL, bloqueado_hasta,
		activo, ultimo_ingreso, vista_simple FROM usuario WHERE (activo = 1 OR ?) AND deleted_at IS NULL
		ORDER BY (rol <> 'DUENO'), activo DESC, nombre COLLATE NOCASE, id`, conBajas)
	if err != nil {
		return nil, fmt.Errorf("listar usuarios: %w", err)
	}
	defer rows.Close()
	ahora := s.reloj.Ahora()
	var out []Usuario
	for rows.Next() {
		var u Usuario
		var h, ingreso sql.NullString
		if err := rows.Scan(&u.ID, &u.Nombre, &u.Rol, &u.TienePIN, &h, &u.Activo, &ingreso, &u.VistaSimple); err != nil {
			return nil, fmt.Errorf("listar usuarios: %w", err)
		}
		if h.Valid {
			if t, err := db.LeerFecha(h.String); err == nil && ahora.Before(t) {
				u.BloqueadoHasta = &t
			}
		}
		if ingreso.Valid {
			if t, err := db.LeerFecha(ingreso.String); err == nil {
				u.UltimoIngreso = &t
			}
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listar usuarios: %w", err)
	}
	return out, nil
}

// nombreEnUso dice si ya hay un usuario activo con ese nombre, sin distinguir mayúsculas.
func nombreEnUso(ctx context.Context, tx db.Ejecutor, nombre string) (bool, error) {
	rows, err := tx.QueryContext(ctx, "SELECT nombre FROM usuario WHERE activo = 1 AND deleted_at IS NULL")
	if err != nil {
		return false, fmt.Errorf("buscar nombres: %w", err)
	}
	defer rows.Close()
	repetido := false
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return false, fmt.Errorf("buscar nombres: %w", err)
		}
		repetido = repetido || strings.EqualFold(n, nombre)
	}
	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("buscar nombres: %w", err)
	}
	return repetido, nil
}
