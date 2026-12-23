package http

import (
	"log/slog"
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

// Impuestos de compra con nombre (RF-92). Solo el Dueño (shared/permisos); el PUT lleva PIN y auditoría.

type impuestoCompraSalida struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
	PB     int64  `json:"pb"`
	EsIVA  bool   `json:"es_iva"`
}

func salidaImpuestosCompra(l []dominio.ImpuestoCompra) map[string]any {
	out := make([]impuestoCompraSalida, 0, len(l))
	for _, i := range l {
		out = append(out, impuestoCompraSalida{i.ID, i.Nombre, int64(i.PB), i.EsIVA})
	}
	return map[string]any{"impuestos": out}
}

// RutasImpuestosCompra expone GET y PUT /api/catalogo/impuestos-compra. nil logger = slog.Default().
func RutasImpuestosCompra(svc *servicio.Servicio, cfg *servicio.ConfigImpuestosCompra, logger *slog.Logger) func(*http.ServeMux) {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{svc: svc, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/catalogo/impuestos-compra", func(w http.ResponseWriter, r *http.Request) {
			l, err := svc.ImpuestosCompra(r.Context())
			if err != nil {
				m.responderFallo(w, r, err)
				return
			}
			servidor.ResponderJSON(w, http.StatusOK, salidaImpuestosCompra(l))
		})
		mux.HandleFunc("PUT /api/catalogo/impuestos-compra", func(w http.ResponseWriter, r *http.Request) {
			var e struct {
				PIN       string `json:"pin"`
				Impuestos []struct {
					ID     *int64 `json:"id"`
					Nombre string `json:"nombre"`
					PB     int64  `json:"pb"`
				} `json:"impuestos"`
			}
			if err := servidor.LeerJSON(w, r, &e); err != nil || e.Impuestos == nil {
				invalido(w, msjCuerpoInvalido)
				return
			}
			ent := make([]servicio.EntradaImpuestoCompra, 0, len(e.Impuestos))
			for _, i := range e.Impuestos {
				ent = append(ent, servicio.EntradaImpuestoCompra{ID: i.ID, Nombre: i.Nombre, PB: i.PB})
			}
			l, err := cfg.Reemplazar(r.Context(), ent, registro.Secreto(e.PIN))
			if err != nil {
				m.responderFallo(w, r, err)
				return
			}
			servidor.ResponderJSON(w, http.StatusOK, salidaImpuestosCompra(l))
		})
	}
}
