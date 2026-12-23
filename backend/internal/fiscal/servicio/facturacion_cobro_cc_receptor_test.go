// RN-09 RN-11 CP-08 CP-47 @PC-3 HU-08 (T-PC3-12, tanda fiscal): el manejador de CobroCCFacturacionPedida copia el receptor del
// movimiento_cc del abono al comprobante y verifica el tope que viaja en el evento. Mismo entorno que facturacion_test.go.
//
// Contrato fijado:
//
//	CobroCCFacturacionPedida {pago_id, tope_centavos?}: ausente = evento viejo (99/"0"/5); 0 = apagado; > 0 = facturable >= tope
//	sin receptor guardado -> no se crea comprobante, sin error ni reintento, Warn con pago_id (sin documento); el evento queda
//	PROCESADO y una 2.ª entrega tampoco crea. El receptor se lee de movimiento_cc.receptor_* por pago.movimiento_cc_id.
package servicio_test

import (
	"strings"
	"testing"

	"pos/backend/internal/fiscal/servicio"
)

const (
	topeCCFx = 500_000
	dniCCFx  = "30123456"
)

// conReceptorCC fija el receptor del abono del pago. El trigger de inmutabilidad (0022) lo impide fuera del INSERT: se baja
// solo en la base temporal de la prueba (el fixture crea el movimiento sin receptor).
func (f *fz) conReceptorCC(pago int64, tipo int, nro string, cond int) {
	f.T.Helper()
	f.SQL(`DROP TRIGGER IF EXISTS movimiento_cc_inmutable`)
	f.SQL(`UPDATE movimiento_cc SET receptor_doc_tipo = ?, receptor_doc_nro = ?, receptor_condicion_iva = ?
		WHERE id = (SELECT movimiento_cc_id FROM pago WHERE id = ?)`, tipo, nro, cond, pago)
}

func (f *fz) pedirCC(pago int64, tope any) int64 {
	f.T.Helper()
	p := map[string]any{"pago_id": pago}
	if tope != nil {
		p["tope_centavos"] = tope
	}
	return f.publicar(servicio.EventoCobroCCFacturacionPedida, p)
}

func (f *fz) cobroCC(monto int64) int64 {
	f.T.Helper()
	pago := f.NuevoPagoCC(cuitB, 800_000)
	f.imputarCC(pago, monto, 1)
	return pago
}

// RN-11: el comprobante lleva el receptor del cobro; 2 entregas = 1 fila y el receptor no cambia.
func TestPlanCC_ConReceptor_ComprobanteLoLleva(t *testing.T) {
	f := nuevoFz(t)
	pago := f.cobroCC(topeCCFx)
	f.conReceptorCC(pago, 96, dniCCFx, 5)
	f.pedirCC(pago, topeCCFx)
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 {
		t.Fatalf("comprobantes = %+v; quiero 1", cs)
	}
	c := cs[0]
	if c.VentaID.Valid || c.PagoID.Int64 != pago || c.Cuit != cuitB || c.Monto != topeCCFx || c.Estado != "PendienteCAE" {
		t.Errorf("comprobante %+v; quiero el cobro CC de $5.000 del CUIT B", c)
	}
	exigirReceptor(t, c, 96, dniCCFx, 5)
	f.exigirEmisionPorFila(cs)
	if l := f.Logs.String(); strings.Contains(l, dniCCFx) {
		t.Errorf("el log contiene el documento")
	}
}

// RN-11: con CUIT y condición 6.
func TestPlanCC_ConReceptorCUIT(t *testing.T) {
	f := nuevoFz(t)
	pago := f.cobroCC(800_000)
	f.conReceptorCC(pago, 80, cuitA, 6)
	f.pedirCC(pago, topeCCFx)
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 {
		t.Fatalf("comprobantes = %+v; quiero 1", cs)
	}
	exigirReceptor(t, cs[0], 80, cuitA, 6)
}

// Compat. (ADR 0041, dec. 10): un evento viejo (sin tope) y un cobro sin receptor van a 99/"0"/5 como hoy, sin Warn.
func TestPlanCC_SinTope_EventoViejo_Va99_0_5(t *testing.T) {
	f := nuevoFz(t)
	pago := f.cobroCC(800_000) // por encima de cualquier tope: el evento viejo no lo conoce
	f.pedirCC(pago, nil)
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 {
		t.Fatalf("comprobantes = %+v; quiero 1", cs)
	}
	exigirReceptor(t, cs[0], 99, "0", 5)
	if strings.Contains(f.Logs.String(), `"level":"WARN"`) {
		t.Errorf("hay un Warn en un evento viejo: %s", f.Logs)
	}
}

