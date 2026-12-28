// R2-1, CU-01 Alt. C @PC-2 (T-PC2-04, tanda 2): un intento Timeout sin orden
// (nunca se supo si Mercado Pago la cargó) se cierra solo pasado vence_en +
// margen (30 s), aunque la respuesta sea sin conexión, token rechazado o 429.
// Pasado ese margen la orden ya venció en Mercado Pago: no puede entrar un
// pago nuevo. Reloj falso, sin time.Sleep.
package servicio_test

import (
	"strings"
	"testing"
	"time"

	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
)

// aTimeoutSinOrden deja un intento en Timeout sin orden: Mercado Pago no
// contestó los 4 envíos.
func (e *entornoPoller) aTimeoutSinOrden() (int64, servicio.CobroQR) {
	e.t.Helper()
	v := e.escanear("7791111111111", 1)
	e.espia.fallar("crear", tokenA, pagosdominio.ErrMPSinConexion)
	c := e.iniciar()
	for range 3 {
		e.reloj.Avanzar(2 * time.Second)
		e.seguir()
	}
	e.quieroEstados(v.ID, "EsperandoPago/Timeout")
	return v.ID, c
}

func TestSeguidor_TimeoutSinOrden_PasadoVenceMasMargen_Cierra_R21(t *testing.T) {
	casos := []struct {
		nombre string
		err    error
	}{
		{"sin conexión", pagosdominio.ErrMPSinConexion},
		{"token rechazado", pagosdominio.ErrMPTokenRechazado},
		{"429", &pagosdominio.LimiteMP{Espera: 5 * time.Second}},
	}
	for _, k := range casos {
		t.Run(k.nombre, func(t *testing.T) {
			e := nuevoEntornoPoller(t)
			venta, c := e.aTimeoutSinOrden()
			e.espia.fallar("crear", tokenA, k.err)
			e.irA(c.VenceEn.Add(31 * time.Second))
			e.seguir()
			e.quieroEstados(venta, "EnCurso/Cancelado")
			if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionCobroQRSinConfirmar); n != 1 {
				t.Errorf("auditorías COBRO_QR_SIN_CONFIRMAR = %d; quiero 1", n)
			}
			l := e.sinVenta()
			if len(l) != 1 || !strings.Contains(l[0].Mensaje, "revisá en Mercado Pago") {
				t.Errorf("aviso pendiente = %+v; quiero «revisá en Mercado Pago»", l)
			}
			// RF-08: la caja lo distingue de un cobro cancelado, que sí dice «No se cobró».
			av := e.avisos.de("cobro_qr")
			if len(av) == 0 || av[len(av)-1]["estado"] != "Cancelado" || av[len(av)-1]["sin_confirmar"] != true {
				t.Errorf("último cobro_qr = %v; quiero Cancelado con sin_confirmar", av)
			}
			// Libera la cuenta: se puede abrir otro cobro.
			if n := e.contar("SELECT count(*) FROM intento_cobro WHERE estado IN ('Creado','EsperandoPago','Timeout')"); n != 0 {
				t.Errorf("intentos abiertos = %d; quiero 0", n)
			}
		})
	}
}

// R2-1, límite: vence_en + 30 s exactos no cierra; un segundo más, sí.
func TestSeguidor_TimeoutSinOrden_ANTESDelMargen_NoCierra_R21(t *testing.T) {
	casos := []struct {
		nombre string
		desde  time.Duration // respecto de vence_en
		cierra bool
	}{
		{"antes del vencimiento", -time.Minute, false},
		{"justo al vencimiento", 0, false},
		{"vence_en + 29 s", 29 * time.Second, false},
		{"vence_en + 30 s exactos", 30 * time.Second, false},
		{"vence_en + 31 s", 31 * time.Second, true},
	}
	for _, k := range casos {
		t.Run(k.nombre, func(t *testing.T) {
			e := nuevoEntornoPoller(t)
			venta, c := e.aTimeoutSinOrden()
			e.irA(c.VenceEn.Add(k.desde))
			e.seguir()
			quiero := "EsperandoPago/Timeout"
			if k.cierra {
				quiero = "EnCurso/Cancelado"
			}
			e.quieroEstados(venta, quiero)
		})
	}
}

