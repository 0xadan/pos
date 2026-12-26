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

// notaCreditoCuenta es POST /api/fiscal/comprobantes/{id}/nota-credito: la de un cobro de cuenta (ADR 0109).
func (m *manejador) notaCreditoCuenta(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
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
	res, err := m.svc.NotaCreditoCuenta(r.Context(), id, servicio.PedidoNCVenta{
		MontoCentavos: dinero.Centavos(e.MontoCentavos), Motivo: e.Motivo, PIN: e.PIN, Clave: e.ClaveSolicitud,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"id": res.NCID, "comprobante_id": res.ComprobanteID,
		"monto_centavos": int64(res.MontoCentavos), "estado": res.Estado, "repetida": res.Repetida})
}

// opcionDeNuevo es una factura que se puede rehacer; el documento va enmascarado.
func opcionDeNuevo(o servicio.OpcionDeNuevo) map[string]any {
	cuits := make([]map[string]any, 0, len(o.Cuits))
	for _, c := range o.Cuits {
		cuits = append(cuits, map[string]any{"cuit": c.CUIT, "razon_social": c.RazonSocial, "rubros_faltan": append([]string{}, c.RubrosFaltan...)})
	}
	return map[string]any{"monto_centavos": int64(o.MontoCentavos), "cuit": o.CUIT,
		"receptor": receptorEnmascaradoSalida{DocTipo: o.Receptor.DocTipo, DocNroEnmascarado: o.Receptor.DocNroEnmascarado, CondicionIVA: o.Receptor.CondicionIVA},
		"cuits":    cuits}
}

// opcionesFacturaDeNuevo es GET /api/ventas/{id}/factura-de-nuevo: qué se puede rehacer, a nombre de quién y con qué CUIT.
// Sin PIN. Arriba van los datos de la primera de "facturas" (ADR 0124); la «C» lleva pago_id null.
func (m *manejador) opcionesFacturaDeNuevo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	o, err := m.svc.OpcionesFacturaDeNuevo(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	facturas := make([]map[string]any, 0, len(o.Facturas))
	for _, f := range o.Facturas {
		s := opcionDeNuevo(f)
		s["pago_id"], s["medio"], s["cuenta_nombre"] = nil, f.Medio, f.Cuenta
		if f.PagoID != 0 {
			s["pago_id"] = f.PagoID
		}
		facturas = append(facturas, s)
	}
	salida := opcionDeNuevo(o.OpcionDeNuevo)
	salida["facturas"] = facturas
	servidor.ResponderJSON(w, http.StatusOK, salida)
}

// facturaDeNuevo es POST /api/ventas/{id}/factura-de-nuevo {pin, pago_id?, receptor?, cuit?, rubro_confirmado?}: con
// pago_id, la de ese pago digital (ADR 0124); sin él, la «C» (ADR 0109).
func (m *manejador) facturaDeNuevo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		PIN             registro.Secreto `json:"pin"`
		Receptor        *receptorEntrada `json:"receptor"`
		CUIT            string           `json:"cuit"`
		RubroConfirmado bool             `json:"rubro_confirmado"`
		PagoID          *int64           `json:"pago_id"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil || (e.PagoID != nil && *e.PagoID <= 0) {
		m.cuerpoInvalido(w)
		return
	}
	p := servicio.PedidoFacturaDeNuevo{PIN: e.PIN, CUIT: e.CUIT, RubroConfirmado: e.RubroConfirmado}
	if e.PagoID != nil {
		p.PagoID = *e.PagoID
	}
	if e.Receptor != nil {
		p.Receptor = &dominio.Receptor{DocTipo: e.Receptor.DocTipo, DocNro: e.Receptor.DocNro, CondicionIVA: e.Receptor.CondicionIVA}
	}
	res, err := m.svc.FacturarDeNuevoVenta(r.Context(), id, p)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"comprobante_id": res.ComprobanteID,
		"monto_centavos": int64(res.MontoCentavos), "repetida": res.Repetida})
}
