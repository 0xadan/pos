// T-PC2-07, F4 ronda 1 de revisión: pruebas de los hallazgos 7, 8, 9 (QR), 10 y 11.
// Sin red (mpOrdenes falso), reloj falso y SQLite temporal.
package servicio_test

import (
	"encoding/json"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
)

// RN-12, RF-06, CP-22 @PC-2, hallazgo 7: el tramo parcial de una venta mixta cuyo processed trae un pago
// ya usado en otra venta no se aprueba: queda Timeout con Revisar, auditado una vez, sin PAGO ni outbox nuevos.
func TestCobroParcial_PagoYaUsadoEnOtraVenta_RN12_Hallazgo7(t *testing.T) {
	e := nuevoEntornoQR(t)
	a, _ := e.vender() // venta A: QR de $4.950 con PAY1
	e.aprobarTramo("PAY1")
	e.quieroEstados(a.ID, "Confirmada/Aprobado")
	pagos, outbox := e.contar("SELECT count(*) FROM pago"), e.contar("SELECT count(*) FROM outbox")
	if pagos != 1 || outbox != 1 {
		t.Fatalf("venta A: pagos=%d outbox=%d; quiero 1 y 1", pagos, outbox)
	}

	b := e.escanear("7791111111111", 1)
	e.iniciarQR(e.cuenta, 200_000) // venta B: tramo parcial de $2.000
	e.seguir()                     // MP informa processed con PAY1, el mismo pago de la venta A
	e.seguir()

	e.quieroEstados(b.ID, "EsperandoPago/Timeout")
	var r struct {
		Revisar bool   `json:"revisar"`
		Motivo  string `json:"motivo"`
	}
	crudo := e.texto("SELECT respuesta_json FROM intento_cobro WHERE venta_id = ?", b.ID)
	if err := json.Unmarshal([]byte(crudo), &r); err != nil {
		t.Fatal(err)
	}
	if !r.Revisar || r.Motivo != "Ese pago de Mercado Pago ya está en otra venta. Revisalo en Mercado Pago." {
		t.Fatalf("respuesta_json = %s; quiero revisar=true y el motivo «ya está en otra venta»", crudo)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ? AND entidad_id = ?", servicio.AccionPagoQRNoCoincide, b.ID); n != 1 {
		t.Fatalf("auditorías PAGO_QR_NO_COINCIDE de la venta B = %d; quiero 1", n)
	}
	if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM outbox") != 1 ||
		e.contar("SELECT count(*) FROM pago WHERE venta_id = ?", b.ID) != 0 {
		t.Fatal("la venta B no puede tener PAGO ni outbox nuevos")
	}
}

