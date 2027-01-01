package usuarios

import (
	"context"

	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/registro"
	sharedusuarios "pos/backend/internal/shared/usuarios"
)

var _ servicio.PINSorteos = (*Adaptador)(nil)

// VerificarSorteo valida el PIN del Dueño sin dejarlo verificado (SoloEstaAccion): en el sorteo cada PIN autoriza solo
// su acción, y el Dueño ya verificado no lo repite salvo con siempre=true (elegir el ganador, fila 66).
func (a *Adaptador) VerificarSorteo(ctx context.Context, accion string, operadorID, dispositivoID int64, pin registro.Secreto, siempre bool) (int64, error) {
	return a.verificar(ctx, sharedusuarios.Solicitud{Accion: accion, OperadorID: operadorID, DispositivoID: dispositivoID,
		PIN: pin, SiemprePIN: siempre, SoloEstaAccion: true})
}
