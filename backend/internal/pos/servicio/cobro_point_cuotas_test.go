// CP-85, RF-53, RN-08, RN-14, RN-21, CU-05 (propuesta 0127, T-NUE-131): se comparan las cuotas elegidas en la caja con
// las que informó Mercado Pago. La venta se confirma igual; la caja avisa y queda una sola fila en la auditoría.
package servicio_test

import (
	"context"
	"testing"
	"time"

	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
)

const distintasSQL = "SELECT count(*) FROM log_auditoria WHERE accion = 'CUOTAS_DISTINTAS'"

func (e *entornoPoint) avisosCuotas() []servicio.AvisoCuotas {
	e.t.Helper()
	a, err := e.pos.AvisosCuotas(conCaja(e.t))
	if err != nil {
		e.t.Fatal(err)
	}
	return a
}

func (e *entornoPoint) pagarPoint(monto int64, cuotas int, pb dinero.PuntosBasicos) {
	e.t.Helper()
	e.iniciarPoint(monto, cuotas, pb)
	e.reloj.Avanzar(10 * time.Second)
	e.seguir()
}

func TestPointCuotas_Iguales_SinAviso_CP85(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	v := e.escanear(codPoint2, 1)
	e.pagarPoint(1_000_000, 3, 1200)
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	if p := e.tp.LlamadasCobro()[0]; p.MontoCentavos != 1_120_000 || p.Cuotas != 3 {
		t.Fatalf("pedido = %+v; quiero 1120000 en 3 cuotas", p)
	}
	if e.contar(distintasSQL) != 0 || len(e.avisosCuotas()) != 0 || len(e.avisos.de("cobro_point_cuotas")) != 0 {
		t.Fatal("avisó con las mismas cuotas")
	}
	ult := e.avisos.de("cobro_qr")
	if u := ult[len(ult)-1]; u["cuotas"] != float64(3) || u["cuotas_pagadas"] != float64(3) {
		t.Errorf("aviso cobro_qr = %v; quiero cuotas y cuotas_pagadas 3", u)
	}
}

func TestPointCuotas_Distintas_ConfirmaYAvisaUnaVez_CP85(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	e.tp.PagarEnCuotas(1)
	v := e.escanear(codPoint2, 1)
	e.iniciarPoint(1_000_000, 3, 1200)
	e.reloj.Avanzar(10 * time.Second)
	// La respuesta llega dos veces: otro servicio la entrega mientras esta vuelta ya consultó.
	entro := false
	e.tp.mu.Lock()
	e.tp.alConsultar = func() {
		if entro {
			return
		}
		entro = true
		if err := e.otroServicio().SeguirCobrosQR(t.Context()); err != nil {
			t.Error(err)
		}
	}
	e.tp.mu.Unlock()
	e.seguir()
	e.seguir()

	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	if e.contar("SELECT total_final_centavos FROM venta WHERE id = ?", v.ID) != 1_120_000 ||
		e.contar("SELECT count(*) FROM pago WHERE monto_centavos = 1120000 AND cuotas = 1") != 1 {
		t.Fatal("la venta va por 1120000 y el pago guarda 1 cuota")
	}
	if n := e.contar(distintasSQL + ` AND entidad = 'venta' AND autorizado_por IS NULL
		AND json_extract(detalle_json, '$.cuotas_elegidas') = 3 AND json_extract(detalle_json, '$.cuotas_pagadas') = 1
		AND json_extract(detalle_json, '$.recargo_centavos') = 120000`); n != 1 || e.contar(distintasSQL) != 1 {
		t.Fatalf("CUOTAS_DISTINTAS = %d; quiero 1", n)
	}
	if n := len(e.avisos.de("cobro_point_cuotas")); n != 1 {
		t.Fatalf("avisos por /ws = %d; quiero 1", n)
	}

	// El aviso queda hasta cerrarlo, también tras un reinicio, y no se mezcla con los pagos sin venta.
	e.reiniciar()
	a := e.avisosCuotas()
	if len(a) != 1 || a[0].VentaID != v.ID || a[0].CuotasElegidas != 3 || a[0].CuotasPagadas != 1 || a[0].RecargoCentavos != 120_000 {
		t.Fatalf("avisos = %+v", a)
	}
	if p, err := e.pos.PagosQRSinVenta(conCaja(t)); err != nil || len(p) != 0 {
		t.Fatalf("pagos sin venta = %+v, %v; quiero ninguno", p, err)
	}
	e.escanear(codPoint, 1) // no frena la venta siguiente
	if err := e.pos.EntenderPagoQRSinVenta(conCaja(t), a[0].IntentoID); err != nil {
		t.Fatal(err)
	}
	if n := len(e.avisosCuotas()); n != 0 {
		t.Fatalf("cerrado, quedan %d avisos", n)
	}
}

