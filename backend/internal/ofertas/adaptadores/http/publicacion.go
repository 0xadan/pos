package http

import (
	"net/http"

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

type publicacionSalida struct {
	OfertaID             int64                   `json:"oferta_id"`
	Titulo               string                  `json:"titulo"`
	Tipo                 string                  `json:"tipo"`
	Estado               string                  `json:"estado"`
	Vigente              bool                    `json:"vigente"`
	PrecioCentavos       *int64                  `json:"precio_centavos"`
	CantidadMinima       *int64                  `json:"cantidad_minima"`
	DescuentoCentavos    *int64                  `json:"descuento_centavos"`
	DescuentoPB          *int64                  `json:"descuento_pb"`
	PrecioNormalCentavos int64                   `json:"precio_normal_centavos"`
	PrecioOfertaCentavos int64                   `json:"precio_oferta_centavos"`
	VigenciaDesde        string                  `json:"vigencia_desde"`
	VigenciaHasta        string                  `json:"vigencia_hasta"`
	VigenciaTexto        string                  `json:"vigencia_texto"`
	PublicadaEn          *string                 `json:"publicada_en"`
	Items                []itemPublicacionSalida `json:"items"`
	TextoPropuesto       string                  `json:"texto_propuesto"`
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
		VigenciaDesde: db.Fecha(p.VigenciaDesde), VigenciaHasta: db.Fecha(p.VigenciaHasta), VigenciaTexto: p.VigenciaTexto,
		Items: items, TextoPropuesto: p.TextoPropuesto,
	}
	if p.PublicadaEn != nil {
		f := db.Fecha(*p.PublicadaEn)
		s.PublicadaEn = &f
	}
	servidor.ResponderJSON(w, http.StatusOK, s)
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
