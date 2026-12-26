// RF-38 RF-55 CP-11 @PC-3 (T-PC3-07, tanda 2): API de comprobantes con la Nota de Crédito C (tipo 13).
//
//	GET /api/fiscal/comprobantes?venta_id=N suma por ítem: "medio" ("TRANSFERENCIA"|"QR"|"TARJETA"|null; null = la C o una NC),
//	  "pago_id" (int|null), "cbte_asociado_id" (int|null), "asociado" ({"tipo_cbte","punto_venta","numero"}|null),
//	  "nc_con_cae_centavos" (int; 0 en una NC) y "saldo_centavos" (monto − NC con CAE; null en una NC).
//	PUT /api/fiscal/comprobantes/{id}/entrega vale también para una NC con CAE; sin CAE: 409 sin_cae.
package http_test

import (
	"encoding/json"
	"strings"
	"testing"
)

type asociadoJSON struct {
	TipoCbte   int    `json:"tipo_cbte"`
	PuntoVenta int    `json:"punto_venta"`
	Numero     *int64 `json:"numero"`
}

type comprobanteNCJSON struct {
	comprobanteJSON
	Medio          *string       `json:"medio"`
	PagoID         *int64        `json:"pago_id"`
	CbteAsociadoID *int64        `json:"cbte_asociado_id"`
	Asociado       *asociadoJSON `json:"asociado"`
	NCConCAE       *int64        `json:"nc_con_cae_centavos"`
	SaldoCentavos  *int64        `json:"saldo_centavos"`
}

func (a *api) listaNC(venta int64) []comprobanteNCJSON {
	a.T.Helper()
	r := a.get("/api/fiscal/comprobantes?venta_id="+itoa(venta)).quiere(a.T.(*testing.T), 200)
	var out []comprobanteNCJSON
	if err := json.Unmarshal(r.cuerpo, &out); err != nil {
		a.T.Fatalf("respuesta: %s (%v)", r.cuerpo, err)
	}
	for _, p := range []string{"doc_nro", "doc_tipo", "30123456"} {
		if strings.Contains(string(r.cuerpo), p) {
			a.T.Errorf("la respuesta no tiene que exponer %q: %s", p, r.cuerpo)
		}
	}
	return out
}

// RF-38 decisión 12: cada factura muestra monto, NC con CAE y saldo; la NC, su asociado; solo las NC con CAE descuentan.
func TestAPIComprobantes_NotaCredito_Listado(t *testing.T) {
	a := nuevaAPI(t)
	fac, venta := a.comprobanteBase(30123456) // Factura C de la TRANSFERENCIA, $4.950
	a.facturar(fac, 123)
	nc1 := a.NuevaNC(fac, 150000)
	a.Facturar(nc1, 7)
	a.SQL(`UPDATE comprobante_fiscal SET estado = 'ConNCParcial' WHERE id = ?`, fac)
	nc2 := a.NuevaNC(fac, 100000) // reservada, sin CAE: no descuenta
	a.SQL(`INSERT INTO comprobante_fiscal (venta_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at)
		SELECT venta_id, cuit, punto_venta, 11, 99, '0', 5, 20000, 'PendienteCAE', 0, created_at, updated_at FROM comprobante_fiscal WHERE id = ?`, fac)

	lista := a.listaNC(venta)
	if len(lista) != 4 {
		t.Fatalf("comprobantes = %d; quiero 4 (factura, 2 NC y la C)", len(lista))
	}
	f, n1, n2, c := lista[0], lista[1], lista[2], lista[3]
	if f.ID != fac || f.Medio == nil || *f.Medio != "TRANSFERENCIA" || f.PagoID == nil || f.CbteAsociadoID != nil || f.Asociado != nil ||
		f.NCConCAE == nil || *f.NCConCAE != 150000 || f.SaldoCentavos == nil || *f.SaldoCentavos != 345000 || f.Estado != "ConNCParcial" {
		t.Errorf("factura = %+v; quiero TRANSFERENCIA, NC con CAE $1.500, saldo $3.450 (de $4.950), ConNCParcial", f)
	}
	for _, n := range []comprobanteNCJSON{n1, n2} {
		if n.TipoCbte != 13 || n.Medio != nil || n.PagoID != nil || n.CbteAsociadoID == nil || *n.CbteAsociadoID != fac ||
			n.Asociado == nil || n.Asociado.TipoCbte != 11 || n.Asociado.PuntoVenta != 2 || n.Asociado.Numero == nil || *n.Asociado.Numero != 123 ||
			n.NCConCAE == nil || *n.NCConCAE != 0 || n.SaldoCentavos != nil {
			t.Errorf("NC %d = %+v; quiero asociado 11 / PV 2 / Nº 123, nc_con_cae 0 y saldo null", n.ID, n)
		}
	}
	if n1.ID != nc1 || n1.Estado != "FacturadaCAE" || n1.CAE == nil || n1.MontoCentavos != 150000 || n1.URLQR == nil ||
		!strings.Contains(*n1.URLQR, "www.arca.gob.ar/fe/qr/") {
		t.Errorf("NC con CAE = %+v; quiero FacturadaCAE con CAE y url_qr", n1)
	}
	if n2.ID != nc2 || n2.Estado != "PendienteCAE" || n2.CAE != nil || n2.URLQR != nil {
		t.Errorf("NC pendiente = %+v; sin CAE ni url_qr", n2)
	}
	if c.TipoCbte != 11 || c.Medio != nil || c.PagoID != nil || c.CbteAsociadoID != nil || c.Asociado != nil {
		t.Errorf("la C de la venta = %+v; quiero medio y pago_id null", c)
	}
}

// RF-38 RF-55: la NC con CAE se entrega como la factura (DIGITAL, RECHAZADO); sin CAE, 409 sin_cae; sin auditoría.
func TestAPIComprobantes_NotaCredito_Entrega(t *testing.T) {
	a := nuevaAPI(t)
	fac, _ := a.comprobanteBase(0)
	a.facturar(fac, 123)
	nc := a.NuevaNC(fac, 50000)
	ruta := "/api/fiscal/comprobantes/" + itoa(nc) + "/entrega"
	r := a.put(ruta, `{"entrega":"DIGITAL"}`).quiere(t, 409)
	if r.codigoError(t) != "sin_cae" || !strings.Contains(string(r.cuerpo), "Esa factura todavía no tiene CAE.") {
		t.Errorf("NC sin CAE: %s; quiero 409 sin_cae", r.cuerpo)
	}
	a.Facturar(nc, 1)
	auditorias := a.Contar(`SELECT count(*) FROM log_auditoria`)
	var c comprobanteNCJSON
	r = a.put(ruta, `{"entrega":"DIGITAL"}`).quiere(t, 200)
	if err := json.Unmarshal(r.cuerpo, &c); err != nil || c.ID != nc || c.TipoCbte != 13 || c.Entrega == nil || *c.Entrega != "DIGITAL" ||
		c.CbteAsociadoID == nil || *c.CbteAsociadoID != fac {
		t.Fatalf("PUT DIGITAL de la NC = %s (%v)", r.cuerpo, err)
	}
	a.put(ruta, `{"entrega":"RECHAZADO"}`).quiere(t, 200)
	if e := a.entregaDe(nc); e == nil || *e != "RECHAZADO" {
		t.Errorf("entrega de la NC = %v; quiero RECHAZADO", e)
	}
	if n := a.Contar(`SELECT count(*) FROM log_auditoria`); n != auditorias {
		t.Errorf("auditorías %d → %d; la entrega no se audita", auditorias, n)
	}
}
