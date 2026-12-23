package http

import (
	"net/http"
	"strconv"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

// notaCreditoVenta es POST /api/ventas/{id}/comprobantes/{cid}/nota-credito (RF-38, ADR 0093).
func (m *manejador) notaCreditoVenta(w http.ResponseWriter, r *http.Request) {
	venta, ok := idDe(w, r)
	if !ok {
		return
	}
	cbte, err := strconv.ParseInt(r.PathValue("cid"), 10, 64)
	if err != nil || cbte <= 0 {
		servidor.ResponderError(w, http.StatusNotFound, dominio.CodigoNoExiste, dominio.ErrComprobanteNoExiste.Mensaje)
		return
	}
	var e struct {
		MontoCentavos  int64            `json:"monto_centavos"`
		Motivo         string           `json:"motivo"`
		PIN            registro.Secreto `json:"pin"`
		ClaveSolicitud string           `json:"clave_solicitud"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.cuerpoInvalido(w)
		return
	}
	res, err := m.svc.NotaCreditoVenta(r.Context(), venta, cbte, servicio.PedidoNCVenta{
		MontoCentavos: dinero.Centavos(e.MontoCentavos), Motivo: e.Motivo, PIN: e.PIN, Clave: e.ClaveSolicitud,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"id": res.NCID, "comprobante_id": res.ComprobanteID,
		"monto_centavos": int64(res.MontoCentavos), "estado": res.Estado, "repetida": res.Repetida})
}
