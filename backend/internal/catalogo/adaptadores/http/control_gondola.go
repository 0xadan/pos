package http

import (
	"net/http"

	"pos/backend/internal/shared/servidor"
)

type paraControlarSalida struct {
	ProductoID   int64   `json:"producto_id"`
	Nombre       string  `json:"nombre"`
	Pesable      bool    `json:"pesable"`
	Precio       int64   `json:"precio_centavos"`
	ControladoEn *string `json:"controlado_en"`
}

// paraControlar: GET /api/celular/control-gondola?rubro_id= (RF-96). Primero lo que hace más tiempo no se mira.
func (m *manejador) paraControlar(w http.ResponseWriter, r *http.Request) {
	rubro, ok := enteroParam(w, r, "rubro_id")
	if !ok {
		return
	}
	ps, err := m.svc.ParaControlar(r.Context(), rubro)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]paraControlarSalida, 0, len(ps))
	for _, p := range ps {
		s := paraControlarSalida{ProductoID: p.ProductoID, Nombre: p.Nombre, Pesable: p.Pesable, Precio: int64(p.Precio)}
		if !p.ControladoEn.IsZero() {
			s.ControladoEn = fechaNula(&p.ControladoEn)
		}
		out = append(out, s)
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"productos": out})
}
