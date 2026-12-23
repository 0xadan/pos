// RF-80, RN-23, ADR 0100: nombre y medio de un cobro, quién lo marcó, la venta con otro monto y el pago ya anotado.
package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
)

func TestCobrosRecibidos_DatosParaLaPantalla(t *testing.T) {
	e := nuevoEntornoCobros(t)
	ahora := e.reloj.Ahora()
	if _, err := e.base.Escritor().ExecContext(e.ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
	qr := ingresoCVU(7001, 43_000, ahora.Add(-time.Minute))
	qr.TipoPago, qr.MedioPago, qr.Operacion = "account_money", "", "regular_payment"
	qr.NombrePagador, qr.Medio = "Laura M.", dominio.MedioCobroQR
	e.mpPagos.pagos = []dominio.PagoMP{qr}
	e.pagoManual(901, 901, 1279, 45_000, time.Time{}) // cobrada a mano con otro monto

	c := e.consultar()["7001"]
	if c.NombrePagador != "Laura M." || c.Medio != "qr" {
		t.Errorf("nombre y medio = (%q, %q)", c.NombrePagador, c.Medio)
	}
	if c.MotivoARevisar != dominio.MotivoMontoDistintoVenta || c.VentaSugerida == nil || *c.VentaSugerida != 1279 {
		t.Errorf("motivo = %q, venta %v; quiero monto_distinto_venta de la 1279", c.MotivoARevisar, c.VentaSugerida)
	}

	got, err := e.svc.MarcarNoEsVenta(e.ctx, c.ID)
	if err != nil || got.MarcadoPor == "" {
		t.Errorf("marcado por = (%q, %v); quiero el nombre de quien lo marcó", got.MarcadoPor, err)
	}

	e.pagoManual(902, 902, 1280, 80_000, time.Time{})
	x := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "7002", 80_000, ahora)
	lista, _, err := e.svc.ListarCobrosRecibidos(e.ctx, 0, "", 50)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range lista {
		if l.ID != x {
			continue
		}
		if l.MotivoARevisar != dominio.MotivoPagoAnotado || l.PagoAnotado == nil || l.PagoAnotado.Monto != 80_000 {
			t.Errorf("pago anotado = (%q, %+v)", l.MotivoARevisar, l.PagoAnotado)
		}
		return
	}
	t.Error("no está el cobro 7002")
}
