package servicio

import (
	"context"
	"errors"
	"strings"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

// autorizarCobroManual pide el PIN del Dueño cuando un Cajero confirma a mano un
// cobro digital de cuenta (RF-77, RN-21). Devuelve quién autorizó.
func (s *Servicio) autorizarCobroManual(ctx context.Context, operadorID int64, pin registro.Secreto) (int64, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return 0, ErrSinDispositivo
	}
	if strings.TrimSpace(string(pin)) == "" {
		return 0, dominio.PINRequerido("Ingresá el PIN del Dueño para confirmar el cobro a mano.")
	}
	if s.pin == nil {
		return 0, dominio.ErrFaltaDueno
	}
	aut, err := s.pin.RequierePIN(ctx, usuarios.Solicitud{
		Accion: AccionCobroDigitalManual, OperadorID: operadorID, DispositivoID: disp.ID, PIN: pin,
	})
	switch {
	case err == nil:
		return aut.AutorizadoPor, nil
	case usuarios.EsBloqueo(err):
		return 0, err
	case errors.Is(err, usuarios.ErrFormatoPIN):
		return 0, &dominio.Error{Codigo: "pin_formato", Mensaje: usuarios.ErrFormatoPIN.Error()}
	case errors.Is(err, usuarios.ErrPINIncorrecto):
		return 0, &dominio.Error{Codigo: "pin_incorrecto", Mensaje: usuarios.ErrPINIncorrecto.Error()}
	case errors.Is(err, usuarios.ErrSinDueno), errors.Is(err, usuarios.ErrPINSinConfigurar):
		return 0, dominio.ErrFaltaDueno
	}
	return 0, err
}
