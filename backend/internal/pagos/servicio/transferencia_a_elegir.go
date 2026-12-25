package servicio

import (
	"context"
	"log/slog"
	"slices"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
)

// AccionTransferenciaElegida: se dijo a qué cobro recibido corresponde un pago (o que a ninguno). Sin PIN, como facturar
// un cobro a mano (RN-21).
const AccionTransferenciaElegida = "TRANSFERENCIA_ELEGIDA"

// TransferenciasAElegir lista los pagos por transferencia cuya factura espera que se elija su cobro (RN-23.3, ADR 0084).
func (s *Servicio) TransferenciasAElegir(ctx context.Context) ([]dominio.TransferenciaAElegir, error) {
	var out []dominio.TransferenciaAElegir
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		out, err = s.repo.TransferenciasAElegir(ctx, q, s.ventanaVinculo)
		return err
	})
	return out, err
}

// ElegirTransferencia vincula el pago con el cobro elegido o, con cobroID nil, dice que no es ninguno. El evento de
// facturación, que esperaba, decide solo en su próxima vuelta: con un cobro ya facturado no emite otra factura.
func (s *Servicio) ElegirTransferencia(ctx context.Context, pagoID int64, cobroID *int64) error {
	disp, operadorID, err := s.contextoAuditoria(ctx)
	if err != nil {
		return err
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		abiertas, err := s.repo.TransferenciasAElegir(ctx, tx, s.ventanaVinculo)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(abiertas, func(t dominio.TransferenciaAElegir) bool { return t.PagoID == pagoID })
		if i < 0 {
			return dominio.ErrTransferenciaResuelta
		}
		t := abiertas[i]
		detalle := map[string]any{"pago_id": pagoID, "monto_centavos": int64(t.Monto), "cuenta_cobro_id": t.CuentaCobroID, "cobro_recibido_id": cobroID}
		if cobroID == nil {
			err = s.repo.MarcarSinCobro(ctx, tx, pagoID, s.reloj.Ahora())
		} else {
			k := slices.IndexFunc(t.Candidatos, func(c dominio.CobroRecibido) bool { return c.ID == *cobroID })
			if k < 0 {
				return dominio.ErrCobroNoCorresponde
			}
			err = s.repo.VincularCobroRecibido(ctx, tx, pagoID, *cobroID, t.Candidatos[k].IDExterno)
		}
		if err != nil {
			return err
		}
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: operadorID, DispositivoID: disp.ID,
			Accion: AccionTransferenciaElegida, Entidad: "pago", EntidadID: &pagoID, Detalle: detalle}); err != nil {
			return err
		}
		return s.resolverSinOpciones(ctx, tx)
	})
}

// resolverSinOpciones suelta los pagos que ya no tienen ningún cobro que los haga esperar: lo tomó otro pago o se marcó «No es venta».
func (s *Servicio) resolverSinOpciones(ctx context.Context, tx db.Ejecutor) error {
	quedan, err := s.repo.TransferenciasAElegir(ctx, tx, s.ventanaVinculo)
	if err != nil {
		return err
	}
	for _, t := range quedan {
		if t.SigueEsperando() {
			continue
		}
		if err := s.repo.MarcarSinCobro(ctx, tx, t.PagoID, s.reloj.Ahora()); err != nil {
			return err
		}
		slog.Info("pagos: el pago ya no tiene otra transferencia para elegir; se factura", "pago_id", t.PagoID)
	}
	return nil
}

// PagoPorElegir dice si la plata de un pago anotado a mano puede ser la de un cobro recibido ya facturado: espera que se
// elija cuál es, o hay uno del mismo monto (ADR 0114). Lo usa fiscal antes de volver a facturar el pago (ADR 0124).
func (s *Servicio) PagoPorElegir(ctx context.Context, q db.Ejecutor, pagoID int64) (bool, error) {
	return s.repo.PagoPorElegir(ctx, q, pagoID, s.ventanaVinculo)
}
