package http

import (
	"net/http"

	"pos/backend/internal/shared/servidor"
)

// Marcas y ficha del Cajero (T-NUE-79 y T-NUE-80). Sin costos ni márgenes (RN-24).

func (m *manejador) marcas(w http.ResponseWriter, r *http.Request) {
	marcas, err := m.svc.Marcas(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"marcas": marcas})
}

func (m *manejador) historialPrecios(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	cambios, err := m.svc.HistorialPreciosVenta(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	type fila struct {
		Fecha                  string `json:"fecha"`
		PrecioCentavos         int64  `json:"precio_centavos"`
		PrecioAnteriorCentavos *int64 `json:"precio_anterior_centavos"`
		Usuario                string `json:"usuario"`
	}
	out := make([]fila, 0, len(cambios))
	for _, c := range cambios {
		out = append(out, fila{Fecha: fecha(c.Fecha), PrecioCentavos: int64(c.PrecioCentavos),
			PrecioAnteriorCentavos: plano(c.AnteriorCentavos), Usuario: c.Usuario})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejador) resumenFicha(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	res, err := m.svc.ResumenFichaProducto(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	type escalon struct {
		CantidadDesde  int64 `json:"cantidad_desde"`
		PrecioCentavos int64 `json:"precio_centavos"`
	}
	type oferta struct {
		ID             int64  `json:"id"`
		Titulo         string `json:"titulo"`
		Tipo           string `json:"tipo"`
		PrecioCentavos *int64 `json:"precio_centavos"`
		CantidadMinima int64  `json:"cantidad_minima"`
		Hasta          string `json:"hasta"`
		// Escalones es de una escalera; [] en las demás.
		Escalones []escalon `json:"escalones"`
	}
	var o *oferta
	if v := res.Oferta; v != nil {
		o = &oferta{ID: v.ID, Titulo: v.Titulo, Tipo: v.Tipo, PrecioCentavos: plano(v.PrecioCentavos),
			CantidadMinima: v.CantidadMinima, Hasta: fecha(v.Hasta), Escalones: []escalon{}}
		for _, e := range v.Escalones {
			o.Escalones = append(o.Escalones, escalon{CantidadDesde: e.CantidadDesde, PrecioCentavos: int64(e.PrecioCentavos)})
		}
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{
		"vendido_mes_milesimas": int64(res.VendidoMes), "vendido_7_dias_milesimas": int64(res.Vendido7Dias),
		"ultima_compra": res.UltimaCompra, "oferta_vigente": o,
	})
}
