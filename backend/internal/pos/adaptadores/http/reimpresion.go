package http

import (
	"net/http"
	"strconv"

	"pos/backend/internal/pos/dominio"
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

// reimprimirVenta pide la reimpresión de una venta desde la consulta (Alt+T, RF-47).
func (m *manejador) reimprimirVenta(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Esa venta no es válida."))
		return
	}
	res, err := m.svc.ReimprimirVenta(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusAccepted, respuestaReimprimir{NumeroTicket: res.NumeroTicket})
}

// reimprimirComprobante pide imprimir solo una factura de la venta (botón "Imprimir factura" de Alt+T, RF-55).
func (m *manejador) reimprimirComprobante(w http.ResponseWriter, r *http.Request) {
	venta, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || venta <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Esa venta no es válida."))
		return
	}
	cid, err := strconv.ParseInt(r.PathValue("cid"), 10, 64)
	if err != nil || cid <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Esa factura no es válida."))
		return
	}
	res, err := m.svc.ReimprimirComprobante(r.Context(), venta, cid)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusAccepted, respuestaReimprimir{NumeroTicket: res.NumeroTicket})
}
