// Package usuarios adapta *sharedusuarios.Servicio al puerto
// catalogo/servicio.AutorizadorPIN (RNF-07).
package usuarios

import (
	"context"
	"errors"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/registro"
	sharedusuarios "pos/backend/internal/shared/usuarios"
)

type adaptador struct{ svc *sharedusuarios.Servicio }

// Nuevo arma el adaptador de verificación de PIN del catálogo.
func Nuevo(s *sharedusuarios.Servicio) servicio.AutorizadorPIN { return adaptador{s} }

// VerificarDueno valida el PIN fuera de toda transacción (RN-21).
func (a adaptador) VerificarDueno(ctx context.Context, accion string, operadorID, dispositivoID int64, pin registro.Secreto) (int64, error) {
	aut, err := a.svc.RequierePIN(ctx, sharedusuarios.Solicitud{
		Accion: accion, OperadorID: operadorID, DispositivoID: dispositivoID, PIN: pin,
	})
	switch {
	case errors.Is(err, sharedusuarios.ErrFormatoPIN):
		return 0, dominio.ErrPINFormato
	case errors.Is(err, sharedusuarios.ErrPINIncorrecto) && !sharedusuarios.EsBloqueo(err):
		return 0, dominio.ErrPINIncorrecto
	case errors.Is(err, sharedusuarios.ErrSinDueno), errors.Is(err, sharedusuarios.ErrPINSinConfigurar):
		return 0, dominio.ErrFaltaDueno
	case err != nil:
		return 0, err
	}
	return aut.AutorizadoPor, nil
}
