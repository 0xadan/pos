package servicio

import (
	"context"
	"fmt"
	"slices"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
)

// Topes de una pieza de WhatsApp: ofertas reunidas y fotos extra del catálogo.
const (
	MaxOfertasPieza = 6
	MaxFotosExtra   = 6
)

// FotoExtra es un producto del catálogo que se suma a la pieza además de los de la oferta.
type FotoExtra struct {
	ProductoID int64
	Nombre     string
	FotoURL    *string
}

// Pieza reúne varias ofertas vigentes en un solo texto (RF-57).
type Pieza struct {
	Titulo  string
	Texto   string
	Ofertas []Publicacion
	Fotos   []FotoExtra
	// Los datos del local que van en la imagen.
	Comercio, Direccion string
}

func repetidos(ids []int64) bool {
	s := slices.Clone(ids)
	slices.Sort(s)
	return len(slices.Compact(s)) != len(ids)
}

// FotosExtra valida los productos sumados a la pieza y devuelve sus fotos (foto_url nula si no tienen).
func (s *Servicio) FotosExtra(ctx context.Context, ids []int64) ([]FotoExtra, error) {
	out := make([]FotoExtra, 0, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	if len(ids) > MaxFotosExtra {
		return nil, dominio.DatosInvalidos(fmt.Sprintf("Podés sumar hasta %d fotos.", MaxFotosExtra))
	}
	if repetidos(ids) {
		return nil, dominio.DatosInvalidos("No repitas productos.")
	}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		datos, err := s.cat.ProductosParaOferta(ctx, q, ids)
		if err != nil {
			return err
		}
		var fotos map[int64]string
		if s.fotos != nil {
			if fotos, err = s.fotos.FotosDe(ctx, q, ids); err != nil {
				return err
			}
		}
		for _, id := range ids {
			d, ok := datos[id]
			if !ok {
				return dominio.DatosInvalidos("Ese producto no existe o está dado de baja.")
			}
			f := FotoExtra{ProductoID: id, Nombre: d.Nombre}
			if u, ok := fotos[id]; ok {
				f.FotoURL = &u
			}
			out = append(out, f)
		}
		return nil
	})
	return out, err
}

// PublicacionVarias arma la pieza con las ofertas en el orden pedido: todas vigentes y sin productos dados de
// baja, con los mismos datos y textos que la publicación de cada una.
func (s *Servicio) PublicacionVarias(ctx context.Context, ofertaIDs, productoIDs []int64) (Pieza, error) {
	if len(ofertaIDs) < 1 || len(ofertaIDs) > MaxOfertasPieza {
		return Pieza{}, dominio.DatosInvalidos(fmt.Sprintf("Elegí entre 1 y %d ofertas.", MaxOfertasPieza))
	}
	if repetidos(ofertaIDs) {
		return Pieza{}, dominio.DatosInvalidos("No repitas ofertas.")
	}
	var out Pieza
	for _, id := range ofertaIDs {
		p, err := s.Publicacion(ctx, id)
		if err != nil {
			return Pieza{}, err
		}
		if !p.Vigente {
			return Pieza{}, dominio.NuevoError(dominio.CodigoOfertaNoPublicable,
				fmt.Sprintf(`La oferta "%s" no está vigente. Destildala y probá de nuevo.`, p.Titulo))
		}
		if err := s.conParticipantes(ctx, p); err != nil {
			return Pieza{}, err
		}
		if err := s.sinBajas(ctx, p); err != nil {
			return Pieza{}, err
		}
		out.Ofertas = append(out.Ofertas, p)
	}
	out.Titulo = out.Ofertas[0].Titulo
	if n := len(out.Ofertas); n > 1 {
		out.Titulo = fmt.Sprintf("%d ofertas", n)
	}
	out.Texto = s.mensaje(out.Ofertas...)
	if s.datosLocal != nil {
		out.Comercio, out.Direccion = s.datosLocal()
	}
	var err error
	out.Fotos, err = s.FotosExtra(ctx, productoIDs)
	return out, err
}

// conParticipantes corta una oferta en porcentaje sin ningún producto.
func (s *Servicio) conParticipantes(ctx context.Context, p Publicacion) error {
	if !dominio.EnPorcentaje(p.Tipo) {
		return nil
	}
	return s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		g, ok, err := s.repo.Leer(ctx, q, p.OfertaID)
		if err != nil || !ok {
			return err
		}
		sin, err := s.sinParticipantes(ctx, q, g)
		if err == nil && sin {
			return dominio.NuevoError(dominio.CodigoOfertaNoPublicable,
				fmt.Sprintf(`La oferta "%s" se quedó sin productos. Destildala y probá de nuevo.`, p.Titulo))
		}
		return err
	})
}

func (s *Servicio) sinBajas(ctx context.Context, p Publicacion) error {
	ids := make([]int64, 0, len(p.Items))
	for _, it := range p.Items {
		ids = append(ids, it.ProductoID)
	}
	return s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		datos, err := s.cat.ProductosParaOferta(ctx, q, ids)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if _, ok := datos[id]; !ok {
				return dominio.NuevoError(dominio.CodigoOfertaNoPublicable,
					fmt.Sprintf(`La oferta "%s" tiene un producto dado de baja. Revisala en Ofertas.`, p.Titulo))
			}
		}
		return nil
	})
}
