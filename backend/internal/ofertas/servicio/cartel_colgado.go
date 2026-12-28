package servicio

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/reloj"
)

// RepositorioCartelColgado guarda de qué ofertas hay un cartel impreso (tabla oferta_cartel, ADR 0119).
type RepositorioCartelColgado interface {
	// AnotarCartelImpreso anota la última impresión y borra la marca de sacado.
	AnotarCartelImpreso(ctx context.Context, q db.Ejecutor, ofertaID int64, ahora time.Time) error
	// CartelesSinSacar devuelve las ofertas con cartel impreso y sin marcar, terminadas o no.
	CartelesSinSacar(ctx context.Context, q db.Ejecutor) ([]dominio.CartelColgado, error)
	TieneCartelSinSacar(ctx context.Context, q db.Ejecutor, ofertaID int64) (bool, error)
	MarcarCartelSacado(ctx context.Context, q db.Ejecutor, ofertaID, usuarioID int64, ahora time.Time) error
}

// anotarImpresos anota que esas ofertas tienen un cartel (nil = la «Lista de ofertas», que no se anota). El papel ya salió:
// si falla, queda en el registro y nada más; tampoco se pierde porque la pantalla haya cortado el pedido.
func (s *Servicio) anotarImpresos(ctx context.Context, ofertas ...*int64) {
	if s.cola.repo == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		for _, id := range ofertas {
			if id == nil {
				continue
			}
			if err := s.cola.repo.AnotarCartelImpreso(ctx, tx, *id, s.ahora()); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		slog.Error("carteles: no se pudo anotar el cartel impreso", "error", err)
	}
}

// CartelesColgados son los avisos «Sacá el cartel de…»: ofertas terminadas, por fecha o a mano, con un cartel impreso que
// no se marcó como sacado. La que terminó primero va arriba. Solo lectura.
func (s *Servicio) CartelesColgados(ctx context.Context) ([]dominio.AvisoCartel, error) {
	if s.cola.repo == nil {
		return nil, errSinCola
	}
	return s.avisosCartel(ctx, s.base.Lector())
}

func (s *Servicio) avisosCartel(ctx context.Context, q db.Ejecutor) ([]dominio.AvisoCartel, error) {
	cs, err := s.cola.repo.CartelesSinSacar(ctx, q)
	if err != nil {
		return nil, err
	}
	out := []dominio.AvisoCartel{}
	ahora := s.ahora()
	for _, c := range cs {
		if a, ok := c.Aviso(ahora, reloj.ZonaAR()); ok {
			out = append(out, a)
		}
	}
	slices.SortStableFunc(out, func(a, b dominio.AvisoCartel) int {
		return cmp.Or(a.TerminoEn.Compare(b.TerminoEn), cmp.Compare(a.OfertaID, b.OfertaID))
	})
	return out, nil
}

// SacarCarteles es «Ya lo saqué» para una o varias ofertas; devuelve los avisos que quedan. Idempotente: la que no tiene
// aviso (ya marcada, sin cartel, o vigente otra vez) no cambia. Una que no existe corta con no_existe y no marca ninguna.
func (s *Servicio) SacarCarteles(ctx context.Context, ofertas []int64) ([]dominio.AvisoCartel, error) {
	if s.cola.repo == nil {
		return nil, errSinCola
	}
	if len(ofertas) == 0 {
		return nil, dominio.DatosInvalidos("Elegí al menos una oferta.")
	}
	usuario := operador.ID(ctx, 0)
	if usuario == 0 {
		return nil, errSinOperador
	}
	var quedan []dominio.AvisoCartel
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		avisos, err := s.avisosCartel(ctx, tx)
		if err != nil {
			return err
		}
		for _, id := range ofertas {
			i := slices.IndexFunc(avisos, func(a dominio.AvisoCartel) bool { return a.OfertaID == id })
			if i < 0 {
				if _, ok, err := s.repo.Leer(ctx, tx, id); err != nil {
					return err
				} else if !ok {
					return dominio.NuevoError(dominio.CodigoNoExiste, fmt.Sprintf("La oferta %d no existe.", id))
				}
				continue
			}
			if err := s.cola.repo.MarcarCartelSacado(ctx, tx, id, usuario, s.ahora()); err != nil {
				return err
			}
			avisos = slices.Delete(avisos, i, i+1)
		}
		quedan = avisos
		return nil
	})
	return quedan, err
}

// TieneCartelColgado dice si la oferta, terminada o no, tiene un cartel impreso sin marcar como sacado.
func (s *Servicio) TieneCartelColgado(ctx context.Context, ofertaID int64) (bool, error) {
	if s.cola.repo == nil {
		return false, nil
	}
	return s.cola.repo.TieneCartelSinSacar(ctx, s.base.Lector(), ofertaID)
}
