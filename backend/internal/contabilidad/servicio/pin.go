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
	if strings.TrimSpace(string(pin)) == "" {
		return 0, dominio.PINRequerido(faltaPIN)
	}
	if s.pin == nil {
		return 0, dominio.ErrFaltaDueno
	}
	aut, err := s.pin.RequierePIN(ctx, usuarios.Solicitud{
		Accion: accion, OperadorID: operadorID, DispositivoID: disp.ID, PIN: pin,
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
