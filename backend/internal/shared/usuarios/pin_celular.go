package usuarios

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

// PIN desde un celular (T-AND1-01). Un celular se pierde o se presta: sus fallos se cuentan aparte, por persona y
// sumando todos los celulares, y nunca bloquean la caja. Un bloqueo de la caja sí vale en el celular.

// cuentaCelular son los fallos de una persona desde los celulares. Vive en memoria y vale solo para el PIN (phc) con el
// que se contaron: un PIN nuevo la borra.
type cuentaCelular struct {
	phc string
	estadoIntentos
}

// cuentaDeCelular es la cuenta vigente; un bloqueo vencido la arranca de nuevo.
func (s *Servicio) cuentaDeCelular(id int64, phc string) estadoIntentos {
	s.mc.Lock()
	defer s.mc.Unlock()
	c := s.cuentas[id]
	if c.phc != phc || (c.hasta != nil && !c.bloqueado(s.reloj.Ahora())) {
		return estadoIntentos{}
	}
	return c.estadoIntentos
}

func (s *Servicio) borrarCuentaCelular(id int64) {
	s.mc.Lock()
	defer s.mc.Unlock()
	delete(s.cuentas, id)
}

// bloqueoEnCelular es hasta cuándo no puede entrar desde un celular (el mayor entre el de la caja y el propio); nil si
// puede.
func (s *Servicio) bloqueoEnCelular(ctx context.Context, id int64, phc string) (*time.Time, error) {
	caja, err := leerEstado(ctx, s.base.Lector(), id)
	if err != nil {
		return nil, err
	}
	var hasta *time.Time
	if caja.bloqueado(s.reloj.Ahora()) {
		hasta = caja.hasta
	}
	if c := s.cuentaDeCelular(id, phc); c.hasta != nil && (hasta == nil || c.hasta.After(*hasta)) {
		hasta = c.hasta
	}
	return hasta, nil
}

// credencial trae el rol y el hash de un usuario activo; inexistente, inactivo o sin PIN dan ErrPINIncorrecto.
func (s *Servicio) credencial(ctx context.Context, id int64) (rol, phc string, err error) {
	var h sql.NullString
	err = s.base.Lector().QueryRowContext(ctx,
		"SELECT rol, pin_hash FROM usuario WHERE id = ? AND activo = 1 AND deleted_at IS NULL", id).Scan(&rol, &h)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !h.Valid) {
		return "", "", ErrPINIncorrecto
	}
	if err != nil {
		return "", "", fmt.Errorf("buscar el usuario: %w", err)
	}
	return rol, h.String, nil
}

// identificarCelular comprueba el PIN puesto en un celular y devuelve el rol y el hash contra el que se comprobó.
// Atiende de a uno en todo el servidor y mira el bloqueo ya con el turno: muchos pedidos juntos no calculan más Argon2
// que los intentos permitidos, ni hacen cola delante de la caja.
func (s *Servicio) identificarCelular(ctx context.Context, dispositivoID, usuarioID int64, pin registro.Secreto) (rol, phc string, err error) {
	select {
	case s.turnoCelular <- struct{}{}:
	case <-ctx.Done():
		return "", "", ctx.Err()
	}
	defer func() { <-s.turnoCelular }()
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	// Con el turno tomado el intento se termina y se cuenta, aunque quien lo pidió corte la conexión.
	ctx = context.WithoutCancel(ctx)
	if rol, phc, err = s.credencial(ctx, usuarioID); err != nil {
		return "", "", err
	}
	p := pedido{accion: accionCambiarOperador, actorID: usuarioID, dispositivo: dispositivoID, pin: pin,
		duenoID: usuarioID, phc: phc, sujetoID: usuarioID}
	frenado := func() error {
		hasta, err := s.bloqueoEnCelular(ctx, usuarioID, phc)
		if err != nil || hasta == nil {
			return err
		}
		return s.rechazoBloqueado(ctx, nil, p, *hasta)
	}
	if err := frenado(); err != nil {
		return "", "", err
	}
	if err := ValidarFormatoPIN(pin); err != nil {
		return "", "", s.rechazarSolo(ctx, p, motivoFormato, ErrFormatoPIN)
	}
	ok, err := s.hash.Verificar(pin, phc)
	if err != nil {
		return "", "", err
	}
	// La caja pudo bloquear a esta persona mientras se calculaba.
	if err := frenado(); err != nil {
		return "", "", err
	}
	if !ok {
		return "", "", s.contarFalloCelular(ctx, p)
	}
	s.borrarCuentaCelular(usuarioID)
	return rol, phc, nil
}

func (s *Servicio) guardarCuentaCelular(id int64, c cuentaCelular) {
	s.mc.Lock()
	defer s.mc.Unlock()
	s.cuentas[id] = c
}

// contarFalloCelular suma un fallo, lo audita (y el bloqueo, si es el quinto) y devuelve ErrPINIncorrecto. Va con el
// turno tomado. Se cuenta antes de escribir: si la auditoría falla, el intento vale igual y el bloqueo dura el mínimo.
func (s *Servicio) contarFalloCelular(ctx context.Context, p pedido) error {
	c := cuentaCelular{phc: p.phc, estadoIntentos: s.cuentaDeCelular(p.sujetoID, p.phc)}
	c.intentos++
	ahora := s.reloj.Ahora()
	if c.intentos >= MaxIntentos {
		hasta := ahora.Add(DuracionDelBloqueo(0))
		c.hasta = &hasta
	}
	s.guardarCuentaCelular(p.sujetoID, c)
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		id := p.duenoID
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: p.actorID, DispositivoID: p.dispositivo, Accion: AccionPINRechazado,
			Entidad: entidadAudito, EntidadID: &id,
			Detalle: detalleRechazo{AccionSolicitada: p.accion, Motivo: motivoIncorrecto},
		}); err != nil {
			return err
		}
		if c.intentos < MaxIntentos {
			return nil
		}
		previos, err := bloqueosRecientes(ctx, tx, p.sujetoID, ahora.Add(-VentanaBloqueos), true)
		if err != nil {
			return err
		}
		hasta := ahora.Add(DuracionDelBloqueo(previos))
		c.hasta = &hasta
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: p.actorID, DispositivoID: p.dispositivo, Accion: AccionUsuarioBloqueado,
			Entidad: entidadAudito, EntidadID: &id,
			Detalle: map[string]string{"hasta": db.Fecha(hasta)},
		})
		return err
	})
	if err != nil {
		return err
	}
	s.guardarCuentaCelular(p.sujetoID, c)
	return ErrPINIncorrecto
}

// intentosRestantesCelular es cuántos PIN errados le faltan a una persona para que no la dejen entrar desde un celular.
func (s *Servicio) intentosRestantesCelular(ctx context.Context, usuarioID int64) (int, error) {
	_, phc, err := s.credencial(ctx, usuarioID)
	if errors.Is(err, ErrPINIncorrecto) {
		return MaxIntentos, nil
	}
	if err != nil {
		return 0, err
	}
	hasta, err := s.bloqueoEnCelular(ctx, usuarioID, phc)
	if err != nil || hasta != nil {
		return 0, err
	}
	return max(0, MaxIntentos-int(s.cuentaDeCelular(usuarioID, phc).intentos)), nil
}
