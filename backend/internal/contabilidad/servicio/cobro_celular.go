package servicio

import (
	"context"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/sesion"
)

// El cobro de una deuda desde un celular (T-AND1-02, RF-21, RF-23): no imprime solo ni abre el cajón, la espera de
// otro equipo no se toca, y tras un corte cada celular consulta lo que mandó.

// celularDe es el celular que hace el pedido; false si no viene de uno.
func celularDe(ctx context.Context) (int64, bool) {
	d, ok := sesion.DispositivoDe(ctx)
	return d.ID, ok && d.Tipo == sesion.TipoPWA
}

// deOtroEquipo dice si quien pide es un celular y el cobro lo inició otro (nil: la PC). La PC puede con todos.
func deOtroEquipo(ctx context.Context, inicio *int64) bool {
	id, celular := celularDe(ctx)
	return celular && (inicio == nil || *inicio != id)
}

// sinEsperaAjena impide que un celular anote un cobro que le cancelaría a otro equipo su espera de transferencia.
func (s *Servicio) sinEsperaAjena(ctx context.Context, q db.Ejecutor, clienteID int64) error {
	e, hay, err := s.repo.UltimaEspera(ctx, q, clienteID)
	if err == nil && hay && e.Estado == dominio.EsperaAbierta && deOtroEquipo(ctx, e.DispositivoID) &&
		(e.Buscando(s.reloj.Ahora()) || len(e.Candidatas) > 0) {
		err = dominio.ErrCobroDeOtroEquipo
	}
	return err
}

// sinPagoSinAnotar no deja que un celular cobre una deuda con un pago de Mercado Pago de ese cliente llegado tarde y sin
// resolver: puede ser la misma plata, y solo la PC lo muestra (RN-03).
func (s *Servicio) sinPagoSinAnotar(ctx context.Context, q db.Ejecutor, clienteID int64) error {
	if _, celular := celularDe(ctx); !celular {
		return nil
	}
	conAviso, err := s.repo.IntentosCCConAviso(ctx, q)
	if err != nil {
		return err
	}
	for _, i := range conAviso {
		if i.ClienteID == clienteID && i.Tardio == dominio.TardioPendiente {
			return dominio.ErrPagoSinAnotar
		}
	}
	return nil
}

// PagoDeCuentaPorClave busca el pago que salió de un pedido de este celular, sea en efectivo, a mano, por QR o por
// transferencia. false si no hay ninguno; no escribe nada.
func (s *Servicio) PagoDeCuentaPorClave(ctx context.Context, clave string) (out dominio.ResultadoCobroCC, hay bool, err error) {
	celular, ok := celularDe(ctx)
	if !ok || dominio.ValidarClaveSolicitud(&clave) != nil {
		return out, false, nil
	}
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		r, ok, err := s.repo.CobroCCPorClave(ctx, q, clave)
		if err != nil {
			return err
		}
		if !ok {
			// El pago de un QR que ya estaba anotado a mano lleva la clave de esa anotación.
			i, existe, err := s.repo.IntentoCCPorClave(ctx, q, clave)
			if err != nil || !existe || i.PagoID == nil {
				return err
			}
			if r, ok, err = s.repo.CobroCCPorPago(ctx, q, *i.PagoID); err != nil || !ok || r.Movimiento.ClienteID != i.ClienteID {
				return err
			}
		}
		de, err := s.repo.DispositivoDeCobroCC(ctx, q, r.Pago.ID, clave)
		if err != nil || de != celular {
			return err
		}
		out, hay = r, true
		return nil
	})
	return out, hay, err
}
