package http

import (
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

// Costo con impuestos (RF-92, CP-75): el cálculo vive en shared/dinero; acá
// solo se traduce el JSON.

type lineaCostoEntrada struct {
	NetoCentavos *int64 `json:"neto_centavos"`
	IVAPB        *int64 `json:"iva_pb"`
	OtrosPB      *int64 `json:"otros_impuestos_pb"`
}

type costoImpuestosEntrada struct {
	Lineas []lineaCostoEntrada `json:"lineas"`
}

type lineaCostoSalida struct {
	NetoCentavos  int64 `json:"neto_centavos"`
	IVACentavos   int64 `json:"iva_centavos"`
	OtrosCentavos int64 `json:"otros_impuestos_centavos"`
	FinalCentavos int64 `json:"final_centavos"`
}

// costoConImpuestos calcula el costo final de 1 a 200 líneas sin guardar nada.
func (m *manejador) costoConImpuestos(w http.ResponseWriter, r *http.Request) {
	var e costoImpuestosEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	ls := make([]servicio.LineaCostoImpuestos, 0, len(e.Lineas))
	for _, l := range e.Lineas {
		if l.NetoCentavos == nil || l.IVAPB == nil || l.OtrosPB == nil {
			invalido(w, "Los datos enviados no son válidos.")
			return
		}
		ls = append(ls, servicio.LineaCostoImpuestos{NetoCentavos: dinero.Centavos(*l.NetoCentavos),
			IVAPB: dinero.PuntosBasicos(*l.IVAPB), OtrosPB: dinero.PuntosBasicos(*l.OtrosPB)})
	}
	res, err := m.svc.CostosConImpuestos(r.Context(), ls)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]lineaCostoSalida, 0, len(res))
	for _, d := range res {
		out = append(out, lineaCostoSalida{int64(d.Neto), int64(d.IVA), int64(d.Otros), int64(d.Final)})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"lineas": out})
}

type impuestosProveedorEntrada struct {
	CostoSinImpuestos bool  `json:"costo_sin_impuestos"`
	IVAPB             int64 `json:"iva_pb"`
	OtrosImpuestosPB  int64 `json:"otros_impuestos_pb"`
}

var camposImpuestosProveedor = map[string]bool{"costo_sin_impuestos": false, "iva_pb": false, "otros_impuestos_pb": false}

// guardarImpuestosProveedor recuerda la preferencia (mismo permiso y sin
// auditoría, igual que PUT /api/proveedores/{id}).
func (m *manejador) guardarImpuestosProveedor(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e impuestosProveedorEntrada
	if !leerCompleto(w, r, &e, camposImpuestosProveedor) {
		return
	}
	p, err := m.svc.GuardarImpuestosProveedor(r.Context(), id, dominio.PreferenciaImpuestos{
		CostoSinImpuestos: e.CostoSinImpuestos, IVAPB: dinero.PuntosBasicos(e.IVAPB), OtrosPB: dinero.PuntosBasicos(e.OtrosImpuestosPB)})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaProveedor(p))
}
