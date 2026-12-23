package http

import (
	"net/http"

	"pos/backend/internal/shared/servidor"
)

// exportarPLU: POST /api/balanza/plu/exportar regenera el archivo de PLU
// completo (10.4, idempotente). La causa técnica va solo al registro.
func (m *manejador) exportarPLU(w http.ResponseWriter, r *http.Request) {
	res, err := m.svc.ExportarPLU(r.Context())
	if err != nil {
		m.logger.Warn("catálogo: no se pudo exportar el archivo de la balanza", "error", err)
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, res)
}

// estadoPLU: GET /api/balanza/plu/estado, la lista que hay en el archivo.
func (m *manejador) estadoPLU(w http.ResponseWriter, r *http.Request) {
	res, err := m.svc.EstadoPLU(r.Context())
	if err != nil {
		m.logger.Warn("catálogo: no se pudo leer el archivo de la balanza", "error", err)
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, res)
}
