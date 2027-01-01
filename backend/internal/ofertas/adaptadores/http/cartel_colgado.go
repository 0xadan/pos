package http

import (
	"net/http"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/servidor"
)

// Avisos «Sacá el cartel de…» (RF-16, propuesta 0134, ADR 0119). Solo el Dueño (shared/permisos), sin PIN. Las dos rutas
// devuelven los avisos que quedan.

type avisoCartelSalida struct {
	OfertaID int64  `json:"oferta_id"`
	Titulo   string `json:"titulo"`
	// ImpresoEn es null en una apagada sin cartel impreso.
	ImpresoEn *string `json:"impreso_en"`
	TerminoEn string  `json:"termino_en"`
	// TerminoDia es el último día de la oferta en Buenos Aires (AAAA-MM-DD), para «Terminó ayer». En una apagada, el
	// del apagado.
	TerminoDia string         `json:"termino_dia"`
	Tipo       string         `json:"tipo"` // TERMINADA o APAGADA
	Apagada    *apagadaSalida `json:"apagada"`
}

func (m *manejador) responderColgados(w http.ResponseWriter, r *http.Request, avisos []servicio.AvisoColgado, err error) {
	if err != nil {
		m.fallo(w, r, err)
		return
	}
	out := make([]avisoCartelSalida, 0, len(avisos))
	for _, a := range avisos {
		x := avisoCartelSalida{OfertaID: a.OfertaID, Titulo: a.Titulo, TerminoEn: db.Fecha(a.TerminoEn), TerminoDia: a.TerminoDia,
			Tipo: a.Tipo, Apagada: aApagada(a.Apagada, a.Grupo, false)} // en la lista no hay sacadas
		if !a.ImpresoEn.IsZero() {
			x.ImpresoEn = texto(db.Fecha(a.ImpresoEn))
		}
		out = append(out, x)
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"avisos": out})
}

func (m *manejador) cartelesColgados(w http.ResponseWriter, r *http.Request) {
	as, err := m.svc.CartelesColgados(r.Context())
	m.responderColgados(w, r, as, err)
}

func (m *manejador) cartelesSacados(w http.ResponseWriter, r *http.Request) {
	var e struct {
		OfertaIDs []int64 `json:"oferta_ids"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.fallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
		return
	}
	as, err := m.svc.SacarCarteles(r.Context(), e.OfertaIDs)
	m.responderColgados(w, r, as, err)
}
