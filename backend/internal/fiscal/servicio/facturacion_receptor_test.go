// RN-09 RN-11 CP-07 CP-08 CP-35 CP-47 @PC-3 HU-08 (T-PC3-05, tanda 2b): el manejador de facturación copia el receptor de la
// venta al comprobante y verifica el tope congelado. Mismo entorno que facturacion_test.go (outbox real, reloj falso).
//
// Contrato fijado:
//
//	VentaFacturacionPedida suma "tope_centavos" (int64, opcional): ausente = evento viejo (99/"0"/5); 0 = tope apagado
//	(aplica el receptor si hay, nunca exige); >0 = un comprobante >= tope sin receptor no se crea (Warn sin documento) y los demás sí.
//	El receptor se lee de venta.receptor_doc_tipo/_doc_nro/_condicion_iva y se copia a doc_tipo/doc_nro/condicion_iva_receptor.
//	CobroCCFacturacionPedida: dec. 17 reemplazada por T-PC3-12 (facturacion_cobro_cc_receptor_test.go); acá solo el evento viejo.
package servicio_test

import (
	"strings"
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
)

const topeFx = 1_000_000_000 // $10.000.000

// conReceptor fija el receptor de una venta ya Confirmada. Los triggers de la 0021 impiden tocarlo fuera de EnCurso /
// EsperandoPago: se bajan solo en la base temporal de la prueba (el fixture nace Confirmada).
func (f *fz) conReceptor(venta int64, tipo int, nro string, cond int) {
	f.T.Helper()
	f.SQL(`DROP TRIGGER IF EXISTS venta_receptor_estado`)
	f.SQL(`UPDATE venta SET receptor_doc_tipo = ?, receptor_doc_nro = ?, receptor_condicion_iva = ? WHERE id = ?`, tipo, nro, cond, venta)
}

func exigirReceptor(t *testing.T, c cbte, tipo int, nro string, cond int) {
	t.Helper()
	if c.DocTipo != tipo || c.DocNro != nro || c.Condicion != cond {
		t.Errorf("receptor del comprobante %d = %d/%q/%d; quiero %d/%q/%d", c.ID, c.DocTipo, c.DocNro, c.Condicion, tipo, nro, cond)
	}
}

// RN-11: DNI y cond. 5; CUIT y cond. 6. Reentrega 2x = 1 fila. El comprobante ya guardado no cambia aunque la venta sí.
func TestFacturacion_ConReceptor(t *testing.T) {
	f := nuevoFz(t)
	v1 := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: cuitB})
	f.conReceptor(v1.ID, 96, "30123456", 5)
	v2 := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: topeFx, Cuit: cuitA})
	f.conReceptor(v2.ID, 80, cuitB, 6)

	tope := map[string]any{"tope_centavos": topeFx}
	f.pedirVenta(v1.ID, tope)
	f.procesar()
	f.pedirVenta(v2.ID, tope)
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 2 {
		t.Fatalf("comprobantes = %+v; quiero 2", cs)
	}
	exigirReceptor(t, cs[0], 96, "30123456", 5)
	exigirReceptor(t, cs[1], 80, cuitB, 6)
	if cs[1].Monto != topeFx {
		t.Errorf("monto = %d; quiero %d (igual al tope, con receptor)", cs[1].Monto, topeFx)
	}

	// Reentrega (al menos una vez): no duplica y no cambia el receptor, ni siquiera si la venta cambiara después.
	f.SQL(`UPDATE venta SET receptor_doc_nro = '27999888' WHERE id = ?`, v1.ID)
	f.pedirVenta(v1.ID, tope)
	f.procesar()
	cs = f.comprobantes()
	if len(cs) != 2 {
		t.Fatalf("tras reentrega = %+v; quiero 2 filas", cs)
	}
	exigirReceptor(t, cs[0], 96, "30123456", 5)
	f.exigirEmisionPorFila(cs)

	// El documento es dato personal: nunca al log.
	if l := f.Logs.String(); strings.Contains(l, "30123456") || strings.Contains(l, "27999888") {
		t.Errorf("el log contiene un documento del receptor")
	}
}

