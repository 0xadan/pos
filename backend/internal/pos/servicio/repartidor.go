package servicio

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/reloj"
)

// Repartidor es el único manejador de VentaConfirmada (ADR 0018). No tiene
// efectos externos: en Aplicar (la misma transacción que pasa el evento a
// PROCESADO) publica los derivados, primero CajonAperturaPedida (si
// abrir_cajon) y después TicketImpresionPedida (si imprimir), cada uno con
// vence_en = confirmada_en + su ventana. Lo vencido no se publica. Si falla
// publicar, se deshace todo y VentaConfirmada se reintenta: nunca queda un
// derivado sin el otro ni repetido. PC-3 suma acá su evento fiscal.
type Repartidor struct {
	pub   PublicadorOutbox
	reloj reloj.Reloj
	log   *slog.Logger
}

var _ outbox.Manejador = (*Repartidor)(nil)

// NuevoRepartidor arma el repartidor de VentaConfirmada.
func NuevoRepartidor(pub PublicadorOutbox, r reloj.Reloj, log *slog.Logger) *Repartidor {
	if log == nil {
		log = slog.Default()
	}
	return &Repartidor{pub: pub, reloj: r, log: log}
}

// Manejar decide qué derivados publicar (RF-39, RN-13, RNF-08). Un evento
// ilegible o sin confirmada_en (formato de T-PC1-16) termina PROCESADO sin
// derivados: no hay forma de saber si sigue dentro de la ventana.
func (r *Repartidor) Manejar(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
	var p payloadVentaConfirmada
	if err := json.Unmarshal(ev.Payload, &p); err != nil {
		r.log.Warn("VentaConfirmada ilegible: no se abre el cajón ni se imprime", "evento_id", ev.ID, "error", err)
		return outbox.Resultado{}, nil
	}
	var derivados []func(ctx context.Context, tx db.Ejecutor) error
	var facturacionID int64 // id del VentaFacturacionPedida publicado en esta misma transacción (T-PC3-06)
	sinFecha := p.ConfirmadaEn == nil || p.ConfirmadaEn.IsZero()
	if sinFecha {
		r.log.Warn("VentaConfirmada sin confirmada_en: no se abre el cajón ni se imprime",
			"evento_id", ev.ID, "venta_id", p.VentaID)
	}
	var confirmada time.Time
	if !sinFecha {
		confirmada = p.ConfirmadaEn.UTC().Truncate(time.Millisecond) // vence_en en ms, como las demás fechas
	}
	ahora := r.reloj.Ahora().UTC()

	if p.AbrirCajon && !sinFecha {
		vence := confirmada.Add(VentanaCajon)
		if vigente(ahora, vence) {
			derivados = append(derivados, func(ctx context.Context, tx db.Ejecutor) error {
				_, err := r.pub.Publicar(ctx, tx, EventoCajonAperturaPedida, payloadCajon{
					VentaID: p.VentaID, NumeroTicket: p.NumeroTicket, DispositivoID: p.DispositivoID, VenceEn: vence,
				})
				return err
			})
		} else {
			r.log.Warn("cajón vencido: no se abre", "evento_id", ev.ID, "venta_id", p.VentaID, "numero_ticket", p.NumeroTicket)
		}
	}
	// Facturación (T-PC3-04), después del cajón y antes del ticket (T-PC3-06: ARCA lento no retrasa el pulso): sin ventana y solo si el evento trae la política (los eventos viejos no facturan).
	if p.Politica != "" {
		derivados = append(derivados, func(ctx context.Context, tx db.Ejecutor) error {
			id, err := r.pub.Publicar(ctx, tx, EventoVentaFacturacionPedida, payloadFacturacionPedida{
				VentaID: p.VentaID, Politica: p.Politica, FacturarManual: p.FacturarManual, CuitFactura: p.CuitFactura, TopeCentavos: p.TopeCentavos,
			})
			facturacionID = id
			return err
		})
	}
	if p.Imprimir && !sinFecha {
		vence := confirmada.Add(VentanaTicket)
		if vigente(ahora, vence) {
			derivados = append(derivados, func(ctx context.Context, tx db.Ejecutor) error {
				pt := payloadTicket{VentaID: p.VentaID, NumeroTicket: p.NumeroTicket, DispositivoID: p.DispositivoID, VenceEn: vence}
				if facturacionID != 0 { // con política: el ticket espera un poco el CAE (RN-13)
					hasta := confirmada.Add(EsperaCAE)
					pt.FacturacionEventoID, pt.EsperaCAEHasta = facturacionID, &hasta
				}
				_, err := r.pub.Publicar(ctx, tx, EventoTicketImpresionPedida, pt)
				return err
			})
		} else {
			r.log.Warn("ticket vencido: no se imprime", "evento_id", ev.ID, "venta_id", p.VentaID, "numero_ticket", p.NumeroTicket)
		}
	}
	// Cupón del sorteo (fila 50): después del ticket, se imprima o no, y sin vencimiento.
	if p.ImpresionSorteoID != 0 {
		derivados = append(derivados, func(ctx context.Context, tx db.Ejecutor) error {
			_, err := r.pub.Publicar(ctx, tx, EventoCuponSorteoImpresionPedida, payloadCuponSorteo{p.ImpresionSorteoID})
			return err
		})
	}
	if len(derivados) == 0 {
		return outbox.Resultado{}, nil
	}
	return outbox.Resultado{Aplicar: func(ctx context.Context, tx db.Ejecutor) error {
		for _, publicar := range derivados {
			if err := publicar(ctx, tx); err != nil {
				return err
			}
		}
		return nil
	}}, nil
}

// vigente: ahora es anterior a vence (en vence_en ya venció).
func vigente(ahora, vence time.Time) bool {
	return ahora.Before(vence)
}
