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
	// ApagadasSinSacar devuelve las ofertas apagadas sin marcar, con o sin cartel impreso (RN-25).
	ApagadasSinSacar(ctx context.Context, q db.Ejecutor) ([]dominio.CartelColgado, error)
	MarcarApagadaSacada(ctx context.Context, q db.Ejecutor, ofertaID, usuarioID int64, ahora time.Time) error
}

// AvisoColgado es el aviso del dominio con lo que la pantalla necesita saber de la oferta.
type AvisoColgado struct {
	dominio.AvisoCartel
	Grupo bool // la oferta es de un grupo de precio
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

// CartelesColgados son los avisos «Sacá el cartel de…»: ofertas terminadas, por fecha o a mano, con un cartel impreso, y
// apagadas, con o sin cartel, que no se marcaron como sacadas. Una por oferta; gana la apagada. La que terminó primero va
// arriba. Solo lectura.
func (s *Servicio) CartelesColgados(ctx context.Context) ([]AvisoColgado, error) {
	if s.cola.repo == nil {
		return nil, errSinCola
	}
	return s.avisosCartel(ctx, s.base.Lector())
}

func (s *Servicio) avisosCartel(ctx context.Context, q db.Ejecutor) ([]AvisoColgado, error) {
	cs, err := s.cola.repo.CartelesSinSacar(ctx, q)
	if err != nil {
		return nil, err
	}
	apagadas, err := s.cola.repo.ApagadasSinSacar(ctx, q)
	if err != nil {
		return nil, err
	}
	for _, a := range apagadas {
		if i := slices.IndexFunc(cs, func(c dominio.CartelColgado) bool { return c.OfertaID == a.OfertaID }); i >= 0 {
			cs[i].Apagada = a.Apagada
		} else {
			cs = append(cs, a)
		}
	}
	out := []AvisoColgado{}
	ahora := s.ahora()
	for _, c := range cs {
		if c.Estado == dominio.EstadoOfertaActiva && c.Apagada == nil {
			if c.SinProductosDesde, err = s.sinProductosDesde(ctx, q, c.OfertaID, ahora); err != nil {
				return nil, err
			}
		}
		a, ok := c.Aviso(ahora, reloj.ZonaAR())
		if !ok {
			continue
		}
		av := AvisoColgado{AvisoCartel: a}
		if a.Apagada != nil {
			g, hay, err := s.repo.Leer(ctx, q, a.OfertaID)
			if err != nil {
				return nil, err
			}
			if hay {
				if g.Items, err = s.resolverItems(ctx, q, g.Items, false); err != nil {
					return nil, err
				}
				av.Apagada, av.Grupo = paraMostrar(*a.Apagada, g.Oferta), g.DeGrupo()
				if err := s.nombrar(ctx, q, av.Apagada); err != nil {
					return nil, err
				}
			}
		}
		out = append(out, av)
	}
	slices.SortStableFunc(out, func(a, b AvisoColgado) int {
		return cmp.Or(a.TerminoEn.Compare(b.TerminoEn), cmp.Compare(a.OfertaID, b.OfertaID))
	})
	return out, nil
}

// SacarCarteles es «Ya lo saqué» para una o varias ofertas; devuelve los avisos que quedan. Idempotente: la que no tiene
// aviso (ya marcada, sin cartel, o vigente otra vez) no cambia. Una que no existe corta con no_existe y no marca ninguna.
func (s *Servicio) SacarCarteles(ctx context.Context, ofertas []int64) ([]AvisoColgado, error) {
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
	var quedan []AvisoColgado
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		avisos, err := s.avisosCartel(ctx, tx)
		if err != nil {
			return err
		}
		for _, id := range ofertas {
			i := slices.IndexFunc(avisos, func(a AvisoColgado) bool { return a.OfertaID == id })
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
			if err := s.cola.repo.MarcarApagadaSacada(ctx, tx, id, usuario, s.ahora()); err != nil {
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
