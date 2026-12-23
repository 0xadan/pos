package http

import (
	"net/http"

	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

// POST /api/fiscal/cobros-recibidos/{id}/nota-credito {monto_centavos?, pin, motivo?} (RF-81, ADR 0048).
func (m *manejador) notaCreditoCobro(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		MontoCentavos int64            `json:"monto_centavos"`
		PIN           registro.Secreto `json:"pin"`
		Motivo        string           `json:"motivo"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.cuerpoInvalido(w)
		return
	}
	res, err := m.svc.NotaCreditoCobro(r.Context(), id, servicio.PedidoNCCobro{PIN: e.PIN, MontoCentavos: dinero.Centavos(e.MontoCentavos), Motivo: e.Motivo})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"id": res.NCID, "monto_centavos": int64(res.MontoCentavos), "estado": "PendienteCAE"})
}