// RN-09: tope > 0, facturable >= tope y sin receptor guardado: no se crea, sin error, Warn con pago_id; la 2.ª entrega tampoco.
func TestPlanCC_TopeSinReceptor_NoCreaYAvisa(t *testing.T) {
	f := nuevoFz(t)
	pago := f.cobroCC(topeCCFx)
	ev := f.pedirCC(pago, topeCCFx)
	f.procesar()
	if cs := f.comprobantes(); len(cs) != 0 {
		t.Fatalf("comprobantes = %+v; quiero ninguno", cs)
	}
	if est, _, intentos := f.estadoEvento(ev); est != "PROCESADO" || intentos != 1 {
		t.Errorf("evento (%s, %d intentos); quiero PROCESADO al primer intento (sin reintentos)", est, intentos)
	}
	l := f.Logs.String()
	if !strings.Contains(l, `"level":"WARN"`) || !strings.Contains(l, `"pago_id"`) {
		t.Errorf("falta el Warn con pago_id: %s", l)
	}
	if n := strings.Count(l, "sin receptor sobre el tope"); n != 1 {
		t.Errorf("Warn por entrega = %d; quiero 1: %s", n, l)
	}
	f.pedirCC(pago, topeCCFx) // 2.ª entrega
	f.procesar()
	if cs := f.comprobantes(); len(cs) != 0 {
		t.Errorf("tras la 2.ª entrega: %+v; quiero ninguno", cs)
	}
}

// RN-09: tope_centavos 0 (apagado) y ausente (evento viejo) dan 99/0/5, pero son distintos en el JSON del evento: un receptor
// guardado se usa con tope 0, y un tope > 0 menor al facturable sin receptor omite.
func TestPlanCC_Tope0_vs_Ausente(t *testing.T) {
	f := nuevoFz(t)
	p0 := f.cobroCC(800_000)
	p1 := f.cobroCC(800_000)
	f.pedirCC(p0, 0)
	f.pedirCC(p1, nil)
	f.procesar()
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 2 {
		t.Fatalf("comprobantes = %+v; quiero 2 (tope 0 y evento viejo)", cs)
	}
	for _, c := range cs {
		exigirReceptor(t, c, 99, "0", 5)
	}
	// Con receptor guardado y tope 0 se usa (ADR 0041 #8).
	f2 := nuevoFz(t)
	p := f2.cobroCC(800_000)
	f2.conReceptorCC(p, 96, dniCCFx, 5)
	f2.pedirCC(p, 0)
	f2.procesar()
	if cs := f2.comprobantes(); len(cs) != 1 {
		t.Fatalf("comprobantes = %+v; quiero 1", cs)
	} else {
		exigirReceptor(t, cs[0], 96, dniCCFx, 5)
	}
}

// CP-47: facturable bajo el tope, sin receptor: 99/0/5 y sin Warn.
func TestPlanCC_TopeBajo_99_0_5(t *testing.T) {
	f := nuevoFz(t)
	pago := f.cobroCC(topeCCFx - 1)
	f.pedirCC(pago, topeCCFx)
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 {
		t.Fatalf("comprobantes = %+v; quiero 1", cs)
	}
	exigirReceptor(t, cs[0], 99, "0", 5)
	if cs[0].Monto != topeCCFx-1 {
		t.Errorf("monto = %d; quiero %d", cs[0].Monto, topeCCFx-1)
	}
}

// Idempotencia (al menos una vez): dos entregas = un comprobante y el receptor no cambia aunque el movimiento cambiara.
func TestManejadorCC_Idempotente_DosEntregasUnComprobante(t *testing.T) {
	f := nuevoFz(t)
	pago := f.cobroCC(topeCCFx)
	f.conReceptorCC(pago, 96, dniCCFx, 5)
	f.pedirCC(pago, topeCCFx)
	f.procesar()
	f.SQL(`UPDATE movimiento_cc SET receptor_doc_nro = '27999888' WHERE id = (SELECT movimiento_cc_id FROM pago WHERE id = ?)`, pago)
	f.pedirCC(pago, topeCCFx)
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 {
		t.Fatalf("comprobantes = %+v; quiero 1", cs)
	}
	exigirReceptor(t, cs[0], 96, dniCCFx, 5)
	f.exigirEmisionPorFila(cs)
}

// RN-23.3, RN-04, ADR 0040 (desvío 10): si el ingreso de Mercado Pago del cobro de cuenta ya salió con factura, el
// evento de Alt+W no emite otra por la misma plata.
func TestPlanCC_CobroRecibidoYaFacturado_NoFacturaDeNuevo(t *testing.T) {
	f := nuevoFz(t)
	pago := f.cobroCC(800_000)
	f.CobroRecibidoFacturado(pago, cuitB)
	ev := f.pedirCC(pago, nil)
	f.procesar()
	if n := f.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 11`); n != 1 {
		t.Errorf("facturas = %d; quiero 1 (la del cobro recibido)", n)
	}
	if em := f.emisiones(); len(em) != 0 {
		t.Errorf("emisiones = %v; quiero 0", em)
	}
	if est, _, _ := f.estadoEvento(ev); est != "PROCESADO" {
		t.Errorf("evento %s; quiero PROCESADO", est)
	}
}

// RF-21 ADR 0096: el efectivo con factura pedida sale con el CUIT elegido, una sola vez.
func TestPlanCC_EfectivoConFacturaPedida(t *testing.T) {
	f := nuevoFz(t)
	pago := f.NuevoPagoCCEfectivo(cuitB, 800_000)
	f.imputarCC(pago, 400_000, 1)
	f.pedirCC(pago, topeCCFx)
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 || cs[0].Monto != 400_000 || cs[0].Cuit != cuitB {
		t.Fatalf("comprobantes = %+v; quiero una factura de $4.000 del CUIT %s", cs, cuitB)
	}
	f.pedirCC(pago, topeCCFx)
	f.procesar()
	if len(f.comprobantes()) != 1 {
		t.Error("la segunda entrega no duplica")
	}
}
