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

const (
	accionCambiarOperador = "cambiar_operador"
	tipoCelular           = "PWA" // dispositivo.tipo de un celular
)

// OperadorDe dice quién opera un dispositivo: el Cajero guardado (en un celular, también el Encargado) o, con NULL, el
// Dueño (verificado solo si entró con su PIN desde que arrancó el servicio). En un
// celular (PWA) NULL no es el Dueño: da operador.ErrSinOperador (ver celular.go).
func (s *Servicio) OperadorDe(ctx context.Context, dispositivoID int64) (operador.Operador, error) {
	var id sql.NullInt64
	var tipo string
	err := s.base.Lector().QueryRowContext(ctx,
		"SELECT tipo, operador_usuario_id FROM dispositivo WHERE id = ?", dispositivoID).Scan(&tipo, &id)
	if err != nil {
		return operador.Operador{}, fmt.Errorf("buscar el operador del dispositivo: %w", err)
	}
	if id.Valid {
		var rol string
		err := s.base.Lector().QueryRowContext(ctx,
			"SELECT rol FROM usuario WHERE id = ? AND activo = 1 AND deleted_at IS NULL", id.Int64).Scan(&rol)
		if err == nil && (rol == rolCajero || (tipo == tipoCelular && rol == rolEncargado)) {
			return operador.Operador{UsuarioID: id.Int64, Rol: rol, DispositivoID: dispositivoID}, nil
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return operador.Operador{}, fmt.Errorf("buscar el operador: %w", err)
		}
		// Baja sin limpiar, o un Encargado guardado en la caja: vuelve el Dueño.
	}
	if tipo == tipoCelular {
		return operador.Operador{}, operador.ErrSinOperador
	}
	d, err := leerDueno(ctx, s.base.Lector())
	if err != nil {
		return operador.Operador{}, err
	}
	s.mu.RLock()
	v := s.verificados[dispositivoID]
	s.mu.RUnlock()
	verificado := v.llave == nil && v.dueno == d.ID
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
	v := s.verificados[op.DispositivoID]
	return v.dueno == op.UsuarioID && v.vigente(s.reloj.Ahora())
}

// RecordarVerificacion deja al Dueño verificado en un dispositivo: ya puso su PIN ahí (emparejar, o autorizar algo
// operando él). Con un Cajero operando no exime de nada (Exento mira el rol) y no se llama.
func (s *Servicio) RecordarVerificacion(dispositivoID, duenoID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// La de un celular no se reemplaza por una sin llave ni vencimiento.
	if s.verificados[dispositivoID].llave == nil {
		s.verificados[dispositivoID] = verificacion{dueno: duenoID}
	}
}

// OlvidarVerificacion saca la marca de Dueño verificado de un dispositivo
// (emparejar, «salir»).
func (s *Servicio) OlvidarVerificacion(dispositivoID int64) {
	s.mu.Lock()
	delete(s.verificados, dispositivoID)
	s.mu.Unlock()
}

// PersonaDe devuelve el nombre del usuario y si usa la vista simple; vacío si no existe.
func (s *Servicio) PersonaDe(ctx context.Context, usuarioID int64) (string, bool, error) {
	var nombre string
	var simple bool
	err := s.base.Lector().QueryRowContext(ctx, "SELECT nombre, vista_simple FROM usuario WHERE id = ?", usuarioID).Scan(&nombre, &simple)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("buscar la persona: %w", err)
	}
	return nombre, simple, nil
}

// HaceCompras dice si puede recibir una compra encargada (RF-94): el Dueño siempre; un Cajero, con el permiso.
func (s *Servicio) HaceCompras(ctx context.Context, usuarioID int64) (bool, error) {
	var hace bool
	err := s.base.Lector().QueryRowContext(ctx, "SELECT rol = 'DUENO' OR (rol = 'CAJERO' AND puede_comprar = 1) FROM usuario WHERE id = ?",
		usuarioID).Scan(&hace)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, fmt.Errorf("leer si hace las compras: %w", err)
	}
	return hace, nil
}

// CambiarOperador pone como operador del dispositivo al usuario elegido, con SU
// PIN. Inexistente, inactivo, sin PIN o Encargado (no opera la caja, CP-127) dan ErrPINIncorrecto. No se audita el éxito
// (los rechazos sí). Pasar al Dueño lo deja verificado; pasar a un Cajero, no.
func (s *Servicio) CambiarOperador(ctx context.Context, dispositivoID, usuarioID int64, pin registro.Secreto) (operador.Operador, error) {
	rol, err := s.identificar(ctx, dispositivoID, usuarioID, pin)
	if err != nil {
		return operador.Operador{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.guardarOperador(ctx, dispositivoID, usuarioID, rol, "", ""); err != nil {
		return operador.Operador{}, err
	}
	op := operador.Operador{UsuarioID: usuarioID, Rol: rol, DispositivoID: dispositivoID}
	if rol == rolDueno {
		s.verificados[dispositivoID] = verificacion{dueno: usuarioID}
		op.DuenoVerificado = true
	} else {
		delete(s.verificados, dispositivoID)
	}
	return op, nil
}

// identificar comprueba el PIN del usuario elegido como operador y devuelve su rol.
func (s *Servicio) identificar(ctx context.Context, dispositivoID, usuarioID int64, pin registro.Secreto) (string, error) {
	rol, phc, err := s.credencial(ctx, usuarioID)
	if err != nil {
		return "", err
	}
	// Antes de verificar: sin Argon2, sin intento y sin auditoría, igual que un id inexistente.
	if rol == rolEncargado {
		return "", ErrPINIncorrecto
	}
	if err := s.verificarPIN(ctx, pedido{
		accion: accionCambiarOperador, actorID: usuarioID, dispositivo: dispositivoID, pin: pin,
		duenoID: usuarioID, phc: phc, sujetoID: usuarioID,
	}); err != nil {
		return "", err
	}
	return rol, nil
}

// guardarOperador guarda en el dispositivo quién opera (NULL si es el Dueño) y anota el ingreso. Va con s.mu tomado en
// la caja y con s.mcel en un celular. filtro suma condiciones al dispositivo (texto fijo, nunca del cliente). phc, si no
// es "", exige que el PIN siga siendo el que se comprobó.
func (s *Servicio) guardarOperador(ctx context.Context, dispositivoID, usuarioID int64, rol, filtro, phc string) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var activo int64
		var vigente string
		if err := tx.QueryRowContext(ctx, "SELECT activo, COALESCE(pin_hash, '') FROM usuario WHERE id = ? AND deleted_at IS NULL",
			usuarioID).Scan(&activo, &vigente); err != nil || activo != 1 || (phc != "" && phc != vigente) {
			return ErrPINIncorrecto
		}
		var col any
		if rol != rolDueno {
			col = usuarioID
		}
		r, err := tx.ExecContext(ctx, "UPDATE dispositivo SET operador_usuario_id = ?, updated_at = ? WHERE id = ?"+filtro,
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
}
