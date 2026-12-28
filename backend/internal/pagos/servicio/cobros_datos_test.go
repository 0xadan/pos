// RF-80, RN-23, ADR 0100: nombre y medio de un cobro, quién lo marcó, la venta con otro monto y el pago ya anotado.
package servicio_test

import (
	"slices"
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

	got, err := e.svc.MarcarNoEsVenta(e.ctx, c.ID, "")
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

// RF-80, RN-23, ADR 0114: lo que espera una decisión viene siempre, aunque haya más cobros nuevos que el límite.
func TestCobrosRecibidos_LosPendientesViejosNoSeCaen(t *testing.T) {
	e := nuevoEntornoCobros(t)
	ahora := e.reloj.Ahora()
	if _, err := e.base.Escritor().ExecContext(e.ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
	tipo, viejo := dominio.TipoCobroTransferenciaCVU, ahora.Add(-96*time.Hour)
	revisar := e.cobroEn(dominio.CobroRecibidoARevisar, tipo, "7101", 10_100, viejo)
	recibido := e.cobroEn(dominio.CobroRecibidoRecibido, tipo, "7102", 10_200, viejo)
	e.cobroEn(dominio.CobroRecibidoNoEsVenta, tipo, "7103", 10_300, viejo)
	conVenta := e.cobroEn(dominio.CobroRecibidoARevisar, tipo, "7104", 10_400, viejo)
	if _, err := e.base.Escritor().ExecContext(e.ctx, "UPDATE cobro_recibido SET pago_id = 1 WHERE id = ?", conVenta); err != nil {
		t.Fatal(err)
	}
	// Con la misma fecha que el último que entra en el límite: ni falta ni se repite.
	empatado := e.cobroEn(dominio.CobroRecibidoARevisar, tipo, "7105", 10_500, ahora.Add(-time.Hour))
	nuevo1 := e.cobroEn(dominio.CobroRecibidoARevisar, tipo, "7106", 10_600, ahora.Add(-time.Hour))
	nuevo2 := e.cobroEn(dominio.CobroRecibidoNoEsVenta, tipo, "7107", 10_700, ahora)

	listar := func(cuenta int64, estado dominio.EstadoCobroRecibido) []int64 {
		t.Helper()
		lista, _, err := e.svc.ListarCobrosRecibidos(e.ctx, cuenta, estado, 2)
		if err != nil {
			t.Fatal(err)
		}
		var ids []int64
		for _, c := range lista {
			ids = append(ids, c.ID)
			if c.Estado == dominio.CobroRecibidoARevisar && c.MotivoARevisar == "" {
				t.Errorf("el cobro %d vino sin motivo", c.ID)
			}
		}
		return ids
	}
	quiero := []int64{nuevo2, nuevo1, empatado, recibido, revisar}
	if ids := listar(0, ""); !slices.Equal(ids, quiero) {
		t.Errorf("lista = %v; quiero %v", ids, quiero)
	}
	if ids := listar(e.cuentaMP, ""); !slices.Equal(ids, quiero) {
		t.Errorf("lista de la cuenta = %v; quiero %v", ids, quiero)
	}
	if ids := listar(e.cuentaMP+1000, ""); len(ids) != 0 {
		t.Errorf("lista de otra cuenta = %v; quiero vacía", ids)
	}
	if ids := listar(0, dominio.CobroRecibidoARevisar); len(ids) != 2 {
		t.Errorf("con un estado pedido el límite manda: %v", ids)
	}
}
