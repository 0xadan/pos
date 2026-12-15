package servicio

import (
	"context"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// RepositorioPublicacion lee y guarda la última vez que se publicó una oferta (RF-57).
type RepositorioPublicacion interface {
	LeerPublicada(ctx context.Context, q db.Ejecutor, id int64) (*time.Time, bool, error)
	MarcarPublicada(ctx context.Context, q db.Ejecutor, id int64, ahora time.Time) error
}

// FotosProductos da la dirección de la foto de cada producto; sin foto o dado de baja = ausente.
type FotosProductos interface {
	FotosDe(ctx context.Context, q db.Ejecutor, ids []int64) (map[int64]string, error)
}

// ItemPublicacion es un producto de la imagen.
type ItemPublicacion struct {
	ProductoID        int64
	Nombre            string
	TipoProducto      string
	CantidadMilesimas dinero.Milesimas
	Rol               dominio.Rol
	FotoURL           *string
}

// Publicacion son los datos para dibujar la imagen de una oferta (RF-57, RF-73).
type Publicacion struct {
	OfertaID             int64
	Titulo               string
	Tipo                 dominio.TipoOferta
	Estado               Estado
	Vigente              bool
	PrecioCentavos       dinero.Centavos
	CantidadMinima       int64
	DescuentoCentavos    dinero.Centavos
	DescuentoPB          dinero.PuntosBasicos
	PrecioNormalCentavos dinero.Centavos
	PrecioOfertaCentavos dinero.Centavos
	VigenciaDesde        time.Time
	VigenciaHasta        time.Time
	VigenciaTexto        string
	PublicadaEn          *time.Time
	Items                []ItemPublicacion
	TextoPropuesto       string
}

// Publicada es el resultado de marcar una oferta como publicada.
type Publicada struct {
	OfertaID    int64
	PublicadaEn time.Time
}

// ConPublicacion cablea la publicación de ofertas.
func (s *Servicio) ConPublicacion(repo RepositorioPublicacion, fotos FotosProductos) *Servicio {
	s.pubRepo, s.fotos = repo, fotos
	return s
}

func zonaBA() *time.Location {
	if l, err := time.LoadLocation("America/Argentina/Buenos_Aires"); err == nil {
		return l
	}
	return time.FixedZone("America/Argentina/Buenos_Aires", -3*3600)
}

// Publicacion devuelve los datos de la imagen, en cualquier estado.
func (s *Servicio) Publicacion(ctx context.Context, id int64) (Publicacion, error) {
	var out Publicacion
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		g, ok, err := s.repo.Leer(ctx, q, id)
		if err != nil {
			return err
		}
		if !ok {
			return errNoExiste()
		}
		o, err := s.componer(ctx, q, g)
		if err != nil {
			return err
		}
		var fotos map[int64]string
		if s.fotos != nil && len(o.Items) > 0 {
			if fotos, err = s.fotos.FotosDe(ctx, q, idsDe(o.Oferta)); err != nil {
				return err
			}
		}
		var publicada *time.Time
		if s.pubRepo != nil {
			if publicada, _, err = s.pubRepo.LeerPublicada(ctx, q, id); err != nil {
				return err
			}
		}
		loc := zonaBA()
		items := make([]ItemPublicacion, 0, len(o.Items))
		for _, it := range o.Items {
			ip := ItemPublicacion{ProductoID: it.ProductoID, Nombre: it.Nombre, TipoProducto: it.TipoProducto,
				CantidadMilesimas: it.CantidadMilesimas, Rol: it.Rol}
			if u, ok := fotos[it.ProductoID]; ok {
				ip.FotoURL = &u
			}
			items = append(items, ip)
		}
		out = Publicacion{OfertaID: id, Titulo: o.Titulo, Tipo: o.Tipo, Estado: o.Estado, Vigente: o.Vigente,
			PrecioCentavos: o.PrecioCentavos, CantidadMinima: o.CantidadMinima, DescuentoCentavos: o.DescuentoCentavos,
			DescuentoPB: o.DescuentoPB, VigenciaDesde: o.VigenciaDesde, VigenciaHasta: o.VigenciaHasta,
			PrecioNormalCentavos: o.Evaluacion.PrecioNormalCentavos, PrecioOfertaCentavos: o.Evaluacion.PrecioOfertaCentavos,
			VigenciaTexto: dominio.TextoVigencia(o.VigenciaDesde, o.VigenciaHasta, loc), PublicadaEn: publicada,
			Items: items, TextoPropuesto: dominio.TextoPropuesto(o.Oferta, loc)}
		return nil
	})
	return out, err
}

// MarcarPublicada guarda la fecha de la última publicación. No toca updated_at ni el estado.
func (s *Servicio) MarcarPublicada(ctx context.Context, id int64) (Publicada, error) {
	if s.pubRepo == nil {
		return Publicada{}, errSinPublicacion
	}
	ahora := s.ahora().UTC().Truncate(time.Millisecond) // lo mismo que guarda la base
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		g, ok, err := s.repo.Leer(ctx, tx, id)
		if err != nil {
			return err
		}
		if !ok {
			return errNoExiste()
		}
		if g.Estado == EstadoFinalizada {
			return dominio.NuevoError(dominio.CodigoOfertaFinalizada, "Esa oferta ya terminó: no se puede marcar como publicada.")
		}
		return s.pubRepo.MarcarPublicada(ctx, tx, id, ahora)
	})
	if err != nil {
		return Publicada{}, err
	}
	return Publicada{OfertaID: id, PublicadaEn: ahora}, nil
}
