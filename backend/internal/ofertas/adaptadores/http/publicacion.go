package http

import (
	"net/http"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/servidor"
)

type itemPublicacionSalida struct {
	ProductoID        int64   `json:"producto_id"`
	Nombre            string  `json:"nombre"`
	TipoProducto      string  `json:"tipo_producto"`
	CantidadMilesimas int64   `json:"cantidad_milesimas"`
	Rol               string  `json:"rol"`
	FotoURL           *string `json:"foto_url"`
}

// cruzadaSalida son los textos de una venta cruzada para la imagen: no lleva un precio total.
type cruzadaSalida struct {
	Lleva string `json:"lleva"`
	Menos string `json:"menos"`
	En    string `json:"en"`
}

type publicacionSalida struct {
	OfertaID             int64  `json:"oferta_id"`
	Titulo               string `json:"titulo"`
	Tipo                 string `json:"tipo"`
	Estado               string `json:"estado"`
	Vigente              bool   `json:"vigente"`
	PrecioCentavos       *int64 `json:"precio_centavos"`
	CantidadMinima       *int64 `json:"cantidad_minima"`
	DescuentoCentavos    *int64 `json:"descuento_centavos"`
	DescuentoPB          *int64 `json:"descuento_pb"`
	PrecioNormalCentavos int64  `json:"precio_normal_centavos"`
	PrecioOfertaCentavos int64  `json:"precio_oferta_centavos"`
	// Solo en una oferta por kilo de fiambrería: los 100 g (propuesta 0130).
	Escalones          []escalonJSON            `json:"escalones,omitempty"` // solo en una escalera
	Cruzada            *cruzadaSalida           `json:"cruzada,omitempty"`
	Categoria          *dominio.CategoriaCartel `json:"categoria,omitempty"` // solo en una oferta por categoría
	MontoMinimo        *int64                   `json:"monto_minimo_centavos"`
	Precio100gCentavos int64                    `json:"precio_100g_centavos,omitempty"`
	Normal100gCentavos int64                    `json:"normal_100g_centavos,omitempty"`
	VigenciaDesde      string                   `json:"vigencia_desde"`
	VigenciaHasta      string                   `json:"vigencia_hasta"`
	VigenciaTexto      string                   `json:"vigencia_texto"`
	PublicadaEn        *string                  `json:"publicada_en"`
	Items              []itemPublicacionSalida  `json:"items"`
	TextoPropuesto     string                   `json:"texto_propuesto"`
	// Fotos son las del catálogo pedidas con ?producto_ids=; en una pieza de varias van en la raíz.
	Fotos []fotoExtraSalida `json:"fotos,omitempty"`
}

func (m *manejador) publicacion(w http.ResponseWriter, r *http.Request) {
	id, ok := m.id(w, r)
	if !ok {
		return
	}
	p, err := m.svc.Publicacion(r.Context(), id)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	extra, ok := idsDeQuery(r.URL.Query().Get("producto_ids"))
	if !ok {
		m.fallo(w, r, dominio.DatosInvalidos("Los productos no son válidos."))
		return
	}
	fotos, err := m.svc.FotosExtra(r.Context(), extra)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	s := aPublicacion(p)
	s.Fotos = aFotos(fotos)
	servidor.ResponderJSON(w, http.StatusOK, s)
}

func aPublicacion(p servicio.Publicacion) publicacionSalida {
	items := make([]itemPublicacionSalida, 0, len(p.Items))
	for _, it := range p.Items {
		items = append(items, itemPublicacionSalida{ProductoID: it.ProductoID, Nombre: it.Nombre, TipoProducto: it.TipoProducto,
			CantidadMilesimas: int64(it.CantidadMilesimas), Rol: string(it.Rol), FotoURL: it.FotoURL})
	}
	s := publicacionSalida{
		OfertaID: p.OfertaID, Titulo: p.Titulo, Tipo: string(p.Tipo), Estado: string(p.Estado), Vigente: p.Vigente,
		PrecioCentavos: nulable(int64(p.PrecioCentavos)), CantidadMinima: nulable(p.CantidadMinima),
		DescuentoCentavos: nulable(int64(p.DescuentoCentavos)), DescuentoPB: nulable(int64(p.DescuentoPB)),
		PrecioNormalCentavos: int64(p.PrecioNormalCentavos), PrecioOfertaCentavos: int64(p.PrecioOfertaCentavos),
		Precio100gCentavos: int64(p.Precio100Centavos), Normal100gCentavos: int64(p.Normal100Centavos),
		VigenciaDesde: db.Fecha(p.VigenciaDesde), VigenciaHasta: db.Fecha(p.VigenciaHasta), VigenciaTexto: p.VigenciaTexto,
		Items: items, TextoPropuesto: p.TextoPropuesto, Categoria: p.Categoria, MontoMinimo: nulable(int64(p.MontoMinimoCentavos)),
	}
	if len(p.Escalones) > 0 {
		s.Escalones = aEscalones(p.Escalones)
	}
	if p.Cruzada != nil {
		s.Cruzada = &cruzadaSalida{Lleva: p.Cruzada.Lleva, Menos: p.Cruzada.Menos, En: p.Cruzada.En}
	}
	if p.PublicadaEn != nil {
		f := db.Fecha(*p.PublicadaEn)
		s.PublicadaEn = &f
	}
	return s
}

func (m *manejador) publicada(w http.ResponseWriter, r *http.Request) {
	id, ok := m.id(w, r)
	if !ok {
		return
	}
	res, err := m.svc.MarcarPublicada(r.Context(), id)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"oferta_id": res.OfertaID, "publicada_en": db.Fecha(res.PublicadaEn)})
}
