package servicio

import (
	"context"
	"encoding/json"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Facturas atrasadas de un CUIT (RF-09, ADR 0040): lo cobrado mientras le faltaba el punto de venta o un certificado
// vigente sale solo apenas se lo carga. Por eso esa carga avisa cuántas son y por cuánta plata, y espera la confirmación
// del Dueño: si alguien practicó con ventas inventadas, serían facturas reales.

// FacturaAtrasada es una factura que saldría sola. VentaID y PagoID son 0 si no los tiene (un cobro recibido, sin ambos).
type FacturaAtrasada struct {
	VentaID, PagoID int64
	Cobrado         time.Time
	MontoCentavos   dinero.Centavos
}

// AtrasadasSinConfirmar es el error de guardar el punto de venta o el certificado sin haber confirmado lo que va a salir.
type AtrasadasSinConfirmar struct{ Facturas []FacturaAtrasada }

func (e *AtrasadasSinConfirmar) Error() string { return dominio.ErrFacturasAtrasadas.Error() }

// Unwrap hace que errors.Is(err, dominio.ErrFacturasAtrasadas) valga.
func (e *AtrasadasSinConfirmar) Unwrap() error { return dominio.ErrFacturasAtrasadas }

// Total es la plata de todas.
func (e *AtrasadasSinConfirmar) Total() dinero.Centavos { return totalAtrasadas(e.Facturas) }

func totalAtrasadas(fs []FacturaAtrasada) dinero.Centavos {
	var t dinero.Centavos
	for _, f := range fs {
		t += f.MontoCentavos
	}
	return t
}

// confirmarAtrasadas corre en la transacción que guarda: sin confirmar y con facturas en espera, no se guarda nada.
// Confirmadas, suma cuántas y cuánto al detalle de la auditoría.
func (s *Servicio) confirmarAtrasadas(ctx context.Context, tx db.Ejecutor, cuit string, confirmadas bool, detalle map[string]any) error {
	fs, err := s.facturasAtrasadas(ctx, tx, cuit)
	if err != nil || len(fs) == 0 {
		return err
	}
	if !confirmadas {
		return &AtrasadasSinConfirmar{Facturas: fs}
	}
	detalle["facturas_atrasadas"], detalle["facturas_atrasadas_centavos"] = len(fs), int64(totalAtrasadas(fs))
	return nil
}

// facturasAtrasadas junta los pedidos de factura abiertos que le tocan al CUIT, con el mismo plan del manejador, y sus
// facturas ya creadas que esperan salir a ARCA. No cuenta lo detenido al restaurar ni lo que falló y no se reintenta.
func (s *Servicio) facturasAtrasadas(ctx context.Context, q db.Ejecutor, cuit string) ([]FacturaAtrasada, error) {
	var out []FacturaAtrasada
	if s.fact != nil {
		evs, err := s.repo.PedidosFacturaAbiertos(ctx, q)
		if err != nil {
			return nil, err
		}
		for _, ev := range evs {
			pl := s.planDelPedido(ctx, q, ev)
			for _, c := range pl.crear {
				pl.esperanPV = append(pl.esperanPV, c.ComprobanteAPedir)
			}
			for _, c := range pl.esperanPV {
				if c.CUIT == cuit {
					out = append(out, FacturaAtrasada{VentaID: c.VentaID, PagoID: c.PagoID, Cobrado: ev.Creado, MontoCentavos: c.MontoCentavos})
				}
			}
		}
	}
	creadas, err := s.repo.FacturasPorSalir(ctx, q, cuit)
	return append(out, creadas...), err
}

// planDelPedido es planDelEvento para los pedidos que el worker todavía va a procesar: una venta sin política no factura.
func (s *Servicio) planDelPedido(ctx context.Context, q db.Ejecutor, ev FilaEvento) plan {
	var p pedidoFactura
	if json.Unmarshal([]byte(ev.Payload), &p) != nil {
		return plan{} // el manejador lo cierra sin facturar
	}
	if ev.Evento == EventoVentaFacturacionPedida {
		var v pedidoVentaFacturacion
		if json.Unmarshal([]byte(ev.Payload), &v) != nil || v.Politica == "" {
			return plan{}
		}
	}
	return s.planDelEvento(ctx, q, ev.Evento, p)
}
