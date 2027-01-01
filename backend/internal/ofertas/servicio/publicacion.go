package servicio

import (
	"context"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/reloj"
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
	// Los 100 g de una oferta por kilo de fiambrería (propuesta 0130); 0 en las demás.
	Precio100Centavos, Normal100Centavos dinero.Centavos
	// Cruzada son los textos de una venta cruzada; nil en las demás.
	Cruzada *dominio.TextosCruzada
	// Escalones es de una escalera, de menor a mayor cantidad; PrecioOfertaCentavos es el del primero.
	Escalones []dominio.Escalon
	// Categoria es de una oferta por categoría, que va sin precios ni productos; nil en las demás.
	Categoria *dominio.CategoriaCartel
	// MontoMinimoCentavos es de una oferta por monto, que también va sin precios ni productos.
	MontoMinimoCentavos dinero.Centavos
	VigenciaDesde       time.Time
	VigenciaHasta       time.Time
	DiasSemana          uint8 // 0 = todos los días
	VigenciaTexto       string
	PublicadaEn         *time.Time
	Items               []ItemPublicacion
	TextoPropuesto      string
}

// ConDatosLocal da el nombre y la dirección del comercio del mensaje (comercio.json; se lee en cada pedido).
func (s *Servicio) ConDatosLocal(f func() (nombre, direccion string)) *Servicio {
	s.datosLocal = f
	return s
}

func (s *Servicio) mensaje(ps ...Publicacion) string {
	var nombre, direccion string
	if s.datosLocal != nil {
		nombre, direccion = s.datosLocal()
	}
	rs := make([]dominio.RenglonMensaje, len(ps))
	for i, p := range ps {
		r := dominio.RenglonMensaje{Nombre: p.Titulo, Varios: len(p.Items) != 1,
			Escalones: p.Escalones, PrecioCentavos: p.PrecioOfertaCentavos, Precio100Centavos: p.Precio100Centavos, Hasta: p.VigenciaHasta, Dias: p.DiasSemana}
		if len(p.Items) == 1 {
			r.Nombre = p.Items[0].Nombre
			r.PorKilo = p.Tipo == dominio.TipoPrecio && p.Items[0].TipoProducto == dominio.TipoProductoPesable
		}
		if p.Cruzada != nil {
			r.Frase = p.Cruzada.Frase()
		}
		if p.Categoria != nil {
			r.Frase = dominio.FraseCategoria(p.DescuentoPB, p.Categoria.Nombre)
		}
		if p.Tipo == dominio.TipoMonto {
			r.Frase = dominio.FraseMonto(p.DescuentoPB, p.MontoMinimoCentavos)
		}
		if p.Tipo == dominio.TipoCantidad {
			r.Lote = p.CantidadMinima
		}
		rs[i] = r
	}
	return dominio.TextoMensaje(rs, nombre, direccion, reloj.ZonaAR())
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
		loc := reloj.ZonaAR()
		items := make([]ItemPublicacion, 0, len(o.Items))
		for _, it := range o.ComoUno().Items {
			ip := ItemPublicacion{ProductoID: it.ProductoID, Nombre: it.Nombre, TipoProducto: it.TipoProducto,
				CantidadMilesimas: it.CantidadMilesimas, Rol: it.Rol}
			if u, ok := fotos[it.ProductoID]; ok {
				ip.FotoURL = &u
			} else if o.DeGrupo() {
				for _, p := range o.Items {
					if u, ok := fotos[p.ProductoID]; ok {
						ip.FotoURL = &u
						break
					}
				}
			}
			items = append(items, ip)
		}
		out = Publicacion{OfertaID: id, Titulo: o.Titulo, Tipo: o.Tipo, Estado: o.Estado, Vigente: o.Vigente,
			PrecioCentavos: o.PrecioCentavos, CantidadMinima: o.CantidadMinima, DescuentoCentavos: o.DescuentoCentavos,
			DescuentoPB: o.DescuentoPB, VigenciaDesde: o.VigenciaDesde, VigenciaHasta: o.VigenciaHasta, DiasSemana: o.DiasSemana,
			PrecioNormalCentavos: o.Evaluacion.PrecioNormalCentavos, PrecioOfertaCentavos: o.Evaluacion.PrecioOfertaCentavos,
			VigenciaTexto: dominio.TextoVigencia(o.VigenciaDesde, o.VigenciaHasta, o.DiasSemana, loc), PublicadaEn: publicada,
			Items: items}
		if o.Tipo == dominio.TipoEscalera && len(o.Escalones) > 0 {
			// El precio que ve el cliente es el del primer escalón («2 o más»), no el más barato de la evaluación.
			out.Escalones, out.PrecioOfertaCentavos = o.Escalones, o.Escalones[0].PrecioCentavos
		}
		if o.Categoria != nil { // la evaluación es la del participante que menos deja: su precio no se publica
			out.Categoria = &dominio.CategoriaCartel{ID: o.Categoria.ID, Nombre: o.Categoria.Nombre}
			out.PrecioNormalCentavos, out.PrecioOfertaCentavos = 0, 0
		}
		if o.Tipo == dominio.TipoMonto { // ídem
			out.MontoMinimoCentavos, out.PrecioNormalCentavos, out.PrecioOfertaCentavos = o.MontoMinimoCentavos, 0, 0
		}
		if o.Tipo == dominio.TipoCruzada {
			t := dominio.TextosDeCruzada(o.Oferta)
			out.Cruzada = &t
		}
		if o.DestacaCien() {
			oferta, err := dinero.PrecioPorMedida(out.PrecioOfertaCentavos, 1000)
			if err != nil {
				return err
			}
			normal, err := dinero.PrecioPorMedida(out.PrecioNormalCentavos, 1000)
			if err != nil {
				return err
			}
			out.Precio100Centavos, out.Normal100Centavos = oferta.PorCien, normal.PorCien
		}
		out.TextoPropuesto = s.mensaje(out)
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
		// La apagada bajo el costo no se publica, igual que en la pieza de varias (RN-25).
		if g.Estado == EstadoActiva && !ahora.After(g.VigenciaHasta) {
			rige, err := s.rige(ctx, tx, g)
			if err != nil {
				return err
			}
			if !rige {
				return dominio.NuevoError(dominio.CodigoOfertaNoPublicable, "Esa oferta está apagada porque quedó bajo el costo. Revisala en Ofertas.")
			}
			if sin, err := s.sinParticipantes(ctx, tx, g); err != nil {
				return err
			} else if sin {
				return dominio.NuevoError(dominio.CodigoOfertaNoPublicable, "Esa oferta se quedó sin productos. Revisala en Ofertas.")
			}
		}
		return s.pubRepo.MarcarPublicada(ctx, tx, id, ahora)
	})
	if err != nil {
		return Publicada{}, err
	}
	return Publicada{OfertaID: id, PublicadaEn: ahora}, nil
}