// RN-09, dec. 16: sobre el tope sin receptor ese comprobante no se crea (defecto: el worker solo verifica); los demás sí.
func TestFacturacion_ConReceptor_SobreTopeSinReceptor(t *testing.T) {
	f := nuevoFz(t)
	v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: topeFx, Cuit: cuitA},
		fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 500_000, Cuit: cuitB})
	ev := f.pedirVenta(v.ID, map[string]any{"tope_centavos": topeFx})
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 {
		t.Fatalf("comprobantes = %+v; quiero 1 (el de $500.000; el de $10.000.000 sin receptor no se crea)", cs)
	}
	exigirCbte(t, cs[0], v.ID, v.Pagos[1], cuitB, 500_000)
	if est, _, _ := f.estadoEvento(ev); est != "PROCESADO" {
		t.Errorf("evento %s; quiero PROCESADO", est)
	}
	if l := f.Logs.String(); !strings.Contains(l, `"venta_id"`) || !strings.Contains(l, `"pago_id"`) {
		t.Errorf("falta el Warn con venta_id y pago_id")
	}
}

// CP-07 y CP-35 de T-PC3-04 no cambian: sin receptor, con CUITs con rubros cargados (el worker no valida rubros) y con
// el tope congelado presente o ausente.
func TestFacturacion_ExistentesSinRubros(t *testing.T) {
	for nombre, extra := range map[string]map[string]any{
		"evento viejo, sin tope":  nil,
		"con tope 1.000.000.000":  {"tope_centavos": topeFx},
		"con tope apagado (cero)": {"tope_centavos": 0},
	} {
		t.Run(nombre, func(t *testing.T) {
			f := nuevoFz(t)
			f.SQL(`INSERT INTO cuit_rubro (cuit, rubro_id, created_at) SELECT ?, id, '2026-12-11T15:00:00.000Z' FROM rubro ORDER BY id LIMIT 1`, cuitB)

			// CP-07: $7.000 efectivo + $13.000 transferencia (CUIT B).
			v := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "EFECTIVO", Monto: 700_000},
				fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: cuitB})
			f.pedirVenta(v.ID, extra)
			f.procesar()
			// CP-35: QR A $8.000 + tarjeta B $12.000.
			w := f.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 800_000, Cuit: cuitA},
				fiscaltest.PagoFx{Medio: "TARJETA", Monto: 1_200_000, Cuit: cuitB})
			f.pedirVenta(w.ID, extra)
			f.procesar()

			cs := f.comprobantes()
			if len(cs) != 3 {
				t.Fatalf("comprobantes = %+v; quiero 3 (1 de CP-07 y 2 de CP-35)", cs)
			}
			exigirCbte(t, cs[0], v.ID, v.Pagos[1], cuitB, 1_300_000)
			exigirCbte(t, cs[1], w.ID, w.Pagos[0], cuitA, 800_000)
			exigirCbte(t, cs[2], w.ID, w.Pagos[1], cuitB, 1_200_000)
			f.exigirEmisionPorFila(cs)
		})
	}
}

// Dec. 17 (acotada por T-PC3-12): el cobro de cuenta (Alt+W) con un evento viejo (sin tope) sigue a 99/"0"/5.
func TestFacturacion_CobroCCSinCambios(t *testing.T) {
	f := nuevoFz(t)
	pago := f.NuevoPagoCC(cuitB, 500_000)
	f.imputarCC(pago, 500_000, 1)
	f.publicar(servicio.EventoCobroCCFacturacionPedida, map[string]any{"pago_id": pago})
	f.procesar()
	cs := f.comprobantes()
	if len(cs) != 1 {
		t.Fatalf("comprobantes = %+v; quiero 1", cs)
	}
	c := cs[0]
	if c.VentaID.Valid || c.PagoID.Int64 != pago || c.Cuit != cuitB || c.Monto != 500_000 || c.Estado != "PendienteCAE" {
		t.Errorf("comprobante %+v; quiero el cobro CC de $5.000 del CUIT B", c)
	}
	exigirReceptor(t, c, 99, "0", 5)
}
