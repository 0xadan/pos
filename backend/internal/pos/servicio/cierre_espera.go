package servicio

import (
	"context"
	"fmt"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
)

// motivoCierreDeCaja es el motivo propio de los tickets en espera que cancela el Cierre Z. No se puede
// elegir al descartar a mano.
const motivoCierreDeCaja = "Cierre de caja"

// CancelarEsperaPorCierre cancela, dentro de la transacción del Cierre Z, los tickets en espera de todos
// los dispositivos (RF-02, RF-20) y audita cada uno como TICKET_CANCELADO. Un ticket con plata cobrada
// sin cerrar no se toca: sigue en espera. usuarioID es quien cierra. Devuelve cuántos canceló.
func (s *Servicio) CancelarEsperaPorCierre(ctx context.Context, tx db.Ejecutor, usuarioID int64) (int, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return 0, err
	}
	claves, err := s.repo.ListarClavesPausadas(ctx, tx)
	if err != nil {
		return 0, err
	}
	canceladas := 0
	for _, c := range claves {
		v, err := s.repo.LeerPorID(ctx, tx, c.DispositivoID, c.VentaID)
		if err != nil {
			return 0, err
		}
		if v == nil {
			return 0, fmt.Errorf("pos: la venta en espera %d no está", c.VentaID)
		}
		intentos, err := s.intentosDe(ctx, tx, v.ID)
		if err != nil {
			return 0, err
		}
		if _, _, ok := pagoSinCerrar(intentos); ok || hayAbierto(intentos) || hayAprobado(intentos) {
			continue
		}
		if err := v.Descartar(motivoCierreDeCaja, s.ahora()); err != nil {
			return 0, err
		}
		if err := s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaPausada); err != nil {
			return 0, err
		}
		entID := v.ID
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: operador.ID(ctx, usuarioID), DispositivoID: disp.ID, Accion: AccionTicketCancelado,
			Entidad: entidadVenta, EntidadID: &entID,
			Detalle: detalleTicketCancelado{
				VentaID: v.ID, NumeroTicket: v.NumeroTicket, Motivo: motivoCierreDeCaja,
				TotalFinalCentavos: v.TotalFinalCentavos, EnEspera: true,
			},
		}); err != nil {
			return 0, err
		}
		canceladas++
	}
	return canceladas, nil
}
