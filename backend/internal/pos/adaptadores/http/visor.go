package http

import (
	"net/http"
	"strings"

	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/servidor"
)

// visorTicket es GET /api/visor/ticket (RF-52): el ticket tal como lo ve el cliente, solo lectura.
// Con visor_cliente_enabled apagado responde 404 visor_apagado.
func (m *manejador) visorTicket(w http.ResponseWriter, r *http.Request) {
	if !m.svc.VisorActivo() {
		servidor.ResponderError(w, http.StatusNotFound, "visor_apagado", "El visor del cliente está apagado.")
		return
	}
	v, err := m.svc.VistaVisor(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, v)
}

// estadoCapturado recuerda el código con el que respondió el manejador.
type estadoCapturado struct {
	http.ResponseWriter
	codigo int
}

func (e *estadoCapturado) WriteHeader(c int) {
	if e.codigo == 0 {
		e.codigo = c
	}
	e.ResponseWriter.WriteHeader(c)
}

func (e *estadoCapturado) Write(b []byte) (int, error) {
	if e.codigo == 0 {
		e.codigo = http.StatusOK
	}
	return e.ResponseWriter.Write(b)
}

func (e *estadoCapturado) Unwrap() http.ResponseWriter { return e.ResponseWriter }

// AvisarVisor envuelve al mux: tras cada cambio exitoso de la caja (POST, PUT o DELETE bajo
// /api/caja/ con respuesta 2xx) manda el ticket al visor del cliente por WebSocket (RF-52). Con el
// flag apagado no hace nada.
func AvisarVisor(svc *servicio.Servicio, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || !strings.HasPrefix(r.URL.Path, "/api/caja/") || !svc.VisorActivo() {
			next.ServeHTTP(w, r)
			return
		}
		c := &estadoCapturado{ResponseWriter: w}
		next.ServeHTTP(c, r)
		if c.codigo >= 200 && c.codigo < 300 {
			svc.AvisarVisor(r.Context())
		}
	})
}
