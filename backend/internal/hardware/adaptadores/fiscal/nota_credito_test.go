// RF-38 RF-55 CP-11 11.1 propuesta 0032 @PC-3 (T-PC3-07, tanda 2): hardware y la Nota de Crédito C.
// FacturasDeVenta (ticket, P y reimpresión) ignora las NC: no las imprime ni las cuenta como pendientes ni como error.
// Factura(id) (botón de Alt+T) sí devuelve una NC con CAE, con tipo 13, su asociado y el QR de tipoCmp 13.
package fiscal_test

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
	hwdominio "pos/backend/internal/hardware/dominio"
)

// RF-38: el ticket y P no cambian aunque la venta tenga NC (con CAE, pendientes o con intentos).
func TestFacturasDeVentaIgnoraNC(t *testing.T) {
	x := nuevoFx(t)
	cid, venta := x.comprobante(fiscaltest.DatosComprobante{Monto: 495000})
	x.facturar(cid, 123)
	conCAE := x.NuevaNC(cid, 100000)
	x.Facturar(conCAE, 1)
	x.SQL(`UPDATE comprobante_fiscal SET estado = 'ConNCParcial' WHERE id = ?`, cid)
	pendiente := x.NuevaNC(cid, 50000)
	x.SQL(`UPDATE comprobante_fiscal SET intentos = 3 WHERE id = ?`, pendiente) // una NC incierta no es «error del ticket»

	// Una NC con su evento de emisión en ERROR y otra con número sin CAE e intentos > 0 (incierta): ninguna es
	// «falla del ticket» ni cuenta como pendiente.
	x.publicar("ComprobanteEmisionPedida", map[string]int64{"comprobante_id": pendiente})
	x.SQL(`UPDATE outbox SET estado = 'ERROR', intentos = 5, ultimo_error = 'arca_no_disponible'
		WHERE evento = 'ComprobanteEmisionPedida' AND json_extract(payload_json, '$.comprobante_id') = ?`, pendiente)
	incierta := x.NuevaNC(cid, 10000)
	x.SQL(`UPDATE comprobante_fiscal SET numero = 9, fecha_cbte = '2026-12-05', intentos = 2 WHERE id = ?`, incierta)

	r, err := x.f.FacturasDeVenta(t.Context(), venta, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Resuelta || r.Pendientes != 0 || r.ConError {
		t.Errorf("FacturasDeVenta = %+v; quiero resuelta, 0 pendientes y sin error (las NC no cuentan)", r)
	}
	if len(r.Facturas) != 1 || r.Facturas[0].ComprobanteID != cid || r.Facturas[0].Datos.TipoCbte == 13 {
		t.Errorf("facturas = %+v; quiero solo la Factura C %d", r.Facturas, cid)
	}
}

// RF-38 11.1: Factura(nc) arma la NC con el asociado y el QR de tipoCmp 13; sin CAE, ErrFacturaSinCAE.
func TestFacturaDeUnaNC(t *testing.T) {
	x := nuevoFx(t)
	cid, venta := x.comprobante(fiscaltest.DatosComprobante{Monto: 495000, DocTipo: 96, DocNro: 30123456})
	x.facturar(cid, 124) // Factura Nº 00002-00000124 del 2026-12-05
	nc := x.NuevaNC(cid, 120000)
	if _, err := x.f.Factura(t.Context(), nc); !errors.Is(err, hwdominio.ErrFacturaSinCAE) {
		t.Fatalf("Factura de una NC sin CAE: %v; quiero ErrFacturaSinCAE", err)
	}
	x.Facturar(nc, 7)

	fi, err := x.f.Factura(t.Context(), nc)
	if err != nil {
		t.Fatalf("Factura(NC): %v", err)
	}
	d := fi.Datos
	if fi.ComprobanteID != nc || d.TipoCbte != 13 || d.Numero != 7 || d.PuntoVenta != 2 || d.MontoCentavos != 120000 ||
		d.DocTipo != 96 || d.DocNro != 30123456 || d.CondicionIVAID != 5 || d.CUIT != fiscaltest.CuitA || d.CAE == "" {
		t.Errorf("datos de la NC = %+v", d)
	}
	if d.Asociado == nil || *d.Asociado != (hwdominio.AsociadoFactura{TipoCbte: 11, PuntoVenta: 2, Numero: 124}) {
		t.Errorf("asociado = %+v; quiero Factura C Nº 00002-00000124", d.Asociado)
	}
	var ticket int64
	if err := x.Base.Lector().QueryRowContext(t.Context(), `SELECT numero_ticket FROM venta WHERE id = ?`, venta).Scan(&ticket); err != nil {
		t.Fatal(err)
	}
	if d.NumeroTicket != ticket {
		t.Errorf("Según ticket Nº %d; quiero %d", d.NumeroTicket, ticket)
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(d.URLQR, "https://www.arca.gob.ar/fe/qr/?p="))
	if err != nil || !strings.Contains(string(b), `"tipoCmp":13`) || !strings.Contains(string(b), `"nroCmp":7`) || !strings.Contains(string(b), `"importe":1200.00`) {
		t.Errorf("QR = %s (%v); quiero tipoCmp 13, nroCmp 7, importe 1200.00", b, err)
	}
	ls, err := hwdominio.ComponerFactura(d, 42)
	if err != nil {
		t.Fatalf("ComponerFactura: %v", err)
	}
	txt := ""
	for _, l := range ls {
		txt += l.Texto + "\n"
	}
	for _, q := range []string{"NOTA DE CRÉDITO C", "Cód. 013", "Asoc. Factura C Nº 00002-00000124"} {
		if !strings.Contains(txt, q) {
			t.Errorf("la NC impresa no dice %q:\n%s", q, txt)
		}
	}
}
