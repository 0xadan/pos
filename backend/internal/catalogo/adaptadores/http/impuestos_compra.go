package http

import (
	"log/slog"
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

// Impuestos de compra con nombre (RF-92). Solo el Dueño (shared/permisos); el PUT lleva PIN y auditoría.

type impuestoCompraSalida struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
	PB     *int64 `json:"pb"` // null = sin alícuota, «a mano»
	EsIVA  bool   `json:"es_iva"`
}

func filasImpuestos(l []dominio.ImpuestoCompra) []impuestoCompraSalida {
	out := make([]impuestoCompraSalida, 0, len(l))
	for _, i := range l {
		f := impuestoCompraSalida{ID: i.ID, Nombre: i.Nombre, EsIVA: i.EsIVA}
		if pb := int64(i.PB); pb != 0 {
			f.PB = &pb
		}
		out = append(out, f)
	}
	return out
}

// responderImpuestos suma a la lista los renglones de IVA que se sacaron y se pueden reponer.
func (m *manejador) responderImpuestos(w http.ResponseWriter, r *http.Request, l []dominio.ImpuestoCompra) {
	quitados, err := m.svc.IVAQuitados(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"impuestos": filasImpuestos(l), "iva_quitados": filasImpuestos(quitados)})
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
			m.responderImpuestos(w, r, l)
		})
		mux.HandleFunc("PUT /api/catalogo/impuestos-compra", func(w http.ResponseWriter, r *http.Request) {
			var e struct {
				PIN       string `json:"pin"`
				Impuestos []struct {
					ID     *int64 `json:"id"`
					Nombre string `json:"nombre"`
					PB     *int64 `json:"pb"` // null = a mano
				} `json:"impuestos"`
				QuitarIVA  []int64 `json:"quitar_iva"`  // ids de renglones de IVA
				ReponerIVA []int64 `json:"reponer_iva"` // alícuotas: 2100, 1050
			}
			if err := servidor.LeerJSON(w, r, &e); err != nil || e.Impuestos == nil {
				invalido(w, msjCuerpoInvalido)
				return
			}
			ent := make([]servicio.EntradaImpuestoCompra, 0, len(e.Impuestos))
			for _, i := range e.Impuestos {
				pb := int64(0)
				if i.PB != nil {
					if *i.PB == 0 {
						invalido(w, "El porcentaje va de 0,01 % a 100 %.")
						return
					}
					pb = *i.PB
				}
				ent = append(ent, servicio.EntradaImpuestoCompra{ID: i.ID, Nombre: i.Nombre, PB: pb})
			}
			iva := servicio.CambiosIVA{Quitar: e.QuitarIVA}
			for _, pb := range e.ReponerIVA {
				iva.Reponer = append(iva.Reponer, dinero.PuntosBasicos(pb))
			}
			l, err := cfg.Reemplazar(r.Context(), ent, registro.Secreto(e.PIN), iva)
			if err != nil {
				m.responderFallo(w, r, err)
				return
			}
			m.responderImpuestos(w, r, l)
		})
	}
}
