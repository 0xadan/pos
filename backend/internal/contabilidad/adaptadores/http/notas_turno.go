package http

import (
	"net/http"
	"strconv"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/servidor"
)

type notaSalida struct {
	ID        int64   `json:"id"`
	Texto     string  `json:"texto"`
	CreadaPor string  `json:"creada_por"`
	CreadaEn  string  `json:"creada_en"`
	Hecha     bool    `json:"hecha"`
	HechaPor  *string `json:"hecha_por"`
	HechaEn   *string `json:"hecha_en"`
}

func salidaNota(n dominio.NotaTurno) notaSalida {
	s := notaSalida{ID: n.ID, Texto: n.Texto, CreadaPor: n.CreadaPor, CreadaEn: db.Fecha(n.CreadaEn), Hecha: n.Hecha()}
	if n.Hecha() {
		por, en := n.HechaPor, db.Fecha(n.HechaEn)
		s.HechaPor, s.HechaEn = &por, &en
	}
	return s
}

func salidaNotas(l []dominio.NotaTurno) []notaSalida {
	out := make([]notaSalida, 0, len(l))
	for _, n := range l {
		out = append(out, salidaNota(n))
	}
	return out
}

// listarNotas: GET /api/notas-turno?estado=pendientes|hechas|todas (RF-91). Sin PIN.
func (m *manejador) listarNotas(w http.ResponseWriter, r *http.Request) {
	f, err := dominio.ParsearFiltroNotas(r.URL.Query().Get("estado"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	l, err := m.svc.ListarNotas(r.Context(), f)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, struct {
		Notas []notaSalida `json:"notas"`
	}{salidaNotas(l)})
}

// crearNota: POST /api/notas-turno {"texto"} → 201 con la nota (RF-91).
func (m *manejador) crearNota(w http.ResponseWriter, r *http.Request) {
	var e struct {
		Texto string `json:"texto"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.ErrNotaVacia)
		return
	}
	n, err := m.svc.CrearNota(r.Context(), e.Texto)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, salidaNota(n))
}

// marcarNotaHecha: POST /api/notas-turno/{id}/hecha → 200 con la nota (RF-91).
func (m *manejador) marcarNotaHecha(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.ErrNotaNoExiste)
		return
	}
	n, err := m.svc.MarcarNotaHecha(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaNota(n))
}
