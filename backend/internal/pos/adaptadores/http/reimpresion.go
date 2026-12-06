package http

import (
	"net/http"

	"pos/backend/internal/shared/servidor"
)

type respuestaReimprimir struct {
	NumeroTicket int64 `json:"numero_ticket"`
}

// reimprimirUltimo pide la reimpresión del último ticket del dispositivo (P,
// RF-47). La impresión es asíncrona (outbox): 202 = pedida, no impresa.
func (m *manejador) reimprimirUltimo(w http.ResponseWriter, r *http.Request) {
	res, err := m.svc.ReimprimirUltimo(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusAccepted, respuestaReimprimir{NumeroTicket: res.NumeroTicket})
}