func TestPointCuotas_UnaElegida_CP85(t *testing.T) {
	for _, tc := range []struct {
		nombre string
		paga   int
		avisa  int
	}{{"debito o 1 pago", 1, 0}, {"sin informar", 0, 0}, {"en 6", 6, 1}} {
		t.Run(tc.nombre, func(t *testing.T) {
			e := nuevoEntornoPoint(t, "TEST-point-ok-1")
			e.tp.PagarEnCuotas(tc.paga)
			v := e.escanear(codPoint, 1)
			e.pagarPoint(495_000, 1, 0)
			e.quieroEstados(v.ID, "Confirmada/Aprobado")
			if e.contar(distintasSQL) != tc.avisa || len(e.avisosCuotas()) != tc.avisa {
				t.Fatalf("auditoría %d y avisos %d; quiero %d", e.contar(distintasSQL), len(e.avisosCuotas()), tc.avisa)
			}
			if quiero := max(tc.paga, 1); e.contar("SELECT cuotas FROM pago") != quiero {
				t.Errorf("cuotas del pago = %d; quiero %d", e.contar("SELECT cuotas FROM pago"), quiero)
			}
		})
	}
}

// Mercado Pago no informó las cuotas: no se compara y valen las elegidas.
func TestPointCuotas_SinInformar_GuardaLasElegidas_CP85(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	e.tp.PagarEnCuotas(0)
	e.escanear(codPoint2, 1)
	e.pagarPoint(1_000_000, 3, 1200)
	if e.contar("SELECT cuotas FROM pago") != 3 || e.contar(distintasSQL) != 0 {
		t.Fatal("tiene que guardar 3 cuotas y no avisar")
	}
}

func TestPointCuotas_CobroEnPartes_CP85(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-cuotas-1-ok") // el mismo efecto por el nombre del token, para make dev y e2e
	v := e.escanear(codPoint2, 1)
	e.pagarPoint(400_000, 3, 1500)
	e.quieroEstados(v.ID, "EsperandoPago/Aprobado")
	if e.contar(distintasSQL) != 1 || len(e.avisosCuotas()) != 1 {
		t.Fatal("un tramo con otras cuotas también avisa y queda auditado")
	}
	if _, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioEfectivo, MontoCentavos: 600_000, EfectivoRecibidoCentavos: cent(600_000)}}}); err != nil {
		t.Fatal(err)
	}
	if e.contar(distintasSQL) != 1 || e.contar("SELECT cuotas FROM pago WHERE medio = 'TARJETA'") != 1 {
		t.Fatal("al cerrar: una sola fila y el pago con 1 cuota")
	}
}

// RF-06, ADR 0094: devuelta la parte, el recargo ya no está cobrado y el aviso se va; la auditoría queda.
func TestPointCuotas_DevolverPartes_SacaElAviso_CP85(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-cuotas-1-ok")
	v := e.escanear(codPoint2, 1)
	e.pagarPoint(400_000, 3, 1500)
	if n := len(e.avisosCuotas()); n != 1 {
		t.Fatalf("antes de devolver hay %d avisos; quiero 1", n)
	}
	e.partes(t, v.ID, pinDuenoPrueba)
	if a := e.avisosCuotas(); len(a) != 0 {
		t.Fatalf("devuelta la parte, quedan avisos: %+v", a)
	}
	if e.contar(distintasSQL) != 1 || e.contar("SELECT count(*) FROM venta WHERE id = ? AND total_final_centavos = 1000000", v.ID) != 1 {
		t.Fatal("la auditoría queda y el ticket vuelve sin recargo")
	}
}

