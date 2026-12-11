// RF-10 RN-01 RN-04 RN-16 RN-23 CP-07 CP-35 @PC-3 HU-08 (T-PC3-04, tanda 1): política de facturación por pago.
// Importes en centavos ($13.000 = 1.300.000). Los CUIT son los de fiscaltest (dígito verificador válido).
package dominio_test

import (
	"reflect"
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/dinero"
)

const (
	cuitA = "20123456786"
	cuitB = "27123456780"
)

var consumidorFinal = dominio.Receptor{DocTipo: 99, DocNro: "0", CondicionIVA: 5}

func politica(t *testing.T) dominio.PoliticaFacturacion {
	t.Helper()
	p, err := dominio.NuevaPolitica("digitales")
	if err != nil || p == nil {
		t.Fatalf(`NuevaPolitica("digitales") = (%v, %v); quiero la política RN-01`, p, err)
	}
	return p
}

func pago(id int64, medio string, monto int64, cuit string) dominio.PagoAFacturar {
	return dominio.PagoAFacturar{ID: id, Medio: medio, MontoCentavos: dinero.Centavos(monto), CuitCuenta: cuit}
}

func exigir(t *testing.T, got, quiero []dominio.ComprobanteAPedir) {
	t.Helper()
	if len(got) == 0 && len(quiero) == 0 {
		return
	}
	if !reflect.DeepEqual(got, quiero) {
		t.Fatalf("comprobantes = %+v\nquiero       %+v", got, quiero)
	}
}

// CP-07: $7.000 efectivo + $13.000 transferencia (cuenta CUIT B) -> una Factura C de $13.000.
func TestPoliticaDigitales_CP07(t *testing.T) {
	got := politica(t).Decidir(dominio.VentaAFacturar{VentaID: 9, Pagos: []dominio.PagoAFacturar{
		pago(1, "EFECTIVO", 700_000, ""), pago(2, "TRANSFERENCIA", 1_300_000, cuitB)}})
	exigir(t, got, []dominio.ComprobanteAPedir{
		{VentaID: 9, PagoID: 2, CUIT: cuitB, MontoCentavos: 1_300_000, Receptor: consumidorFinal}})
}

// CP-35: QR cuenta A $8.000 + tarjeta cuenta CUIT B $12.000 -> dos facturas; suma $20.000.
func TestPoliticaDigitales_CP35(t *testing.T) {
	got := politica(t).Decidir(dominio.VentaAFacturar{VentaID: 9, Pagos: []dominio.PagoAFacturar{
		pago(1, "QR", 800_000, cuitA), pago(2, "TARJETA", 1_200_000, cuitB)}})
	exigir(t, got, []dominio.ComprobanteAPedir{
		{VentaID: 9, PagoID: 1, CUIT: cuitA, MontoCentavos: 800_000, Receptor: consumidorFinal},
		{VentaID: 9, PagoID: 2, CUIT: cuitB, MontoCentavos: 1_200_000, Receptor: consumidorFinal}})
}

// RN-04: tarjeta en 3 cuotas, base $10.000 + recargo $1.000 (valores del fixture): el pago ya trae $11.000
// y la factura sale por $11.000, no por la base.
func TestPoliticaDigitales_MontoConRecargo_RN04(t *testing.T) {
	got := politica(t).Decidir(dominio.VentaAFacturar{VentaID: 9, Pagos: []dominio.PagoAFacturar{
		pago(1, "TARJETA", 1_100_000, cuitA)}})
	exigir(t, got, []dominio.ComprobanteAPedir{
		{VentaID: 9, PagoID: 1, CUIT: cuitA, MontoCentavos: 1_100_000, Receptor: consumidorFinal}})
}

// RN-01 con C: venta $7.000 pagada con billete de $10.000: pago.monto = 700.000 (neto de vuelto) ->
// comprobante aparte sin pago, por 700.000 (nunca 1.000.000), con el CUIT elegido y Consumidor Final.
func TestPoliticaDigitales_CEfectivoNetoDeVuelto(t *testing.T) {
	got := politica(t).Decidir(dominio.VentaAFacturar{VentaID: 9, FacturarManual: true, CuitFactura: cuitA,
		Pagos: []dominio.PagoAFacturar{pago(1, "EFECTIVO", 700_000, "")}})
	exigir(t, got, []dominio.ComprobanteAPedir{
		{VentaID: 9, PagoID: 0, CUIT: cuitA, MontoCentavos: 700_000, Receptor: consumidorFinal}})
}

