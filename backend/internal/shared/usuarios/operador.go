package usuarios

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
)

const accionCambiarOperador = "cambiar_operador"

// OperadorDe dice quién opera un dispositivo: el Cajero guardado o, con NULL, el
// Dueño (verificado solo si entró con su PIN desde que arrancó el servicio).
func (s *Servicio) OperadorDe(ctx context.Context, dispositivoID int64) (operador.Operador, error) {
	var id sql.NullInt64
	err := s.base.Lector().QueryRowContext(ctx,
		"SELECT operador_usuario_id FROM dispositivo WHERE id = ?", dispositivoID).Scan(&id)
	if err != nil {
		return operador.Operador{}, fmt.Errorf("buscar el operador del dispositivo: %w", err)
	}
	if id.Valid {
		var rol string
		err := s.base.Lector().QueryRowContext(ctx,
			"SELECT rol FROM usuario WHERE id = ? AND activo = 1 AND deleted_at IS NULL", id.Int64).Scan(&rol)
		if err == nil {
			return operador.Operador{UsuarioID: id.Int64, Rol: rol, DispositivoID: dispositivoID}, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return operador.Operador{}, fmt.Errorf("buscar el operador: %w", err)
		}
		// Operador dado de baja sin limpiar: vuelve el Dueño.
	}
	d, err := leerDueno(ctx, s.base.Lector())
	if err != nil {
		return operador.Operador{}, err
	}
	s.mu.RLock()
	verificado := s.verificados[dispositivoID] == d.ID
	s.mu.RUnlock()
	return operador.Operador{UsuarioID: d.ID, Rol: rolDueno, DispositivoID: dispositivoID, DuenoVerificado: verificado}, nil
}

// NombreDe devuelve el nombre del usuario; vacío si no existe (el manejador HTTP no hace SQL).
func (s *Servicio) NombreDe(ctx context.Context, usuarioID int64) (string, error) {
	var nombre string
	err := s.base.Lector().QueryRowContext(ctx, "SELECT nombre FROM usuario WHERE id = ?", usuarioID).Scan(&nombre)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("buscar el nombre del usuario: %w", err)
	}
	return nombre, nil
}

// Exento dice si el contexto trae al Dueño verificado en su dispositivo, que
// la memoria confirma en este momento (no alcanza lo que diga el contexto).
func (s *Servicio) Exento(ctx context.Context) bool {
	op, ok := operador.De(ctx)
	if !ok || op.Rol != rolDueno || op.UsuarioID == 0 {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.verificados[op.DispositivoID] == op.UsuarioID
}

// RecordarVerificacion deja al Dueño verificado en un dispositivo: ya puso su PIN ahí (emparejar, o autorizar algo
// operando él). Con un Cajero operando no exime de nada (Exento mira el rol) y no se llama.
func (s *Servicio) RecordarVerificacion(dispositivoID, duenoID int64) {
	s.mu.Lock()
	s.verificados[dispositivoID] = duenoID
	s.mu.Unlock()
}

// OlvidarVerificacion saca la marca de Dueño verificado de un dispositivo
// (emparejar, «salir»).
func (s *Servicio) OlvidarVerificacion(dispositivoID int64) {
	s.mu.Lock()
	delete(s.verificados, dispositivoID)
	s.mu.Unlock()
}

// CambiarOperador pone como operador del dispositivo al usuario elegido, con SU
// PIN. Inexistente, inactivo o sin PIN dan ErrPINIncorrecto. No se audita el éxito
// (los rechazos sí). Pasar al Dueño lo deja verificado; pasar a un Cajero, no.
func (s *Servicio) CambiarOperador(ctx context.Context, dispositivoID, usuarioID int64, pin registro.Secreto) (operador.Operador, error) {
	var rol string
	var phc sql.NullString
	err := s.base.Lector().QueryRowContext(ctx,
		"SELECT rol, pin_hash FROM usuario WHERE id = ? AND activo = 1 AND deleted_at IS NULL", usuarioID).Scan(&rol, &phc)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !phc.Valid) {
		return operador.Operador{}, ErrPINIncorrecto
	}
	if err != nil {
		return operador.Operador{}, fmt.Errorf("buscar el usuario: %w", err)
	}
	if err := s.verificarPIN(ctx, pedido{
		accion: accionCambiarOperador, actorID: usuarioID, dispositivo: dispositivoID, pin: pin,
		duenoID: usuarioID, phc: phc.String, sujetoID: usuarioID,
	}); err != nil {
		return operador.Operador{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var activo int64
		if err := tx.QueryRowContext(ctx, "SELECT activo FROM usuario WHERE id = ? AND deleted_at IS NULL", usuarioID).Scan(&activo); err != nil || activo != 1 {
			return ErrPINIncorrecto
		}
		var col any
		if rol != rolDueno {
			col = usuarioID
		}
		r, err := tx.ExecContext(ctx, "UPDATE dispositivo SET operador_usuario_id = ?, updated_at = ? WHERE id = ?",
			col, db.Fecha(s.reloj.Ahora()), dispositivoID)
		if err != nil {
			return fmt.Errorf("guardar el operador: %w", err)
		}
		if n, _ := r.RowsAffected(); n != 1 {
			return errors.New("dispositivo inexistente")
		}
		if _, err := tx.ExecContext(ctx, "UPDATE usuario SET ultimo_ingreso = ? WHERE id = ?",
			db.Fecha(s.reloj.Ahora()), usuarioID); err != nil {
			return fmt.Errorf("anotar el ingreso: %w", err)
		}
		return nil
	})
	if err != nil {
		return operador.Operador{}, err
	}
	op := operador.Operador{UsuarioID: usuarioID, Rol: rol, DispositivoID: dispositivoID}
	if rol == rolDueno {
		s.verificados[dispositivoID] = usuarioID
		op.DuenoVerificado = true
	} else {
		delete(s.verificados, dispositivoID)
	}
	return op, nil
}
