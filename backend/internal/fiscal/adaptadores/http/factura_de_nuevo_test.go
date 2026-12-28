// RF-38 RN-21 RN-04 @PC-3 (ADR 0124): volver a facturar un pago digital cuya factura se anuló entera.
//
//	GET  /api/ventas/{id}/factura-de-nuevo -> 200 lo de la primera opción + "facturas":[{"pago_id":null|N,"medio","cuenta_nombre",
//	     "monto_centavos","cuit","receptor":{"doc_tipo","doc_nro_enmascarado","condicion_iva"},"cuits":[]}]
//	POST /api/ventas/{id}/factura-de-nuevo {"pin","pago_id"?,"receptor"?} -> 200 {"comprobante_id","monto_centavos","repetida"}
package http_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/db"
)

type sinDudas struct{}

func (sinDudas) PagoPorElegir(context.Context, db.Ejecutor, int64) (bool, error) { return false, nil }

func TestHTTPFacturaDeNuevo_DeUnPago(t *testing.T) {
	a := nuevaAPINCVenta(t)
	a.Svc.ConRevisorPagos(sinDudas{})
	fac, venta := a.comprobanteBase(30123456)
	a.facturar(fac, 123)
	a.SQL(`DROP TRIGGER pago_inmutable`) // el pago del fixture nace sin cuenta
	a.SQL(`UPDATE pago SET cuenta_cobro_id = ? WHERE venta_id = ?`, a.CuentaCobro(fiscaltest.CuitA), venta)
	ruta := fmt.Sprintf("/api/ventas/%d/factura-de-nuevo", venta)
	pago := a.Contar(`SELECT pago_id FROM comprobante_fiscal WHERE id = ?`, fac)
	cuerpo := func(extra string) string { return fmt.Sprintf(`{"pin":%q,"pago_id":%d%s}`, pinOK, pago, extra) }

	if cod := a.post(ruta, cuerpo("")).quiere(t, 409).codigoError(t); cod != "nada_para_facturar" {
		t.Fatalf("sin anular = %s", cod)
	}
	nc := a.ncVenta(t, venta, fac, cuerpoNC(0, "envio-1"))
	for _, r := range []respuesta{a.post(ruta, cuerpo("")), a.get(ruta)} {
		if cod := r.quiere(t, 409).codigoError(t); cod != "nc_pendiente" {
			t.Fatalf("con la nota en trámite = %s", cod)
		}
	}
	a.Facturar(nc.ID, 7)
	a.SQL(`UPDATE comprobante_fiscal SET estado = 'AnuladaConNC' WHERE id = ?`, fac)

	r := a.get(ruta).quiere(t, 200)
	var out struct {
		Monto    int64 `json:"monto_centavos"`
		Facturas []struct {
			PagoID   *int64 `json:"pago_id"`
			Medio    string `json:"medio"`
			Cuenta   string `json:"cuenta_nombre"`
			Monto    int64  `json:"monto_centavos"`
			CUIT     string `json:"cuit"`
			Receptor struct {
				DocNro string `json:"doc_nro_enmascarado"`
			} `json:"receptor"`
			Cuits []any `json:"cuits"`
		} `json:"facturas"`
	}
	if err := json.Unmarshal(r.cuerpo, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Facturas) != 1 || out.Monto != 495000 || strings.Contains(string(r.cuerpo), "30123456") {
		t.Fatalf("opciones = %s", r.cuerpo)
	}
	if f := out.Facturas[0]; f.PagoID == nil || *f.PagoID != int64(pago) || f.Medio == "" || f.Cuenta == "" || f.Monto != 495000 || f.CUIT == "" ||
		f.Receptor.DocNro == "" || f.Cuits == nil || len(f.Cuits) != 0 {
		t.Fatalf("opción = %s", r.cuerpo)
	}
	for _, malo := range []string{`,"receptor":{"doc_tipo":80,"doc_nro":"20111111113","condicion_iva":5}`, `,"cuit":"20111111112"`} {
		a.post(ruta, cuerpo(malo)).quiere(t, 400)
	}
	a.post(ruta, fmt.Sprintf(`{"pin":%q,"pago_id":0}`, pinOK)).quiere(t, 400)
	a.post(ruta, strings.Replace(cuerpo(""), pinOK, "0000", 1)).quiere(t, 403)

	p := a.post(ruta, cuerpo(`,"receptor":{"doc_tipo":80,"doc_nro":"20111111112","condicion_iva":6}`)).quiere(t, 200)
	if s := string(p.cuerpo); !strings.Contains(s, `"monto_centavos":495000`) || !strings.Contains(s, `"repetida":false`) {
		t.Fatalf("respuesta = %s", s)
	}
	if n := a.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE pago_id = ? AND estado = 'PendienteCAE' AND doc_tipo = 80 AND doc_nro = '20111111112'`, pago); n != 1 {
		t.Fatalf("facturas nuevas = %d", n)
	}
	if s := string(a.post(ruta, cuerpo("")).quiere(t, 200).cuerpo); !strings.Contains(s, `"repetida":true`) {
		t.Fatalf("repetido = %s", s)
	}
}
