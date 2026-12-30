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

// claveCuenta separa por persona y por propósito: entrar al celular, o autorizar con el PIN del Dueño.
type claveCuenta struct {
	usuario  int64
	autoriza bool
}

// cuentaCelular son los fallos de una persona desde los celulares. Vive en memoria y vale solo para el PIN (phc) con el
// que se contaron: un PIN nuevo la borra.
type cuentaCelular struct {
	phc string
	estadoIntentos
}

// cuentaDeCelular es la cuenta vigente; un bloqueo vencido la arranca de nuevo.
func (s *Servicio) cuentaDeCelular(clave claveCuenta, phc string) estadoIntentos {
	s.mc.Lock()
	defer s.mc.Unlock()
	c := s.cuentas[clave]
	if c.phc != phc || (c.hasta != nil && !c.bloqueado(s.reloj.Ahora())) {
		return estadoIntentos{}
	}
	return c.estadoIntentos
}

func (s *Servicio) borrarCuentaCelular(id int64) {
	s.mc.Lock()
	defer s.mc.Unlock()
	delete(s.cuentas, claveCuenta{usuario: id})
	delete(s.cuentas, claveCuenta{usuario: id, autoriza: true})
}

// bloqueoEnCelular es hasta cuándo no puede entrar desde un celular (el mayor entre el de la caja y el propio); nil si
// puede.
func (s *Servicio) bloqueoEnCelular(ctx context.Context, clave claveCuenta, phc string) (*time.Time, error) {
	caja, err := leerEstado(ctx, s.base.Lector(), clave.usuario)
	if err != nil {
		return nil, err
	}
	var hasta *time.Time
	if caja.bloqueado(s.reloj.Ahora()) {
		hasta = caja.hasta
	}
	if c := s.cuentaDeCelular(clave, phc); c.hasta != nil && (hasta == nil || c.hasta.After(*hasta)) {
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
		hasta, err := s.bloqueoEnCelular(ctx, claveCuenta{usuario: usuarioID}, phc)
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
		return "", "", s.contarFalloCelular(ctx, claveCuenta{usuario: usuarioID}, p)
	}
	s.borrarCuentaEntrada(usuarioID)
	return rol, phc, nil
}

// borrarCuentaEntrada limpia solo los fallos al entrar: el PIN propio no borra los puestos contra el del Dueño.
func (s *Servicio) borrarCuentaEntrada(id int64) {
	s.mc.Lock()
	defer s.mc.Unlock()
	delete(s.cuentas, claveCuenta{usuario: id})
}

func (s *Servicio) guardarCuentaCelular(clave claveCuenta, c cuentaCelular) {
	s.mc.Lock()
	defer s.mc.Unlock()
	s.cuentas[clave] = c
}

// esCelular dice si el dispositivo es un celular vinculado.
func (s *Servicio) esCelular(ctx context.Context, dispositivoID int64) (bool, error) {
	var es bool
	err := s.base.Lector().QueryRowContext(ctx, "SELECT tipo = '"+tipoCelular+"' FROM dispositivo WHERE id = ?", dispositivoID).Scan(&es)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("leer el dispositivo: %w", err)
	}
	return es, nil
}

// autorizarCelular es verificarPIN para el PIN del Dueño pedido desde un celular: los fallos se cuentan aparte de la
// caja y aparte de los de entrar (T-AND1-02, ADR 0143). Atiende de a uno, como identificarCelular.
func (s *Servicio) autorizarCelular(ctx context.Context, p pedido) error {
	select {
	case s.turnoCelular <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-s.turnoCelular }()
	if err := ctx.Err(); err != nil {
		return err
	}
	ctx = context.WithoutCancel(ctx)
	clave := claveCuenta{usuario: p.sujetoID, autoriza: true}
	frenado := func() error {
		hasta, err := s.bloqueoEnCelular(ctx, clave, p.phc)
		if err != nil || hasta == nil {
			return err
		}
		return s.rechazoBloqueado(ctx, nil, p, *hasta)
	}
	if err := frenado(); err != nil {
		return err
	}
	if err := ValidarFormatoPIN(p.pin); err != nil {
		return s.rechazarSolo(ctx, p, motivoFormato, ErrFormatoPIN)
	}
	ok, err := s.hash.Verificar(p.pin, p.phc)
	if err != nil {
		return err
	}
	if err := frenado(); err != nil {
		return err
	}
	if !ok {
		err := s.contarFalloCelular(ctx, clave, p)
		if errors.Is(err, ErrPINIncorrecto) { // un fallo al escribir la auditoría sale tal cual
			return pinIncorrectoCelular{max(0, MaxIntentos-int(s.cuentaDeCelular(clave, p.phc).intentos))}
		}
		return err
	}
	s.mc.Lock()
	defer s.mc.Unlock()
	delete(s.cuentas, clave)
	return nil
}

// contarFalloCelular suma un fallo, lo audita (y el bloqueo, si es el quinto) y devuelve ErrPINIncorrecto. Va con el
// turno tomado. Se cuenta antes de escribir: si la auditoría falla, el intento vale igual y el bloqueo dura el mínimo.
func (s *Servicio) contarFalloCelular(ctx context.Context, clave claveCuenta, p pedido) error {
	c := cuentaCelular{phc: p.phc, estadoIntentos: s.cuentaDeCelular(clave, p.phc)}
	c.intentos++
	ahora := s.reloj.Ahora()
	if c.intentos >= MaxIntentos {
		hasta := ahora.Add(DuracionDelBloqueo(0))
		c.hasta = &hasta
	}
	s.guardarCuentaCelular(clave, c)
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		id := p.duenoID
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: p.actorID, DispositivoID: p.dispositivo, Accion: AccionPINRechazado,
			Entidad: entidadAudito, EntidadID: &id,
			Detalle: detalleRechazo{AccionSolicitada: p.accion, Motivo: motivoIncorrecto, SujetoID: p.sujetoAjeno()},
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
		sujeto := p.sujetoID
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: p.actorID, DispositivoID: p.dispositivo, Accion: AccionUsuarioBloqueado,
			Entidad: entidadAudito, EntidadID: &sujeto,
			Detalle: map[string]string{"hasta": db.Fecha(hasta)},
		})
		return err
	})
	if err != nil {
		return err
	}
	s.guardarCuentaCelular(clave, c)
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
	hasta, err := s.bloqueoEnCelular(ctx, claveCuenta{usuario: usuarioID}, phc)
	if err != nil || hasta != nil {
		return 0, err
	}
	return max(0, MaxIntentos-int(s.cuentaDeCelular(claveCuenta{usuario: usuarioID}, phc).intentos)), nil
}
