package http

import (
	"net/http"
	"strconv"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/servidor"
)

type notaEntrada struct {
	Nota string `json:"nota"`
}

func (m *manejador) fijarNota(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Ese ticket no es válido."))
		return
	}
	var e notaEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("La nota no es válida."))
		return
	}
	v, err := m.svc.FijarNota(r.Context(), id, e.Nota)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaVenta{Venta: salidaVenta(&v)})
}
