package http

import (
	"encoding/json"
	"net/http"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

type limiteDefectoSalida struct {
	LimiteCentavos *int64 `json:"limite_centavos"`
}

func (m *manejador) verLimiteDefecto(w http.ResponseWriter, r *http.Request) {
	l, err := m.svc.LimiteFiadoDefecto(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	var out limiteDefectoSalida
	if l != nil {
		v := int64(*l)
		out.LimiteCentavos = &v
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejador) fijarLimiteDefecto(w http.ResponseWriter, r *http.Request) {
	var e struct {
		// Cruda para distinguir «null» (quitarlo) de un campo que falta.
		LimiteCentavos json.RawMessage  `json:"limite_centavos"`
		PIN            registro.Secreto `json:"pin"`
	}
	invalido := dominio.DatosInvalidos("Los datos del límite no son válidos.")
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.LimiteCentavos == nil {
		m.responderFallo(w, r, invalido)
		return
	}
	var limite *dinero.Centavos
	if err := json.Unmarshal(e.LimiteCentavos, &limite); err != nil {
		m.responderFallo(w, r, invalido)
		return
	}
	if err := m.svc.FijarLimiteFiadoDefecto(r.Context(), limite, e.PIN); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
