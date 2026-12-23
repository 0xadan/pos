package http

import (
	"net/http"
	"strconv"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/servidor"
)

type respuestaListaEspera struct {
	Tickets  []ventaSalida `json:"tickets"`
	Cantidad int           `json:"cantidad"`
}

type respuestaPausarTicket struct {
	Venta    *ventaSalida `json:"venta"`
	Pausada  *ventaSalida `json:"pausada"`
	EnEspera int          `json:"en_espera"`
}

type respuestaRetomarEspera struct {
	Venta       *ventaSalida `json:"venta"`
	AutoPausada *ventaSalida `json:"auto_pausada"`
	EnEspera    int          `json:"en_espera"`
}

func (m *manejador) listarEspera(w http.ResponseWriter, r *http.Request) {
	lista, err := m.svc.ListarTicketsEnEspera(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	tickets := make([]ventaSalida, 0, len(lista))
	for i := range lista {
		tickets = append(tickets, *salidaVenta(&lista[i]))
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaListaEspera{
		Tickets:  tickets,
		Cantidad: len(tickets),
	})
}

func (m *manejador) pausarTicket(w http.ResponseWriter, r *http.Request) {
	res, err := m.svc.PausarTicketEnCurso(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaPausarTicket{
		Venta:    nil,
		Pausada:  salidaVenta(&res.Pausada),
		EnEspera: res.EnEspera,
	})
}

func (m *manejador) retomarEspera(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Ese ticket no es válido."))
		return
	}
	res, err := m.svc.RetomarTicketEnEspera(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaRetomarEspera{
		Venta:       salidaVenta(&res.Venta),
		AutoPausada: salidaVenta(res.AutoPausada),
		EnEspera:    res.EnEspera,
	})
}

type descartarEntrada struct {
	Motivo string `json:"motivo"`
}

func (m *manejador) descartarEspera(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Ese ticket no es válido."))
		return
	}
	var e descartarEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Elegí por qué se descarta el ticket."))
		return
	}
	if err := m.svc.DescartarTicketEnEspera(r.Context(), id, e.Motivo); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// recuperarDescartado es POST /api/ventas/{id}/recuperar: deshace el descarte de un ticket en espera.
func (m *manejador) recuperarDescartado(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Ese ticket no es válido."))
		return
	}
	res, err := m.svc.RecuperarTicketDescartado(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"venta": salidaVenta(&res.Venta), "en_espera": res.EnEspera})
}