// RN-01 con C: fiado $5.000 + efectivo $2.000 + QR $3.000 -> C por $7.000 (CUIT elegido, A) y el QR por $3.000
// con el CUIT de su cuenta (B). El comprobante C va primero.
func TestPoliticaDigitales_CFiadoYMixto(t *testing.T) {
	got := politica(t).Decidir(dominio.VentaAFacturar{VentaID: 9, FacturarManual: true, CuitFactura: cuitA,
		Pagos: []dominio.PagoAFacturar{
			pago(1, "FIADO", 500_000, ""), pago(2, "EFECTIVO", 200_000, ""), pago(3, "QR", 300_000, cuitB)}})
	exigir(t, got, []dominio.ComprobanteAPedir{
		{VentaID: 9, PagoID: 3, CUIT: cuitB, MontoCentavos: 300_000, Receptor: consumidorFinal},
		{VentaID: 9, PagoID: 0, CUIT: cuitA, MontoCentavos: 700_000, Receptor: consumidorFinal}})
}

// RN-01: sin C, efectivo $7.000 + fiado $3.000 no generan comprobantes.
func TestPoliticaDigitales_SinCNoFacturaEfectivoNiFiado(t *testing.T) {
	got := politica(t).Decidir(dominio.VentaAFacturar{VentaID: 9, Pagos: []dominio.PagoAFacturar{
		pago(1, "EFECTIVO", 700_000, ""), pago(2, "FIADO", 300_000, "")}})
	exigir(t, got, nil)
}

// RN-16: QR en cuenta del CUIT B con cuit_factura = A: la factura del QR sale con B, nunca con el sugerido.
func TestPoliticaDigitales_CuitDeLaCuentaNoElSugerido_RN16(t *testing.T) {
	got := politica(t).Decidir(dominio.VentaAFacturar{VentaID: 9, FacturarManual: true, CuitFactura: cuitA,
		Pagos: []dominio.PagoAFacturar{pago(1, "QR", 1_300_000, cuitB)}})
	exigir(t, got, []dominio.ComprobanteAPedir{
		{VentaID: 9, PagoID: 1, CUIT: cuitB, MontoCentavos: 1_300_000, Receptor: consumidorFinal}})
}

// RN-23.3: un pago vinculado a un cobro recibido que ya tiene comprobante no se factura de nuevo.
func TestPoliticaDigitales_CobroRecibidoYaFacturado(t *testing.T) {
	p := pago(1, "TRANSFERENCIA", 1_300_000, cuitB)
	p.CobroRecibidoFacturado = true
	got := politica(t).Decidir(dominio.VentaAFacturar{VentaID: 9, Pagos: []dominio.PagoAFacturar{p}})
	exigir(t, got, nil)
}

// RN-01: cobro digital de cuenta corriente: factura solo lo facturable imputado; 0 = nada; 5.000 con el CUIT de la cuenta.
func TestPoliticaDigitales_DecidirCC_CP47(t *testing.T) {
	pol := politica(t)
	got := pol.DecidirCC(dominio.PagoCC{PagoID: 4, CuitCuenta: cuitB}, 500_000)
	quiero := &dominio.ComprobanteAPedir{PagoID: 4, CUIT: cuitB, MontoCentavos: 500_000, Receptor: consumidorFinal}
	if !reflect.DeepEqual(got, quiero) {
		t.Fatalf("DecidirCC = %+v; quiero %+v (sin venta, por lo facturable)", got, quiero)
	}
	if nada := pol.DecidirCC(dominio.PagoCC{PagoID: 4, CuitCuenta: cuitB}, 0); nada != nil {
		t.Fatalf("DecidirCC con facturable 0 = %+v; quiero nil", nada)
	}
}

// Decisión 5: la clave "digitales" existe; otra clave no arranca.
func TestNuevaPolitica_ClaveDesconocida(t *testing.T) {
	if p, err := dominio.NuevaPolitica("digitales"); err != nil || p == nil {
		t.Fatalf(`"digitales" = (%v, %v); quiero la política`, p, err)
	}
	if p, err := dominio.NuevaPolitica("otra"); err == nil || p != nil {
		t.Fatalf(`"otra" = (%v, %v); quiero error`, p, err)
	}
}
