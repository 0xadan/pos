package servicio

import (
	"context"
	"errors"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
)

// ResultadoReimpresion es la venta cuyo ticket se pidió reimprimir.
type ResultadoReimpresion struct {
	VentaID      int64
	NumeroTicket int64
}

type detalleTicketReimpreso struct {
	VentaID      int64 `json:"venta_id"`
	NumeroTicket int64 `json:"numero_ticket"`
}

// ReimprimirUltimo pide reimprimir el ticket de la última venta Confirmada del
// dispositivo, de cualquier turno (P, RF-47). En una transacción audita
// TICKET_REIMPRESO sin PIN (RN-21) y publica TicketImpresionPedida con
// reimpresion = true y vence_en = ahora + VentanaTicket (la ventana corre desde
// que se pidió, no desde la venta); después del commit despierta al worker.
// No depende de impresion_modo ni toca el ticket en curso.
func (s *Servicio) ReimprimirUltimo(ctx context.Context) (ResultadoReimpresion, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return ResultadoReimpresion{}, err
	}
	if s.outbox == nil {
		return ResultadoReimpresion{}, errors.New("pos: publicador de outbox sin configurar")
	}
	var res ResultadoReimpresion
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		v, err := s.repo.UltimaConfirmada(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrSinTicketReimprimir
		}
		operador, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
		entID := v.ID
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operador,
			AutorizadoPor: nil, // RN-21: la reimpresión se audita sin PIN
			DispositivoID: disp.ID,
			Accion:        AccionTicketReimpreso,
			Entidad:       entidadVenta,
			EntidadID:     &entID,
			Detalle:       detalleTicketReimpreso{VentaID: v.ID, NumeroTicket: v.NumeroTicket},
		}); err != nil {
			return err
		}
		if _, err := s.outbox.Publicar(ctx, tx, EventoTicketImpresionPedida, payloadTicket{
			VentaID:       v.ID,
			NumeroTicket:  v.NumeroTicket,
			DispositivoID: disp.ID,
			Reimpresion:   true,
			VenceEn:       s.ahora().Add(VentanaTicket),
		}); err != nil {
			return err
		}
		res = ResultadoReimpresion{VentaID: v.ID, NumeroTicket: v.NumeroTicket}
		return nil
	})
	if err != nil {
		return ResultadoReimpresion{}, err
	}
	s.outbox.Despertar()
	return res, nil
}
