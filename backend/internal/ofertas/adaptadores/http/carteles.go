package http

import (
	"net/http"
	"strconv"
	"strings"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/servidor"
)

// loteSalida es la respuesta de GET /api/ofertas/carteles (RF-16). version solo va con ?vigentes=1.
type loteSalida struct {
	Carteles  []dominio.PartesCartel `json:"carteles"`
	Total     int                    `json:"total"`
	Truncada  bool                   `json:"truncada"`
	Salteadas int                    `json:"salteadas"`
	Version   *string                `json:"version,omitempty"`
}

// partesCartel devuelve las partes del cartel de una oferta en cualquier estado (RF-16).
func (m *manejador) partesCartel(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.fallo(w, r, dominio.DatosInvalidos("El id no es válido."))
		return
	}
	p, err := m.svc.PartesCartel(r.Context(), id)
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, p)
}

// cartelesLote devuelve las partes de hasta 20 ofertas (?ids=1,2,3) o de las vigentes (?vigentes=1).
func (m *manejador) cartelesLote(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	vigentes := q.Get("vigentes") == "1"
	crudo := q.Get("ids")
	if vigentes && crudo != "" {
		m.fallo(w, r, dominio.DatosInvalidos("Pedí ids o vigentes, no los dos."))
		return
	}
	var lote servicio.LoteCarteles
	var err error
	if vigentes {
		lote, err = m.svc.CartelesVigentes(r.Context())
	} else {
		var ids []int64
		if crudo != "" {
			partes := strings.Split(crudo, ",")
			if len(partes) > servicio.MaxCartelesLote {
				m.fallo(w, r, dominio.DatosInvalidos("Elegí entre 1 y 20 ofertas."))
				return
			}
			for _, p := range partes {
				id, e := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
				if e != nil || id <= 0 {
					m.fallo(w, r, dominio.DatosInvalidos("Los ids de las ofertas no son válidos."))
					return
				}
				ids = append(ids, id)
			}
		}
		lote, err = m.svc.CartelesPorIDs(r.Context(), ids)
	}
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	s := loteSalida{Carteles: lote.Carteles, Total: lote.Total, Truncada: lote.Truncada, Salteadas: lote.Salteadas}
	if vigentes {
		s.Version = &lote.Version
	}
	servidor.ResponderJSON(w, http.StatusOK, s)
}
