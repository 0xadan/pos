package servicio

import (
	"context"
	"slices"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
)

// PlazoRecuperar es hasta cuándo se puede deshacer el descarte de un ticket en espera.
const PlazoRecuperar = 10 * time.Minute

var errNoSeRecupera = &dominio.Error{Codigo: dominio.CodigoTransicionInvalida, Mensaje: "Ese ticket ya no se puede recuperar."}

type detalleTicketRecuperado struct {
	VentaID            int64 `json:"venta_id"`
	VentaNuevaID       int64 `json:"venta_nueva_id"`
	NumeroTicket       int64 `json:"numero_ticket"`
	NumeroTicketNuevo  int64 `json:"numero_ticket_nuevo"`
	TotalFinalCentavos int64 `json:"total_final_centavos"`
}

// ResultadoRecupero es el ticket que volvió a la espera y cuántos hay.
type ResultadoRecupero struct {
	Venta    dominio.Venta
	EnEspera int
}

// RecuperarTicketDescartado deshace «Descartar» de un ticket en espera (RF-02, ADR 0106). La venta descartada
// queda como está (Cancelada es final y la venta es de solo agregado): se crea un ticket nuevo en espera con
// sus renglones y la auditoría liga los dos. Solo del mismo dispositivo y turno, dentro de PlazoRecuperar.
// Repetirlo devuelve el mismo ticket nuevo mientras siga en espera.
func (s *Servicio) RecuperarTicketDescartado(ctx context.Context, ventaID int64) (ResultadoRecupero, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return ResultadoRecupero{}, err
	}
	var out ResultadoRecupero
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		turnoID, err := s.turno.ExigirTurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		vieja, err := s.repo.LeerPorID(ctx, tx, disp.ID, ventaID)
		if err != nil {
			return err
		}
		if vieja == nil {
			return dominio.ErrNoExiste
		}
		cuando, descartada, err := s.repo.UltimoDescarte(ctx, tx, ventaID)
		if err != nil {
			return err
		}
		if !descartada || vieja.Estado != dominio.VentaCancelada || vieja.TurnoID != turnoID {
			return errNoSeRecupera
		}
		var nueva *dominio.Venta
		id, ya, err := s.repo.VentaRecuperada(ctx, tx, ventaID)
		if err != nil {
			return err
		}
		if ya {
			if nueva, err = s.repo.LeerPorID(ctx, tx, disp.ID, id); err != nil {
				return err
			}
			if nueva == nil || nueva.Estado != dominio.VentaPausada {
				return errNoSeRecupera
			}
		} else {
			if s.ahora().Sub(cuando) > PlazoRecuperar {
				return errNoSeRecupera
			}
			if nueva, err = s.copiarEnEsperaTx(ctx, tx, *vieja); err != nil {
				return err
			}
			entID := vieja.ID
			if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
				UsuarioID: operador.ID(ctx, vieja.UsuarioID), DispositivoID: disp.ID,
				Accion: AccionTicketRecuperado, Entidad: entidadVenta, EntidadID: &entID,
				Detalle: detalleTicketRecuperado{VentaID: vieja.ID, VentaNuevaID: nueva.ID, NumeroTicket: vieja.NumeroTicket,
					NumeroTicketNuevo: nueva.NumeroTicket, TotalFinalCentavos: int64(nueva.TotalFinalCentavos)},
			}); err != nil {
				return err
			}
		}
		if err := s.hidratarCliente(ctx, tx, nueva); err != nil {
			return err
		}
		n, err := s.repo.ContarPausadas(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		out = ResultadoRecupero{Venta: *nueva, EnEspera: n}
		return nil
	})
	if err != nil {
		return ResultadoRecupero{}, err
	}
	return out, nil
}

// copiarEnEsperaTx crea un ticket Pausada con los renglones activos, el cliente, la marca de factura, la nota
// y la seña de vieja. El receptor y el tope no se copian: se validan de nuevo al cobrar.
func (s *Servicio) copiarEnEsperaTx(ctx context.Context, tx db.Ejecutor, vieja dominio.Venta) (*dominio.Venta, error) {
	numero, err := s.repo.SiguienteNumeroTicket(ctx, tx)
	if err != nil {
		return nil, err
	}
	ahora := s.ahora()
	nueva := vieja
	nueva.ID, nueva.NumeroTicket, nueva.Estado, nueva.MotivoCancelacion = 0, numero, dominio.VentaPausada, nil
	nueva.FechaHora, nueva.CreatedAt = ahora, ahora
	id, err := s.repo.InsertarVenta(ctx, tx, nueva)
	if err != nil {
		return nil, err
	}
	nuevos := make(map[int64]int64, len(vieja.Items)) // ítem viejo → nuevo, para los ajustes
	// La venta descartada se lee sin los descuentos en pausa ni los de monto anulados: se copian igual (decisiones 35 y
	// 36).
	pausados, err := s.repo.DescuentosEnPausa(ctx, tx, vieja.ID)
	if err != nil {
		return nil, err
	}
	anulados, err := s.repo.AjustesMontoAnulados(ctx, tx, vieja.ID)
	if err != nil {
		return nil, err
	}
	for _, it := range slices.Concat(vieja.Items, pausados, anulados) {
		viejoID := it.ID
		it.ID, it.VentaID = 0, id
		if it.ItemAjustadoID != nil {
			n, ok := nuevos[*it.ItemAjustadoID]
			if !ok {
				continue // ajuste de un renglón quitado
			}
			it.ItemAjustadoID = &n
		}
		if nuevos[viejoID], err = s.repo.InsertarItem(ctx, tx, it); err != nil {
			return nil, err
		}
	}
	return s.repo.LeerPorID(ctx, tx, vieja.DispositivoID, id)
}
