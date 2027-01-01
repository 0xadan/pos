package http

import (
	"net/http"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/servidor"
)

type itemCopiaSalida struct {
	ProductoID int64  `json:"producto_id"`
	Cantidad   int64  `json:"cantidad_milesimas"`
	Rol        string `json:"rol"`
}

type ofertaCopiaSalida struct {
	ID                int64  `json:"id"`
	Titulo            string `json:"titulo"`
	Tipo              string `json:"tipo"`
	PrecioCentavos    int64  `json:"precio_centavos"`
	CantidadMinima    int64  `json:"cantidad_minima"`
	DescuentoCentavos int64  `json:"descuento_centavos"`
	DescuentoPB       int64  `json:"descuento_pb"`
	VigenciaDesde     string `json:"vigencia_desde"`
	VigenciaHasta     string `json:"vigencia_hasta"`
	DiasSemana        []int  `json:"dias_semana"`
	// Mezcla: es de un grupo de precio; por cantidad, sus productos se suman entre sí (RF-95).
	Mezcla bool              `json:"mezcla"`
	Items  []itemCopiaSalida `json:"items"`
}

// noAplicaSalida es una oferta que las ventas sin sistema no aplican (la escalera): solo título y vigencia.
type noAplicaSalida struct {
	ID            int64  `json:"id"`
	Titulo        string `json:"titulo"`
	VigenciaDesde string `json:"vigencia_desde"`
	VigenciaHasta string `json:"vigencia_hasta"`
	DiasSemana    []int  `json:"dias_semana"`
}

// copiaOfertas es lo que el celular guarda para consultar sin conexión (RF-24): sin margen ni quién la armó.
func (m *manejador) copiaOfertas(w http.ResponseWriter, r *http.Request) {
	l, err := m.svc.ParaCopia(r.Context())
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	out := make([]ofertaCopiaSalida, 0, len(l))
	noAplican := []noAplicaSalida{}
	for _, o := range l {
		if o.Tipo == dominio.TipoEscalera || o.Tipo == dominio.TipoCategoria { // el celular no las calcula
			noAplican = append(noAplican, noAplicaSalida{ID: o.ID, Titulo: o.Titulo, VigenciaDesde: db.Fecha(o.VigenciaDesde),
				VigenciaHasta: db.Fecha(o.VigenciaHasta), DiasSemana: dominio.ListaDias(o.DiasSemana)})
			continue
		}
		s := ofertaCopiaSalida{ID: o.ID, Titulo: o.Titulo, Tipo: string(o.Tipo), PrecioCentavos: int64(o.PrecioCentavos),
			CantidadMinima: o.CantidadMinima, DescuentoCentavos: int64(o.DescuentoCentavos), DescuentoPB: int64(o.DescuentoPB),
			VigenciaDesde: db.Fecha(o.VigenciaDesde), VigenciaHasta: db.Fecha(o.VigenciaHasta),
			DiasSemana: dominio.ListaDias(o.DiasSemana), Mezcla: o.DeGrupo(), Items: []itemCopiaSalida{}}
		for _, it := range o.Items {
			s.Items = append(s.Items, itemCopiaSalida{it.ProductoID, int64(it.CantidadMilesimas), string(it.Rol)})
		}
		out = append(out, s)
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"ofertas": out, "no_aplican": noAplican})
}
