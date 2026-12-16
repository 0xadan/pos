// RF-10 RN-01 RN-16 CP-47 @PC-3 (T-PC3-04): mutantes de facturación que no se detectaban.
package servicio_test

import (
	"encoding/json"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
)

// Un comprobante C que T-PC3-08 descartó no se recrea cuando se reentrega el evento.
func TestFacturacion_Reentrega_C_TrasDescartado(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "EFECTIVO", Monto: 700_000})
	extra := map[string]any{"facturar_manual": true, "cuit_factura": cuitA}
	f.pedirVenta(v.ID, extra)
	f.procesar()
	f.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA'`)
	f.SQL(`UPDATE comprobante_fiscal SET estado = 'Descartado'`)
	f.pedirVenta(v.ID, extra)
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 || cs[0].Estado != "Descartado" {
		t.Fatalf("comprobantes = %+v; quiero solo el C descartado, sin recrear", cs)
	}
}

// Si entre la lectura y el cierre del evento un CUIT pierde el punto de venta, el cierre falla (se reintenta) y no
// crea nada.
func TestFacturacion_PuntoVentaCambia_EntreLecturaYCierre(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 800_000, Cuit: cuitA})
	payload, _ := json.Marshal(map[string]any{"venta_id": v.ID, "politica": "digitales", "facturar_manual": false})
	m := servicio.NuevoManejadorFacturacion(f.Base, mustPolitica(t), f.o, f.Reloj)
	res, err := m.Manejar(f.Ctx, outbox.Evento{Tipo: servicio.EventoVentaFacturacionPedida, Payload: payload})
	if err != nil || res.Aplicar == nil {
		t.Fatalf("Manejar = (%+v, %v)", res, err)
	}
	f.SinPuntoVenta(cuitA)
	err = f.Base.EnTransaccion(f.Ctx, func(tx db.Ejecutor) error { return res.Aplicar(f.Ctx, tx) })
	if err == nil || !strings.Contains(err.Error(), "perdió el punto de venta") {
		t.Fatalf("Aplicar = %v; quiero error por el punto de venta perdido", err)
	}
	if cs := f.comprobantes(); len(cs) != 0 {
		t.Fatalf("comprobantes = %+v; quiero 0", cs)
	}
}

// CP-47: abono mixto, 300.000 imputados a un CARGO sin facturar y 200.000 a saldo inicial (no facturable): el
// comprobante es por lo facturable (300.000), no por el monto del abono (500.000).
func TestCobroCC_AbonoMixto_FacturaSoloLoFacturable(t *testing.T) {
	f := nuevoFz(t)
	pago := f.NuevoPagoCC(cuitB, 500_000)
	f.imputarCC(pago, 300_000, 1)
	f.imputarCC(pago, 200_000, 0)
	f.publicar(servicio.EventoCobroCCFacturacionPedida, map[string]any{"pago_id": pago})
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 || cs[0].Monto != 300_000 {
		t.Fatalf("comprobantes = %+v; quiero uno de 300000", cs)
	}
}

// Un C sin CUIT no se cierra en silencio (el fiado ya nació facturado = 1): el evento falla y reintenta.
func TestFacturacion_C_SinCuit_Reintenta(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "FIADO", Monto: 500_000})
	ev := f.pedirVenta(v.ID, map[string]any{"facturar_manual": true, "cuit_factura": ""})
	f.procesar()
	if est, _, intentos := f.estadoEvento(ev); est == "PROCESADO" || intentos != 1 {
		t.Errorf("evento (%s, %d intentos); quiero sin cerrar y 1 intento", est, intentos)
	}
}

// Un CUIT que no está dado de alta es un error claro, no «falta el punto de venta».
func TestFacturacion_CuitInexistente_Error(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "EFECTIVO", Monto: 500_000})
	ev := f.pedirVenta(v.ID, map[string]any{"facturar_manual": true, "cuit_factura": "20999999991"})
	f.procesar()
	if est, _, intentos := f.estadoEvento(ev); est == "PROCESADO" || intentos != 1 {
		t.Errorf("evento (%s, %d intentos); quiero sin cerrar y 1 intento", est, intentos)
	}
}

func mustPolitica(t *testing.T) dominio.PoliticaFacturacion {
	t.Helper()
	p, err := dominio.NuevaPolitica("digitales")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// T-PC3-04 R7 (H13): un pago digital de una cuenta sin CUIT deja un único Warn, aunque el evento se reintente cada 5 min.
func TestFacturacion_PagoSinCuit_UnSoloWarn(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 800_000, Cuit: ""},
		fiscaltest.PagoFx{Medio: "TARJETA", Monto: 1_200_000, Cuit: cuitB})
	f.SinPuntoVenta(cuitB)
	f.pedirVenta(v.ID, nil)
	f.procesar()
	for i := 0; i < 3; i++ {
		f.Reloj.Avanzar(servicio.EsperaPuntoVentaFaltante)
		f.procesar()
	}
	if n := strings.Count(f.Logs.String(), "el comprobante no tiene CUIT"); n != 1 {
		t.Errorf("avisos de pago sin CUIT = %d; quiero 1\nlogs: %s", n, f.Logs)
	}
}