// CU-05: con el 429 del primer envío, el rechazo de la orden llega con la espera abierta. Se distingue de una tarjeta rechazada.
func TestPointCuotas_RechazoConLaEsperaAbierta_CU05(t *testing.T) {
	for _, tc := range []struct {
		nombre string
		cuotas int
		fallar func(*entornoPoint)
		quiero any
	}{
		{"orden rechazada en 3 cuotas", 3, func(e *entornoPoint) { e.tp.FallarCon(pagosdominio.ErrOrdenMPRechazada) }, true},
		{"orden rechazada en 1 cuota", 1, func(e *entornoPoint) { e.tp.FallarCon(pagosdominio.ErrOrdenMPRechazada) }, nil},
		{"tarjeta rechazada en 3 cuotas", 3, func(e *entornoPoint) { e.tp.ProgramarRechazo("Tarjeta rechazada.") }, nil},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			e := nuevoEntornoPoint(t, "TEST-point-limite5-1")
			v := e.escanear(codPoint2, 1)
			e.iniciarPoint(1_000_000, tc.cuotas, 1200)
			e.reloj.Avanzar(6 * time.Second)
			tc.fallar(e)
			e.seguir()
			e.quieroEstados(v.ID, "EnCurso/Rechazado")
			l := e.avisos.de("cobro_qr")
			if u := l[len(l)-1]; u["estado"] != "Rechazado" || u["cuotas_rechazadas"] != tc.quiero {
				t.Fatalf("aviso = %v; quiero cuotas_rechazadas %v", u, tc.quiero)
			}
		})
	}
}

// CU-05, alternativo «cuotas no aceptadas»: no se cobra y el ticket vuelve sin recargo.
func TestPointCuotas_NoAceptadas_CU05(t *testing.T) {
	for cuotas, quiero := range map[int]string{
		3: "Mercado Pago rechazó el cobro en 3 cuotas. Probá con otra cantidad u otro medio.",
		1: "Mercado Pago rechazó la orden.",
	} {
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		e.tp.FallarCon(pagosdominio.ErrOrdenMPRechazada)
		v := e.escanear(codPoint2, 1)
		_, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: cuotas, RecargoPB: 1200})
		if codigoPos(err) != "mp_orden_rechazada" || mensajePos(err) != quiero {
			t.Fatalf("%d cuotas: %v; quiero «%s»", cuotas, err, quiero)
		}
		e.quieroEstados(v.ID, "EnCurso/Rechazado")
		e.sinPagosNiAjustes(v.ID)
		if f, err := e.pos.UltimoCobroQRFallido(conCaja(t)); err != nil || f == nil || f.Mensaje != quiero {
			t.Fatalf("último fallido = %+v, %v", f, err)
		}
	}
}

// CP-22, RN-14: la recuperación lleva las mismas cuotas y el mismo monto que el pedido original.
func TestPointCuotas_Recuperacion_CP22(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-timeout-ok-1")
	e.escanear(codPoint2, 1)
	var orig *pagosdominio.PedidoTerminalCobro
	e.tp.mu.Lock()
	e.tp.overrideCon = func(ctx context.Context, p pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error) {
		orig = p.PedidoOriginal
		return e.tp.TerminalPoint.Consultar(ctx, p)
	}
	e.tp.mu.Unlock()
	e.pagarPoint(1_000_000, 3, 1200)
	p := e.tp.LlamadasCobro()[0]
	if orig == nil || orig.Cuotas != 3 || orig.MontoCentavos != p.MontoCentavos || orig.Vencimiento != p.Vencimiento || orig.ClaveIdempotencia != p.ClaveIdempotencia {
		t.Fatalf("recuperación = %+v; quiero igual a %+v", orig, p)
	}
}
