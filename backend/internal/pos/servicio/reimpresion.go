package servicio

import (
	"context"
	"errors"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
)

// ResultadoReimpresion es la venta cuyo ticket se pidió reimprimir.
type ResultadoReimpresion struct {
	VentaID      int64
	NumeroTicket int64
}

type detalleTicketReimpreso struct {
	VentaID       int64 `json:"venta_id"`
	NumeroTicket  int64 `json:"numero_ticket"`
	ComprobanteID int64 `json:"comprobante_id,omitempty"`
}

// ReimprimirUltimo pide reimprimir el ticket de la última venta Confirmada del
// dispositivo, de cualquier turno (P, RF-47). No toca el ticket en curso.
func (s *Servicio) ReimprimirUltimo(ctx context.Context) (ResultadoReimpresion, error) {
	return s.reimprimir(ctx, false, 0, func(tx db.Ejecutor, dispositivoID int64) (*dominio.Venta, error) {
		v, err := s.repo.UltimaConfirmada(ctx, tx, dispositivoID)
		if err == nil && v == nil {
			return nil, dominio.ErrSinTicketReimprimir
		}
		return v, err
	})
}

// ReimprimirVenta pide reimprimir el ticket de cualquier venta que haya sido
// confirmada, aunque después se haya devuelto (Alt+T, RF-47).
func (s *Servicio) ReimprimirVenta(ctx context.Context, ventaID int64) (ResultadoReimpresion, error) {
	return s.reimprimir(ctx, true, 0, s.buscarVentaConsulta(ctx, ventaID))
}

func (s *Servicio) buscarVentaConsulta(ctx context.Context, ventaID int64) func(tx db.Ejecutor, _ int64) (*dominio.Venta, error) {
	return func(tx db.Ejecutor, _ int64) (*dominio.Venta, error) {
		v, err := s.repo.LeerVentaPorID(ctx, tx, ventaID)
		switch {
		case err != nil:
			return nil, err
		case v == nil:
			return nil, dominio.ErrNoExiste
		case !tieneTicket(v.Estado):
			return nil, dominio.ErrVentaNoReimprimible
		}
		return v, nil
	}
}

// ReimprimirComprobante pide imprimir solo la factura del comprobante (botón "Imprimir factura" de Alt+T, RF-55):
// verifica que sea de la venta y tenga CAE, audita TICKET_REIMPRESO sin PIN y publica el ticket solo-factura.
func (s *Servicio) ReimprimirComprobante(ctx context.Context, ventaID, comprobanteID int64) (ResultadoReimpresion, error) {
	if s.comprobantes == nil {
		return ResultadoReimpresion{}, errors.New("pos: puerto de comprobantes sin configurar")
	}
	return s.reimprimir(ctx, true, comprobanteID, s.buscarVentaConsulta(ctx, ventaID))
}

// tieneTicket indica si la venta fue confirmada alguna vez.
func tieneTicket(e dominio.EstadoVenta) bool {
	return e == dominio.VentaConfirmada || e == dominio.VentaDevueltaParcial || e == dominio.VentaAnulada
}

// reimprimir, en una transacción, publica TicketImpresionPedida con vence_en = ahora + VentanaTicket (la ventana corre
// desde que se pidió, no desde la venta) y después del commit despierta al worker. No depende de impresion_modo. El
// primer pedido del ticket de una venta es el original: sin «REIMPRESIÓN», sin auditoría y esperando el CAE si hay una
// facturación en curso. Los siguientes, y «Imprimir factura» (comprobanteID), auditan TICKET_REIMPRESO sin PIN (RN-21).
// Cuál es se decide dentro de la transacción de escritura, que es una sola: dos pedidos a la vez no sacan dos originales.
func (s *Servicio) reimprimir(ctx context.Context, desdeConsulta bool, comprobanteID int64,
	buscar func(tx db.Ejecutor, dispositivoID int64) (*dominio.Venta, error)) (ResultadoReimpresion, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return ResultadoReimpresion{}, err
	}
	if s.outbox == nil {
		return ResultadoReimpresion{}, errors.New("pos: publicador de outbox sin configurar")
	}
	var res ResultadoReimpresion
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		v, err := buscar(tx, disp.ID)
		if err != nil {
			return err
		}
		p := payloadTicket{
			VentaID:       v.ID,
			NumeroTicket:  v.NumeroTicket,
			DispositivoID: disp.ID,
			DesdeConsulta: desdeConsulta,
			ComprobanteID: comprobanteID,
		}
		res = ResultadoReimpresion{VentaID: v.ID, NumeroTicket: v.NumeroTicket}
		if comprobanteID != 0 {
			if err := s.comprobantes.ComprobanteImprimible(ctx, tx, v.ID, comprobanteID); err != nil {
				return err
			}
		} else {
			yaPedido, facturacionID, err := s.repo.PedidosDeImpresion(ctx, tx, v.ID)
			if err != nil {
				return err
			}
			if !yaPedido {
				ahora := s.ahora()
				p.VenceEn = ahora.Add(VentanaTicket)
				p.APedido = true
				if facturacionID != 0 { // como el ticket del cobro: espera un poco el CAE (RN-13)
					hasta := ahora.Add(EsperaCAE)
					p.FacturacionEventoID, p.EsperaCAEHasta = facturacionID, &hasta
				}
				_, err := s.outbox.Publicar(ctx, tx, EventoTicketImpresionPedida, p)
				return err
			}
		}
		p.Reimpresion = true
		duenoID, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
		entID := v.ID
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operador.ID(ctx, duenoID),
			AutorizadoPor: nil, // RN-21: la reimpresión se audita sin PIN
			DispositivoID: disp.ID,
			Accion:        AccionTicketReimpreso,
			Entidad:       entidadVenta,
			EntidadID:     &entID,
			Detalle:       detalleTicketReimpreso{VentaID: v.ID, NumeroTicket: v.NumeroTicket, ComprobanteID: comprobanteID},
		}); err != nil {
			return err
		}
		p.VenceEn = s.ahora().Add(VentanaTicket)
		_, err = s.outbox.Publicar(ctx, tx, EventoTicketImpresionPedida, p)
		return err
	})
	if err != nil {
		return ResultadoReimpresion{}, err
	}
	s.outbox.Despertar()
	return res, nil
}
