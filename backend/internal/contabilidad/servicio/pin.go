package servicio

import (
	"context"
	"errors"
	"strings"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

// autorizarCobroManual pide el PIN del Dueño cuando un Cajero confirma a mano un
// cobro digital de cuenta (RF-77, RN-21). Devuelve quién autorizó.
func (s *Servicio) autorizarCobroManual(ctx context.Context, operadorID int64, pin registro.Secreto) (int64, error) {
	return s.autorizarConPIN(ctx, AccionCobroDigitalManual, "Ingresá el PIN del Dueño para confirmar el cobro a mano.", operadorID, pin)
}

// autorizarLimiteFiado pide el PIN del Dueño cuando un Cajero fija o cambia el límite de fiado (RN-21).
func (s *Servicio) autorizarLimiteFiado(ctx context.Context, operadorID int64, pin registro.Secreto) (int64, error) {
	return s.autorizarConPIN(ctx, AccionLimiteFiadoCambiado, "Ingresá el PIN del Dueño para cambiar el límite de fiado.", operadorID, pin)
}

func (s *Servicio) autorizarConPIN(ctx context.Context, accion, faltaPIN string, operadorID int64, pin registro.Secreto) (int64, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return 0, ErrSinDispositivo
	}
	if strings.TrimSpace(string(pin)) == "" && !s.duenoVerificado(ctx) {
		return 0, dominio.PINRequerido(faltaPIN)
	}
	if s.pin == nil {
		return 0, dominio.ErrFaltaDueno
	}
	aut, err := s.pin.RequierePIN(ctx, usuarios.Solicitud{
		Accion: accion, OperadorID: operadorID, DispositivoID: disp.ID, PIN: pin,
	})
	if err == nil {
		return aut.AutorizadoPor, nil
	}
	if e, ok := usuarios.TraducirErrorPIN(err); ok {
		return 0, usuarios.ConIntentos(&dominio.Error{Codigo: e.Codigo, Mensaje: e.Mensaje}, err)
	}
	switch {
	case usuarios.EsBloqueo(err):
		return 0, err
	case errors.Is(err, usuarios.ErrSinDueno), errors.Is(err, usuarios.ErrPINSinConfigurar):
		return 0, dominio.ErrFaltaDueno
	}
	return 0, err
}

// VerEfectivoEnCajon da el efectivo que debería haber ahora en el cajón solo al Dueño (RF-20, T-NUE-21):
// verificado, o con su PIN si la pantalla es de un Cajero. Queda auditado, porque el arqueo es ciego.
func (s *Servicio) VerEfectivoEnCajon(ctx context.Context, pin registro.Secreto) (dominio.EfectivoEsperadoTurno, error) {
	var nada dominio.EfectivoEsperadoTurno
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return nada, ErrSinDispositivo
	}
	exento := s.duenoVerificado(ctx)
	operadorID, err := s.repo.DuenoConPIN(ctx, s.base.Lector())
	if err != nil {
		return nada, err
	}
	operadorID = operador.ID(ctx, operadorID)
	autorizo := operadorID
	if !exento {
		if autorizo, err = s.autorizarConPIN(ctx, AccionEfectivoEsperadoVisto,
			"Ingresá el PIN del Dueño para ver el efectivo del cajón.", operadorID, pin); err != nil {
			return nada, err
		}
	}
	var out dominio.EfectivoEsperadoTurno
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		turnoID, err := s.ExigirTurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		if out, err = s.repo.EfectivoEsperadoTurno(ctx, tx, turnoID); err != nil {
			return err
		}
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: operadorID, DispositivoID: disp.ID, Accion: AccionEfectivoEsperadoVisto,
			Entidad: entidadTurno, EntidadID: &turnoID, AutorizadoPor: &autorizo,
		})
		return err
	})
	if err != nil {
		return nada, err
	}
	return out, nil
}