// CU-01 Alt. D, RN-12, RN-14, RN-21, CP-22, Notas 1, 2 y 5 (QR): el processed del QR pasado a mano llega
// antes o después del cierre, con venta cancelada, cobrada en Efectivo, parcial o vencida.
func TestPasadoManual_CarreraD6Cierre_QR(t *testing.T) {
	manualTotal := func(e *entornoQR) dominio.TramoCobro {
		return dominio.TramoCobro{Medio: dominio.MedioQR, MontoCentavos: totalQR, CuentaCobroID: &e.cuenta}
	}
	efectivoTotal := dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: totalQR, EfectivoRecibidoCentavos: cent(totalQR)}

	t.Run("antes del cierre (D6): el cierre vincula en el acto", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.aManualQR()
		e.vuelveMP("processed")
		e.seguir()
		e.quieroEstados(v.ID, "EnCurso/Timeout")
		e.cobrar(manualTotal(e))
		e.quieroEstados(v.ID, "Confirmada/Aprobado") // sin otra vuelta del seguidor
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:PAY1' AND aprobado_manual = 1 AND medio = 'QR'") != 1 ||
			e.contar("SELECT count(*) FROM outbox") != 1 || len(e.avisos.de("cobro_qr_sin_venta")) != 0 {
			t.Fatal("tiene que quedar 1 PAGO con id_externo, 1 outbox y ningún aviso sin venta")
		}
		e.seguir()
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRSinVenta) != 0 {
			t.Fatal("el seguidor tocó algo ya vinculado")
		}
	})
	t.Run("después del cierre: vincula el seguidor", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.aManualQR()
		e.cobrar(manualTotal(e))
		e.vuelveMP("processed")
		e.seguir()
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:PAY1' AND aprobado_manual = 1") != 1 ||
			e.contar("SELECT count(*) FROM outbox") != 1 || len(e.avisos.de("cobro_qr_sin_venta")) != 0 {
			t.Fatal("tiene que quedar 1 PAGO con id_externo y 1 outbox")
		}
	})
	t.Run("cierre en Efectivo con el pago ya llegado: D1 auditado una sola vez", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.aManualQR()
		e.vuelveMP("processed")
		e.seguir()
		e.cobrar(efectivoTotal)
		e.seguir()
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRSinVenta); n != 1 {
			t.Fatalf("auditorías PAGO_QR_SIN_VENTA = %d; quiero 1", n)
		}
		if l := e.sinVenta(); len(l) != 1 || l[0].MontoCentavos != totalQR {
			t.Fatalf("aviso sin venta = %+v; quiero 1 por %d", l, totalQR)
		}
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM pago WHERE id_externo IS NOT NULL") != 0 {
			t.Fatal("el pago de MP no puede quedar como PAGO de la venta cobrada en Efectivo")
		}
	})
	t.Run("venta Cancelada antes del processed: D1, Timeout pasa a Aprobado con aviso", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.aManualQR()
		if _, err := e.pos.CancelarTicket(conCaja(t), "se fue"); err != nil { // sin pago llegado todavía: F11 se permite
			t.Fatalf("F11 con un Timeout sin pago: %v", err)
		}
		e.vuelveMP("processed")
		e.seguir()
		e.seguir()
		e.quieroEstados(v.ID, "Cancelada/Aprobado")
		e.sinPagos()
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRSinVenta); n != 1 {
			t.Fatalf("auditorías PAGO_QR_SIN_VENTA = %d; quiero 1", n)
		}
		if l := e.sinVenta(); len(l) != 1 || l[0].VentaID != v.ID || l[0].MontoCentavos != totalQR {
			t.Fatalf("aviso sin venta = %+v", l)
		}
	})
	t.Run("D6 y después F11: no se cancela", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.aManualQR()
		e.vuelveMP("processed")
		e.seguir()
		_, err := e.pos.CancelarTicket(conCaja(t), "se fue")
		if codigoPos(err) != "pago_sin_cerrar" || mensajePos(err) != msjPagoSinCerrar4950 {
			t.Fatalf("F11 con D6 = %v; quiero pago_sin_cerrar «%s»", err, msjPagoSinCerrar4950)
		}
		e.quieroEstados(v.ID, "EnCurso/Timeout")
	})
	t.Run("pausada antes del processed: retomar no cae en pago_sin_cerrar (Nota 3)", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.aManualQR()
		if _, err := e.pos.PausarTicketEnCurso(conCaja(t)); err != nil {
			t.Fatalf("pausar sin pago llegado: %v", err)
		}
		e.vuelveMP("processed")
		e.seguir()
		if l, err := e.pos.PagosQRSinCobrar(conCaja(t)); err != nil || len(l) != 1 || l[0].VentaID != v.ID {
			t.Fatalf("D6 sobre Pausada = %+v, %v", l, err)
		}
		if _, err := e.pos.RetomarTicketEnEspera(conCaja(t), v.ID); err != nil {
			t.Fatalf("retomar con D6: %v", err)
		}
		e.cobrar(manualTotal(e))
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:PAY1' AND aprobado_manual = 1") != 1 {
			t.Fatal("no vinculó el pago")
		}
	})
	t.Run("ticket editado antes del processed: el cierre cierra igual y el monto viejo va a D1 (Nota 2)", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.aManualQR()
		v2, err := e.pos.EscanearCodigo(conCaja(t), servicio.EscanearPedido{Codigo: "7791111111111", Origen: dominio.OrigenLector, Multiplicador: 1})
		if err != nil {
			t.Fatalf("editar con un Timeout sin pago: %v", err)
		}
		if v2.TotalFinalCentavos != 2*totalQR {
			t.Fatalf("total = %d; quiero %d", v2.TotalFinalCentavos, 2*totalQR)
		}
		e.vuelveMP("processed") // MP informa 495000: ya no coincide con ningún tramo
		e.seguir()
		e.cobrar(dominio.TramoCobro{Medio: dominio.MedioQR, MontoCentavos: 2 * totalQR, CuentaCobroID: &e.cuenta})
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if n := e.contar("SELECT count(*) FROM pago WHERE id_externo IS NOT NULL"); n != 0 {
			t.Fatalf("PAGO con id_externo = %d; quiero 0 (monto distinto)", n)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRSinVenta); n != 1 {
			t.Fatalf("D1 auditados = %d; quiero 1", n)
		}
	})
	t.Run("parcial: otro QR aprobado y el tramo manual en la cuenta del Timeout (Nota 1)", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		cuentaB := e.segundaCuentaQR("MP B", "almacen.b")
		v := e.escanear("7791111111111", 1)
		e.iniciarQR(cuentaB, 200_000)
		e.aprobarTramo("PAYB") // tramo 1 Aprobado: la venta sigue EsperandoPago
		e.mp.fijar(func() { e.mp.status = "created" })
		e.iniciarQR(e.cuenta, 295_000)
		e.sinRespuesta()
		e.quieroEstados(v.ID, "EsperandoPago/Timeout")
		if a, err := e.pos.CobroQRActual(conCaja(t)); err != nil || a != nil {
			t.Fatalf("actual con el Timeout pasado a mano = %+v, %v; quiero nil", a, err)
		}
		res := e.cobrar(dominio.TramoCobro{Medio: dominio.MedioQR, MontoCentavos: 295_000, CuentaCobroID: &e.cuenta})
		if res.Venta.Estado != dominio.VentaConfirmada {
			t.Fatalf("venta = %+v", res.Venta)
		}
		e.vuelveMP("processed")
		e.mp.fijar(func() { e.mp.pagoID = "PAYA" })
		e.seguir()
		e.seguir()
		if e.contar("SELECT count(*) FROM pago") != 2 || e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:PAYA' AND aprobado_manual = 1 AND monto_centavos = 295000") != 1 ||
			e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:PAYB' AND aprobado_manual = 0 AND monto_centavos = 200000") != 1 ||
			e.contar("SELECT count(*) FROM outbox") != 1 {
			t.Fatal("tienen que ser 2 PAGO (uno integrado, uno vinculado) y 1 outbox")
		}
	})
	t.Run("al vencer el Timeout, un processed devuelto por la consulta no va directo a Cancelado (Nota 5)", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.aManualQR()
		e.vuelveMP("created")
		e.mp.fijar(func() { e.mp.errCancelar = pagosdominio.ErrOrdenMPRechazada })
		e.mp.alCancelar = func() { e.mp.fijar(func() { e.mp.status = "processed" }) }
		e.reloj.Avanzar(10*time.Minute + 31*time.Second)
		e.seguir()
		e.quieroEstados(v.ID, "EnCurso/Timeout") // D6: sigue abierto hasta cobrar con esa cuenta
		if l, err := e.pos.PagosQRSinCobrar(conCaja(t)); err != nil || len(l) != 1 {
			t.Fatalf("D6 = %+v, %v", l, err)
		}
		e.cobrar(manualTotal(e))
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:PAY1' AND aprobado_manual = 1") != 1 {
			t.Fatal("no vinculó el pago")
		}
	})
}
