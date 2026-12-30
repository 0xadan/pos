// Package usuarios adapta *sharedusuarios.Servicio al puerto
// pos/servicio.VerificadorPIN (RNF-07, RNF-08).
package usuarios

import (
	"context"
	"errors"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	sharedusuarios "pos/backend/internal/shared/usuarios"
)

// Adaptador implementa servicio.VerificadorPIN sobre shared/usuarios.
type Adaptador struct {
	svc *sharedusuarios.Servicio
}

var _ servicio.VerificadorPIN = (*Adaptador)(nil)

// Nuevo arma el adaptador de verificación de PIN para pos.
func Nuevo(svc *sharedusuarios.Servicio) *Adaptador {
	return &Adaptador{svc: svc}
}

// VerificarDueno valida el PIN del Dueño para una acción de RN-21 (fuera de tx)
// traduciendo los errores de usuarios al dominio de pos.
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
			return 0, sharedusuarios.ConIntentos(dominio.ErrPINIncorrecto, err)
		case errors.Is(err, sharedusuarios.ErrSinDueno), errors.Is(err, sharedusuarios.ErrPINSinConfigurar):
			return 0, dominio.ErrFaltaDueno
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

var permisos = map[servicio.PermisoCajero]sharedusuarios.Permiso{
	servicio.PermisoDescuentos:   sharedusuarios.PermisoDescuentos,
	servicio.PermisoAbrirCajon:   sharedusuarios.PermisoAbrirCajon,
	servicio.PermisoDevoluciones: sharedusuarios.PermisoDevoluciones,
}

// CajeroPuede dice si quien opera es un Cajero con ese permiso (RN-21).
func (a *Adaptador) CajeroPuede(ctx context.Context, q db.Ejecutor, p servicio.PermisoCajero) (bool, error) {
	return a.svc.CajeroPuede(ctx, q, permisos[p])
}
