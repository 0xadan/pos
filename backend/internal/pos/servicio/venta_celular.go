package servicio

import (
	"context"
	"errors"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/sesion"
)

// Lo propio de vender desde un celular (T-AND1-02, tanda 4; RF-23).

var errVentaDeOtro = &dominio.Error{Codigo: "venta_no_encontrada", Mensaje: "No encontramos esa venta."}

// exigirSoloTotal es la regla de los cobros del celular: un medio, por el total y sin tarjeta.
func exigirSoloTotal(v *dominio.Venta, tramos []dominio.TramoCobro) error {
	for _, t := range tramos {
		if t.Medio == dominio.MedioTarjeta {
			return dominio.ErrTarjetaEnLaCaja
		}
	}
	if len(tramos) != 1 || tramos[0].MontoCentavos != v.TotalFinalCentavos {
		return dominio.ErrUnSoloMedio
	}
	return nil
}

// EstadoVentaCelular es cómo quedó una venta, para que el celular sepa qué pasó tras un corte.
type EstadoVentaCelular struct {
	VentaID        int64
	NumeroTicket   int64
	Estado         dominio.EstadoVenta
	TotalCentavos  dinero.Centavos
	VueltoCentavos dinero.Centavos
	Medio          string // vacío mientras no haya ni pago ni cobro esperando
}

// ventaDelCelular lee una venta solo si la hizo el celular que pregunta.
func (s *Servicio) ventaDelCelular(ctx context.Context, q db.Ejecutor, ventaID int64) (*VentaTicket, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.repo.VentaParaTicket(ctx, q, ventaID)
	if err != nil {
		return nil, err
	}
	if v == nil || disp.Tipo != sesion.TipoPWA || v.Venta.DispositivoID != disp.ID {
		return nil, errVentaDeOtro
	}
	return v, nil
}

// EstadoVentaCelular responde solo por las ventas de ese celular. No llama a Mercado Pago.
func (s *Servicio) EstadoVentaCelular(ctx context.Context, ventaID int64) (EstadoVentaCelular, error) {
	var out EstadoVentaCelular
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		v, err := s.ventaDelCelular(ctx, q, ventaID)
		if err != nil {
			return err
		}
		out = EstadoVentaCelular{VentaID: v.Venta.ID, NumeroTicket: v.Venta.NumeroTicket, Estado: v.Venta.Estado,
			TotalCentavos: v.Venta.TotalFinalCentavos}
		for _, p := range v.Pagos {
			if out.Medio == "" {
				out.Medio = string(p.Medio)
			}
			out.VueltoCentavos += p.VueltoCentavos
		}
		if v.Venta.Estado == dominio.VentaEsperandoPago && s.qr != nil {
			i, ok, err := s.qr.UltimoIntento(ctx, q, ventaID)
			if err != nil {
				return err
			}
			if ok {
				out.Medio = string(medioDe(i))
			}
		}
		return nil
	})
	return out, err
}

// ImprimirVentaCelular pide el ticket de una venta de ese celular. El primer pedido es el ticket original y los
// siguientes, reimpresiones. Cuál es se decide dentro de la transacción de escritura, que es una sola: dos pedidos a la
// vez no sacan dos originales.
func (s *Servicio) ImprimirVentaCelular(ctx context.Context, ventaID int64) (ResultadoReimpresion, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return ResultadoReimpresion{}, err
	}
	if s.outbox == nil {
		return ResultadoReimpresion{}, errors.New("pos: publicador de outbox sin configurar")
	}
	var res ResultadoReimpresion
	var yaPedido bool
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		v, err := s.ventaDelCelular(ctx, tx, ventaID)
		if err != nil {
			return err
		}
		if !tieneTicket(v.Venta.Estado) {
			return dominio.ErrVentaNoReimprimible
		}
		var facturacionID int64
		if yaPedido, facturacionID, err = s.repo.PedidosDeImpresion(ctx, tx, ventaID); err != nil || yaPedido {
			return err
		}
		ahora := s.ahora()
		p := payloadTicket{VentaID: v.Venta.ID, NumeroTicket: v.Venta.NumeroTicket, DispositivoID: disp.ID,
			VenceEn: ahora.Add(VentanaTicket)}
		if facturacionID != 0 { // como el ticket original: espera un poco el CAE (RN-13)
			hasta := ahora.Add(EsperaCAE)
			p.FacturacionEventoID, p.EsperaCAEHasta = facturacionID, &hasta
		}
		if _, err := s.outbox.Publicar(ctx, tx, EventoTicketImpresionPedida, p); err != nil {
			return err
		}
		res = ResultadoReimpresion{VentaID: v.Venta.ID, NumeroTicket: v.Venta.NumeroTicket}
		return nil
	})
	if err != nil {
		return ResultadoReimpresion{}, err
	}
	if yaPedido {
		return s.ReimprimirVenta(ctx, ventaID) // audita TICKET_REIMPRESO y sale con «REIMPRESIÓN»
	}
	s.outbox.Despertar()
	return res, nil
}

// OpcionesCelular es lo que un celular necesita saber de la caja para vender, también sin conexión (RF-95).
type OpcionesCelular struct {
	TurnoAbierto, Fiado, ControlarLotes, AgruparEscaneos bool
	// Balanza es el formato de las etiquetas de la balanza; nil: no se leen.
	Balanza *dominio.FormatoBalanza
}

// CajaCelular dice si hay turno abierto y cómo se vende.
func (s *Servicio) CajaCelular(ctx context.Context) (OpcionesCelular, error) {
	out := OpcionesCelular{Fiado: s.fiadoEnabled(), AgruparEscaneos: s.agruparEscaneos(), Balanza: s.formatoDeBalanza(),
		ControlarLotes: s.controlarLotes == nil || s.controlarLotes()}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		_, err := s.turno.ExigirTurnoAbierto(ctx, q)
		return err
	})
	switch {
	case err == nil:
		out.TurnoAbierto = true
	case errors.Is(err, dominio.ErrSinTurno):
		err = nil
	}
	return out, err
}
