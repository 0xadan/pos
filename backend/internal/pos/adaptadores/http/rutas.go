// Package http expone la API JSON del ticket de caja (T-PC1-10):
// GET /api/caja/ticket, POST /api/caja/ticket/escanear,
// POST /api/caja/ticket/items/{id}/supr y POST /api/caja/ticket/producto-rapido.
// Importes enteros *_centavos / *_milesimas; fechas UTC 2006-01-02T15:04:05.000Z.
package http

import (
	"errors"
	"log/slog"
	"net/http"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/servidor"
)

type manejador struct {
	svc    *servicio.Servicio
	logger *slog.Logger
}

// Rutas registra los endpoints del ticket de caja en el mux del servidor.
func Rutas(svc *servicio.Servicio, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{svc: svc, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/caja/ticket", m.verTicket)
		mux.HandleFunc("POST /api/caja/ticket/escanear", m.escanear)
		mux.HandleFunc("POST /api/caja/ticket/items/{id}/supr", m.suprimirItem)
		mux.HandleFunc("POST /api/caja/ticket/producto-rapido", m.productoRapido)
	}
}

func estadoDe(codigo string) int {
	switch codigo {
	case dominio.CodigoDatosInvalidos:
		return http.StatusBadRequest
	case dominio.CodigoNoExiste, dominio.CodigoCodigoInexistente:
		return http.StatusNotFound
	default:
		return http.StatusConflict
	}
}

func (m *manejador) responderFallo(w http.ResponseWriter, r *http.Request, err error) {
	if e, ok := errors.AsType[*dominio.Error](err); ok {
		servidor.ResponderError(w, estadoDe(e.Codigo), e.Codigo, e.Mensaje)
		return
	}
	m.logger.Error("pos: error interno", "metodo", r.Method, "ruta", r.URL.Path, "error", err)
	servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", "Algo falló. Probá de nuevo.")
}
