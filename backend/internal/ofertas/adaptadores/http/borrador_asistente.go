package http

import (
	"net/http"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/servidor"
)

// borradorConProductos es «Armar oferta con estos» (RF-83, ADR 0089).
func (m *manejador) borradorConProductos(w http.ResponseWriter, r *http.Request) {
	var e struct {
		ProductoIDs []int64 `json:"producto_ids"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.fallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
		return
	}
	o, err := m.svc.BorradorConProductos(r.Context(), e.ProductoIDs)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, map[string]any{"oferta": aSalida(o)})
}
