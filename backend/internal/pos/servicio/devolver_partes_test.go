package servicio_test

import (
	"errors"
	"testing"
	"time"

	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/registro"
)

func (e *entornoPoint) partes(t *testing.T, ventaID int64, pin string) []servicio.DevolucionTramo {
	t.Helper()
	l, err := e.pos.DevolverPartesYSalir(conCaja(t), ventaID, registro.Secreto(pin))
	if err != nil {
		t.Fatalf("DevolverPartesYSalir: %v", err)
	}
	return l
}

// armarMixto deja la venta de $10.000 con Point 4.000 (+10 %) y QR 3.000 aprobados.
func armarMixto(t *testing.T) (*entornoPoint, dominio.Venta) {
	t.Helper()
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	cuentaQR := e.cuentaQR("MP QR")
	v := e.escanear(codPoint2, 1)
	e.iniciarPoint(400_000, 2, 1000)
	e.reloj.Avanzar(10 * time.Second)
	e.seguir()
	if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: cuentaQR, MontoCentavos: 300_000}); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(10 * time.Second)
	e.seguir()
	e.quieroEstados(v.ID, "EsperandoPago/Aprobado")
	return e, v
}

// RF-06, RF-33, RN-21 (T-NUE-17): salir de un cobro mixto devuelve por API las partes ya cobradas, con PIN,
// deja el ticket EnCurso sin el recargo y no deja pagos ni factura. Repetirlo no devuelve dos veces.
func TestDevolverPartesYSalir_PointYQR(t *testing.T) {
	e, v := armarMixto(t)

	if _, err := e.pos.DevolverPartesYSalir(conCaja(t), v.ID, ""); !errors.Is(err, dominio.ErrPINRequerido) {
		t.Fatalf("sin PIN = %v; quiero pin_requerido", err)
	}
	e.quieroEstados(v.ID, "EsperandoPago/Aprobado")

	l := e.partes(t, v.ID, pinDuenoPrueba)
	if len(l) != 2 || l[0].Estado != servicio.DevolucionDevuelta || l[1].Estado != servicio.DevolucionDevuelta ||
		l[0].MontoCentavos != 440_000 || l[1].MontoCentavos != 300_000 {
		t.Fatalf("devoluciones = %+v", l)
	}
	if e.contar("SELECT total_final_centavos FROM venta WHERE id = ? AND estado = 'EnCurso'", v.ID) != 1_000_000 ||
		e.contar("SELECT ajustes_centavos FROM venta WHERE id = ?", v.ID) != 0 {
		t.Fatal("el ticket tiene que volver a EnCurso sin el recargo")
	}
	if e.contar("SELECT count(*) FROM pago") != 0 || e.contar("SELECT count(*) FROM outbox") != 0 ||
		e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PARTES_COBRO_DEVUELTAS'") != 1 {
		t.Fatal("sin PAGO ni evento, y una sola auditoría")
	}
	if rep := e.partes(t, v.ID, pinDuenoPrueba); len(rep) != 2 || e.contar("SELECT count(*) FROM devolucion_tramo") != 2 {
		t.Fatalf("repetido = %+v", rep)
	}
	if st, err := e.pos.EstadoCobroTicket(conCaja(t)); err != nil || st != nil {
		t.Fatalf("estado del cobro = %+v, %v; quiero nil", st, err)
	}
	// El ticket se cobra de nuevo entero, sin contar lo devuelto.
	e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 1_000_000, EfectivoRecibidoCentavos: cent(1_000_000)})
	if e.contar("SELECT sum(monto_centavos) FROM pago") != 1_000_000 || e.contar("SELECT count(*) FROM pago") != 1 {
		t.Fatal("el cierre tiene que ser solo el efectivo")
	}
}

// Sin respuesta de Mercado Pago la devolución queda PENDIENTE: el ticket igual vuelve, no se puede dar por
// hecha a mano y al reintentar se consulta y se completa.
func TestDevolverPartesYSalir_SinConexionYReintento(t *testing.T) {
	e, v := armarMixto(t)
	e.tp.FallarCon(pagosdominio.ErrMPSinConexion)

	l := e.partes(t, v.ID, pinDuenoPrueba)
	if l[0].Estado != servicio.DevolucionPendiente || l[1].Estado != servicio.DevolucionDevuelta {
		t.Fatalf("devoluciones = %+v; quiero el Point pendiente y el QR devuelto", l)
	}
	if e.contar("SELECT count(*) FROM venta WHERE id = ? AND estado = 'EnCurso'", v.ID) != 1 {
		t.Fatal("la venta tiene que volver a EnCurso")
	}
	if pend, err := e.pos.DevolucionesPendientes(conCaja(t)); err != nil || len(pend) != 1 {
		t.Fatalf("pendientes = %+v, %v", pend, err)
	}
	if _, err := e.pos.MarcarParteDevueltaAMano(conCaja(t), l[0].ID); err == nil {
		t.Fatal("una pendiente no se marca a mano")
	}
	e.tp.ApruebaSiempre()
	d, err := e.pos.ReintentarDevolucionParte(conCaja(t), l[0].ID)
	if err != nil || d.Estado != servicio.DevolucionDevuelta {
		t.Fatalf("reintento = %+v, %v", d, err)
	}
}

// Una transferencia no se devuelve por API: queda para hacer a mano y se marca una sola vez.
func TestDevolverPartesYSalir_TransferenciaAMano(t *testing.T) {
	e := nuevoEntornoTransf(t)
	v := e.escanear(codTransf, 1) // $13.000
	e.iniciarTransf(e.cuentaT, 800_000)
	t0 := e.reloj.Ahora()
	e.mpp.agregar(e.pago(1003, t0.Add(10*time.Second), 800_000))
	e.irA(t0.Add(10 * time.Second))
	e.seguir()
	if _, err := e.confirmar(1003); err != nil {
		t.Fatal(err)
	}
	l, err := e.pos.DevolverPartesYSalir(conCaja(t), v.ID, registro.Secreto(pinDuenoPrueba))
	if err != nil || len(l) != 1 || l[0].Estado != servicio.DevolucionAMano || l[0].Modo != "MANUAL" {
		t.Fatalf("devolución = %+v, %v", l, err)
	}
	for range 2 {
		if d, err := e.pos.MarcarParteDevueltaAMano(conCaja(t), l[0].ID); err != nil || d.Estado != servicio.DevolucionHechaAMano {
			t.Fatalf("marcar = %+v, %v", d, err)
		}
	}
	if e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PARTE_COBRO_DEVUELTA_A_MANO'") != 1 {
		t.Fatal("se audita una sola vez")
	}
	if _, err := e.base.Escritor().ExecContext(t.Context(), "DELETE FROM devolucion_tramo"); err == nil {
		t.Fatal("la tabla es de solo agregado")
	}
}
