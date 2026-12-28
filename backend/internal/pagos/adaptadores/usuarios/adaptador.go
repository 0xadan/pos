// Package usuarios adapta *sharedusuarios.Servicio al puerto
// pagos/servicio.VerificadorPIN (RN-21, RNF-08).
package usuarios

import (
	"context"
	"errors"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/registro"
	sharedusuarios "pos/backend/internal/shared/usuarios"
)

// Adaptador implementa servicio.VerificadorPIN sobre shared/usuarios.
type Adaptador struct {
	svc *sharedusuarios.Servicio
}

var _ servicio.VerificadorPIN = (*Adaptador)(nil)

// Nuevo arma el adaptador de verificación de PIN para pagos.
func Nuevo(svc *sharedusuarios.Servicio) *Adaptador {
	return &Adaptador{svc: svc}
}

// VerificarDueno valida el PIN del Dueño fuera de la transacción traduciendo
// los errores de usuarios al dominio de pagos.
func (a *Adaptador) VerificarDueno(ctx context.Context, accion string, operadorID, dispositivoID int64, pin registro.Secreto) (int64, error) {
	aut, err := a.svc.RequierePIN(ctx, sharedusuarios.Solicitud{
		Accion:        accion,
		OperadorID:    operadorID,
		DispositivoID: dispositivoID,
		PIN:           pin,
	})
	if err != nil {
		// El PIN incorrecto conserva el texto del módulo; el vacío y el mal formado salen de shared.
		switch {
		case errors.Is(err, sharedusuarios.ErrPINIncorrecto) && !sharedusuarios.EsBloqueo(err):
			return 0, &dominio.Error{Codigo: dominio.CodigoPINIncorrecto, Mensaje: "El PIN del Dueño no coincide."}
		case errors.Is(err, sharedusuarios.ErrSinDueno), errors.Is(err, sharedusuarios.ErrPINSinConfigurar):
			return 0, &dominio.Error{Codigo: dominio.CodigoFaltaDueno, Mensaje: "Falta configurar el PIN del Dueño."}
		}
		if e, ok := sharedusuarios.TraducirErrorPIN(err); ok {
			return 0, &dominio.Error{Codigo: e.Codigo, Mensaje: e.Mensaje}
		}
		return 0, err
	}
	return aut.AutorizadoPor, nil
}

// DuenoVerificado dice si el Dueño entró con su PIN en este dispositivo (RF-32).
func (a *Adaptador) DuenoVerificado(ctx context.Context) bool { return a.svc.Exento(ctx) }
