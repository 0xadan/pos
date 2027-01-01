package servicio

import (
	"context"
	"fmt"
	"sort"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/reloj"
)

// El Encargado imprime carteles solo de ofertas activas y vigentes (RF-16, RN-30).
func esEncargado(ctx context.Context) bool {
	op, ok := operador.De(ctx)
	return ok && op.Rol == operador.RolEncargado
}

func errSoloActivas() error {
	return dominio.NuevoError(dominio.CodigoSinPermiso, "Solo se imprimen carteles de ofertas activas.")
}

// Topes de los carteles en lote (RF-16).
const (
	MaxCartelesLote     = 20
	MaxCartelesVigentes = 200
)

// LoteCarteles son las partes de varias ofertas. Total es cuántas había (en vigentes, antes del tope de
// 200); Salteadas, cuántos carteles no tienen modelo de 80 mm (las ventas cruzadas); Version resume la lista
// (dominio.VersionLista de las versiones, en el orden de Carteles).
type LoteCarteles struct {
	Carteles  []dominio.PartesCartel
	Total     int
	Truncada  bool
	Salteadas int
	Version   string
}

// partesDe arma las partes de una oferta ya compuesta con el reloj y el comercio del servicio, sin los modelos que el
// Dueño eliminó.
func (s *Servicio) partesDe(o Oferta, aj dominio.AjusteModelos) (dominio.PartesCartel, error) {
	var categoria *dominio.CategoriaCartel
	if c := o.Categoria; c != nil {
		categoria = &dominio.CategoriaCartel{ID: c.ID, Nombre: c.Nombre}
	}
	p, err := dominio.ArmarPartes(dominio.EntradaPartes{
		OfertaID: o.ID, Oferta: o.Oferta, Estado: string(o.Estado), ActualizadaEn: o.UpdatedAt,
		Ahora: s.ahora(), Comercio: s.comercio, Zona: reloj.ZonaAR(), Categoria: categoria,
	})
	if err != nil {
		return p, err
	}
	p.Modelos = aj.Aplicar(p.Modelos)
	if aj.Predeterminado != "" && !dominio.CartelPropio(o.Tipo) {
		p.ModeloPredeterminado = &aj.Predeterminado
	}
	return p, nil
}

// PartesCartel arma las partes del cartel de una oferta en cualquier estado y vigencia. Solo lectura.
func (s *Servicio) PartesCartel(ctx context.Context, id int64) (dominio.PartesCartel, error) {
	o, err := s.Oferta(ctx, id)
	if err != nil {
		return dominio.PartesCartel{}, err
	}
	aj, err := s.ajusteModelos(ctx, s.base.Lector())
	if err != nil {
		return dominio.PartesCartel{}, err
	}
	return s.partesDe(o, aj)
}

func errLote() error {
	return dominio.DatosInvalidos(fmt.Sprintf("Elegí entre 1 y %d ofertas.", MaxCartelesLote))
}

// CartelesPorIDs arma las partes de hasta 20 ofertas, en el orden pedido y sin repetir. Una que no existe
// corta con no_existe.
func (s *Servicio) CartelesPorIDs(ctx context.Context, ids []int64) (LoteCarteles, error) {
	if esEncargado(ctx) { // solo las vigentes (RN-30)
		return LoteCarteles{}, errSoloActivas()
	}
	if len(ids) < 1 || len(ids) > MaxCartelesLote {
		return LoteCarteles{}, errLote()
	}
	var out []dominio.PartesCartel
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		aj, err := s.ajusteModelos(ctx, q)
		if err != nil {
			return err
		}
		vistos := map[int64]bool{}
		for _, id := range ids {
			if vistos[id] {
				continue
			}
			vistos[id] = true
			g, ok, err := s.repo.Leer(ctx, q, id)
			if err != nil {
				return err
			}
			if !ok {
				return dominio.NuevoError(dominio.CodigoNoExiste, fmt.Sprintf("La oferta %d no existe.", id))
			}
			o, err := s.componer(ctx, q, g)
			if err != nil {
				return err
			}
			p, err := s.partesDe(o, aj)
			if err != nil {
				return err
			}
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		return LoteCarteles{}, err
	}
	return armarLote(out, len(out), false), nil
}

// CartelesVigentes arma las partes de las ofertas ACTIVA con desde <= ahora < hasta, por vencimiento (y por
// id si vencen juntas), hasta 200; Total cuenta todas las vigentes. Solo lectura.
func (s *Servicio) CartelesVigentes(ctx context.Context) (LoteCarteles, error) {
	var out []dominio.PartesCartel
	var total int
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		aj, err := s.ajusteModelos(ctx, q)
		if err != nil {
			return err
		}
		gs, err := s.repo.Listar(ctx, q, EstadoActiva)
		if err != nil {
			return err
		}
		ahora := s.ahora()
		vigentes := gs[:0:0]
		for _, g := range gs {
			if ahora.Before(g.VigenciaDesde) || !ahora.Before(g.VigenciaHasta) {
				continue
			}
			if sin, err := s.sinParticipantes(ctx, q, g); err != nil {
				return err
			} else if sin {
				continue
			}
			rige, err := s.rige(ctx, q, g)
			if err != nil {
				return err
			}
			if rige { // la apagada no entra en la lista (RN-25)
				vigentes = append(vigentes, g)
			}
		}
		sort.SliceStable(vigentes, func(i, j int) bool {
			if !vigentes[i].VigenciaHasta.Equal(vigentes[j].VigenciaHasta) {
				return vigentes[i].VigenciaHasta.Before(vigentes[j].VigenciaHasta)
			}
			return vigentes[i].ID < vigentes[j].ID
		})
		total = len(vigentes)
		if len(vigentes) > MaxCartelesVigentes {
			vigentes = vigentes[:MaxCartelesVigentes]
		}
		for _, g := range vigentes {
			o, err := s.componer(ctx, q, g)
			if err != nil {
				return err
			}
			p, err := s.partesDe(o, aj)
			if err != nil {
				return err
			}
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		return LoteCarteles{}, err
	}
	return armarLote(out, total, total > MaxCartelesVigentes), nil
}

func armarLote(carteles []dominio.PartesCartel, total int, truncada bool) LoteCarteles {
	l := LoteCarteles{Carteles: carteles, Total: total, Truncada: truncada}
	if l.Carteles == nil {
		l.Carteles = []dominio.PartesCartel{}
	}
	versiones := make([]string, 0, len(carteles))
	for _, c := range carteles {
		versiones = append(versiones, c.Version)
		if len(c.Modelos.Vertical) == 0 {
			l.Salteadas++
		}
	}
	l.Version = dominio.VersionLista(versiones)
	return l
}
