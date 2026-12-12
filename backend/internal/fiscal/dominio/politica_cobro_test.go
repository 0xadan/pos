// RF-81 RN-16 RN-23.5 CP-48 @PC-3 HU-08 (T-PC3-11, tanda 1): DecidirCobroRecibido.
//
// Símbolos nuevos (fiscal/dominio):
//
//	type CobroRecibidoAFacturar struct{ CobroID int64; CuitCuenta string; MontoCentavos dinero.Centavos }
//	func DecidirCobroRecibido(c CobroRecibidoAFacturar) ComprobanteAPedir
//	ComprobanteAPedir suma el campo CobroRecibidoID int64 (VentaID y PagoID quedan en 0).
//	const CierreOmitidoPausa, CierreOmitidoCobro string // códigos fijos de cierre del evento (sin datos de terceros)
package dominio_test

import (
	"testing"

	"pos/backend/internal/fiscal/dominio"
)

func TestDecidirCobroRecibido(t *testing.T) {
	got := dominio.DecidirCobroRecibido(dominio.CobroRecibidoAFacturar{CobroID: 7, CuitCuenta: cuitB, MontoCentavos: 1_300_000})
	quiero := dominio.ComprobanteAPedir{CobroRecibidoID: 7, CUIT: cuitB, MontoCentavos: 1_300_000,
		Receptor: dominio.Receptor{DocTipo: 99, DocNro: "0", CondicionIVA: 5}}
	if got != quiero {
		t.Errorf("DecidirCobroRecibido = %+v; quiero %+v (C a Consumidor Final, CUIT de la cuenta, monto exacto)", got, quiero)
	}
	if got.VentaID != 0 || got.PagoID != 0 {
		t.Errorf("el cobro recibido no lleva venta ni pago: %+v", got)
	}
	if dominio.CierreOmitidoPausa == "" || dominio.CierreOmitidoCobro == "" || dominio.CierreOmitidoPausa == dominio.CierreOmitidoCobro {
		t.Errorf("cierres = %q / %q; quiero dos códigos fijos distintos", dominio.CierreOmitidoPausa, dominio.CierreOmitidoCobro)
	}
}
