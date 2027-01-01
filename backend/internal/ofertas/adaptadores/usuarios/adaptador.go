// Package usuarios adapta *sharedusuarios.Servicio al puerto servicio.AutorizadorPIN
// (RN-21, RNF-08).
package usuarios

import (
	"context"
	"errors"
	"fmt"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/registro"
	sharedusuarios "pos/backend/internal/shared/usuarios"
)

// Adaptador implementa servicio.AutorizadorPIN sobre shared/usuarios.
type Adaptador struct{ svc *sharedusuarios.Servicio }

var _ servicio.AutorizadorPIN = (*Adaptador)(nil)

// Nuevo arma el adaptador.
func Nuevo(svc *sharedusuarios.Servicio) *Adaptador { return &Adaptador{svc: svc} }

// DuenoVerificado dice si el Dueño ya puso su PIN en esta pantalla.
func (a *Adaptador) DuenoVerificado(ctx context.Context) bool { return a.svc.Exento(ctx) }

// VerificarDueno valida el PIN del Dueño fuera de toda transacción. Con el Dueño
// ya verificado va vacío (propuesta 0142). Un bloqueo por intentos se devuelve sin traducir para que llegue al manejador.
func (a *Adaptador) VerificarDueno(ctx context.Context, accion string, operadorID, dispositivoID int64, pin registro.Secreto) (int64, error) {
	return a.verificar(ctx, sharedusuarios.Solicitud{
		Accion: accion, OperadorID: operadorID, DispositivoID: dispositivoID, PIN: pin,
	})
}

// verificar pide la autorización y traduce los errores a los del módulo.
func (a *Adaptador) verificar(ctx context.Context, sol sharedusuarios.Solicitud) (int64, error) {
	aut, err := a.svc.RequierePIN(ctx, sol)
	if err != nil {
		// El PIN incorrecto conserva el texto del módulo; el vacío y el mal formado salen de shared (y el mal formado
		// queda auditado, como en los demás).
		switch {
		case errors.Is(err, sharedusuarios.ErrPINIncorrecto) && !sharedusuarios.EsBloqueo(err):
			// Lleva también el error de shared: la ruta del sorteo lo usa para decir cuántos intentos quedan.
			return 0, fmt.Errorf("%w: %w", dominio.NuevoError(dominio.CodigoPINIncorrecto, "PIN incorrecto."),
				sharedusuarios.ErrPINIncorrecto)
		case errors.Is(err, sharedusuarios.ErrSinDueno), errors.Is(err, sharedusuarios.ErrPINSinConfigurar):
			return 0, dominio.NuevoError(dominio.CodigoFaltaDueno, "Falta configurar el PIN del Dueño.")
		}
		if e, ok := sharedusuarios.TraducirErrorPIN(err); ok {
			return 0, dominio.NuevoError(e.Codigo, e.Mensaje)
		}
		return 0, err
	}
	return aut.AutorizadoPor, nil
}