// CU-01 Alt. D, RN-12, RN-14, CP-22 @PC-2, hallazgo 8: el cierre no vincula un processed (D6) cuyo pago
// ya está en otra venta, ni uno marcado Revisar.
func TestPasadoManual_CarreraD6Cierre_QR_Hallazgo8(t *testing.T) {
	t.Run("D6 con id_externo que aparece en otra venta: el cierre no vincula y queda 1 solo PAGO con ese id", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		a := e.escanear("7791111111111", 1) // venta A cobrada en Efectivo
		e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: totalQR, EfectivoRecibidoCentavos: cent(totalQR)})
		b, _ := e.vender()
		e.aManualQR()
		e.vuelveMP("processed")
		e.seguir() // D6: la venta B sigue abierta con el pago PAY1 sin cobrar
		e.quieroEstados(b.ID, "EnCurso/Timeout")
		// El mismo pago de MP queda registrado en la venta A después del D6.
		if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO pago
			(venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, id_externo, aprobado_manual, created_at)
			SELECT venta_id, turno_id, ?, 'QR', ?, 'APROBADO', 'mp:PAY1', 0, created_at FROM pago WHERE venta_id = ? LIMIT 1`,
			e.cuenta, totalQR, a.ID); err != nil {
			t.Fatal(err)
		}
		e.cobrar(dominio.TramoCobro{Medio: dominio.MedioQR, MontoCentavos: totalQR, CuentaCobroID: &e.cuenta})
		if n := e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:PAY1'"); n != 1 {
			t.Fatalf("PAGO con mp:PAY1 = %d; quiero 1", n)
		}
		if n := e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:PAY1' AND venta_id = ?", a.ID); n != 1 {
			t.Fatal("el pago con id_externo tiene que seguir siendo el de la venta A")
		}
		if n := e.contar("SELECT count(*) FROM pago WHERE venta_id = ? AND id_externo IS NULL", b.ID); n != 1 {
			t.Fatalf("PAGO de la venta B sin id_externo = %d; quiero 1", n)
		}
	})
	t.Run("D6 con Revisar (monto distinto): el cierre no vincula", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		b, _ := e.vender()
		e.aManualQR()
		e.vuelveMP("processed")
		e.mp.fijar(func() { e.mp.monto = 400_000 }) // MP informa $4.000, no $4.950
		e.seguir()
		e.quieroEstados(b.ID, "EnCurso/Timeout")
		if n := e.contar("SELECT count(*) FROM intento_cobro WHERE venta_id = ? AND json_extract(respuesta_json, '$.revisar') = 1", b.ID); n != 1 {
			t.Fatalf("intentos con revisar = %d; quiero 1", n)
		}
		e.cobrar(dominio.TramoCobro{Medio: dominio.MedioQR, MontoCentavos: totalQR, CuentaCobroID: &e.cuenta})
		if n := e.contar("SELECT count(*) FROM pago WHERE id_externo IS NOT NULL"); n != 0 {
			t.Fatalf("PAGO con id_externo = %d; quiero 0 (Revisar no se vincula)", n)
		}
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM outbox") != 1 {
			t.Fatal("quiero 1 PAGO y 1 outbox")
		}
	})
}

// RN-03, RF-06 @PC-2, hallazgo 9: con un tramo Aprobado y otro intento abierto no se cierra la venta.
func TestCobrarTicket_TramoAprobadoYOtroAbierto_ErrCobroEnCurso_Hallazgo9(t *testing.T) {
	e := nuevoEntornoQR(t)
	cuentaB := e.segundaCuentaQR("MP B", "almacen.b")
	v := e.escanear("7791111111111", 1)
	e.iniciarQR(e.cuenta, 200_000)
	e.aprobarTramo("PAY1")
	e.quieroEstados(v.ID, "EsperandoPago/Aprobado")
	e.mp.fijar(func() { e.mp.status = "created" })
	e.iniciarQR(cuentaB, 100_000) // 2.º intento abierto (EsperandoPago)
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")

	_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioEfectivo, MontoCentavos: 295_000, EfectivoRecibidoCentavos: cent(295_000)}}})
	if codigoPos(err) != "cobro_en_curso" {
		t.Fatalf("err = %v; quiero cobro_en_curso", err)
	}
	e.sinPagos()
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
}

// RF-47, RF-06, RN-04 @PC-2, hallazgo 11: si cualquier tramo del mixto pidió el ticket, el
// VentaConfirmada lleva imprimir = true aunque el último tramo no lo pida.
func TestCobroMixto_ImprimirSiAlgunTramoLoPidio_Hallazgo11(t *testing.T) {
	imprimirDelEvento := func(e *entornoQR) bool {
		t.Helper()
		var raw string
		if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT payload_json FROM outbox WHERE evento = 'VentaConfirmada'").Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var p struct {
			Imprimir bool `json:"imprimir"`
		}
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			t.Fatal(err)
		}
		return p.Imprimir
	}
	t.Run("QR (imprimir) + QR (sin imprimir)", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		cuentaB := e.segundaCuentaQR("MP B", "almacen.b")
		v := e.escanear("7791111111111", 1)
		e.iniciarQR(e.cuenta, 200_000) // Imprimir = true
		e.aprobarTramo("PAY1")
		e.mp.fijar(func() { e.mp.status = "created" })
		if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: cuentaB, MontoCentavos: 295_000, Imprimir: ptr(false)}); err != nil {
			t.Fatal(err)
		}
		e.aprobarTramo("PAY2")
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if !imprimirDelEvento(e) {
			t.Fatal("imprimir = false; quiero true (el 1.er tramo lo pidió)")
		}
	})
}
