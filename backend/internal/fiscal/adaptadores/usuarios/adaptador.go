// Package usuarios adapta shared/usuarios al puerto servicio.VerificadorPIN
// del módulo fiscal (RN-21), con errores tipados de fiscal.
package usuarios

import (
	"context"
	"errors"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/registro"
	sharedusuarios "pos/backend/internal/shared/usuarios"
)

// Adaptador implementa servicio.VerificadorPIN.
type Adaptador struct{ svc *sharedusuarios.Servicio }

var _ servicio.VerificadorPIN = (*Adaptador)(nil)

// Nuevo arma el adaptador.
func Nuevo(svc *sharedusuarios.Servicio) *Adaptador { return &Adaptador{svc: svc} }

// VerificarDueno valida el PIN del Dueño traduciendo los errores al dominio fiscal.
func (a *Adaptador) VerificarDueno(ctx context.Context, accion string, operadorID, dispositivoID int64, pin registro.Secreto) (int64, error) {
	aut, err := a.svc.RequierePIN(ctx, sharedusuarios.Solicitud{
		Accion: accion, OperadorID: operadorID, DispositivoID: dispositivoID, PIN: pin,
	})
	// El PIN incorrecto conserva el texto del módulo; el vacío y el mal formado salen de shared.
	switch {
	case err == nil:
		return aut.AutorizadoPor, nil
	case errors.Is(err, sharedusuarios.ErrPINIncorrecto) && !sharedusuarios.EsBloqueo(err):
		return 0, dominio.ErrPINIncorrecto
	case errors.Is(err, sharedusuarios.ErrSinDueno), errors.Is(err, sharedusuarios.ErrPINSinConfigurar):
		return 0, dominio.ErrFaltaDueno
	}
	if e, ok := sharedusuarios.TraducirErrorPIN(err); ok {
		return 0, &dominio.Error{Codigo: e.Codigo, Mensaje: e.Mensaje}
	}
	return 0, err
}

// DuenoVerificado dice si el Dueño entró con su PIN en este dispositivo (RF-32).
func (a *Adaptador) DuenoVerificado(ctx context.Context) bool { return a.svc.Exento(ctx) }
