// T-PC2-03, correcciones de revisión: H1 a H5, H7, M1. RF-08, RN-03, RN-12,
// RN-21, CP-36.
package servicio_test

import (
	"strings"
	"testing"
	"time"

	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
)

// sinRespuesta lleva el cobro a Manual con Mercado Pago caído.
func (e *entornoQR) sinRespuesta() {
	e.t.Helper()
	e.mp.fijar(func() {
		e.mp.errConsultar, e.mp.errCancelar = pagosdominio.ErrMPSinConexion, pagosdominio.ErrMPSinConexion
	})
	for range 3 {
		e.seguir()
	}
	if _, err := e.pos.PasarCobroQRAManual(conCaja(e.t)); err != nil {
		e.t.Fatal(err)
	}
}

func (e *entornoQR) vuelveMP(status string) {
	e.mp.fijar(func() { e.mp.errConsultar, e.mp.errCancelar, e.mp.status = nil, nil, status })
}

func (e *entornoQR) sinVenta() []servicio.PagoQRSinVenta {
	e.t.Helper()
	l, err := e.pos.PagosQRSinVenta(conCaja(e.t))
	if err != nil {
		e.t.Fatal(err)
	}
	return l
}

func TestCobroQR_PagoSinVentaQuedaHastaEntendido_H1(t *testing.T) {
	e := nuevoEntornoQR(t)
	v, _ := e.vender()
	e.sinRespuesta()
	e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: totalQR, EfectivoRecibidoCentavos: cent(totalQR)})
	e.vuelveMP("processed")
	e.seguir()
	e.reiniciar()
	l := e.sinVenta()
	if len(l) != 1 || l[0].VentaID != v.ID || l[0].NumeroTicket != v.NumeroTicket || l[0].MontoCentavos != totalQR ||
		l[0].CuentaCobroID != e.cuenta || l[0].IntentoID == 0 || !strings.Contains(l[0].Mensaje, "sin venta") {
		t.Fatalf("sin venta = %+v", l)
	}
	for range 2 { // repetirlo no falla
		if err := e.pos.EntenderPagoQRSinVenta(conCaja(t), l[0].IntentoID); err != nil {
			t.Fatal(err)
		}
	}
	if l := e.sinVenta(); len(l) != 0 {
		t.Fatalf("tras Entendido = %+v", l)
	}
}

func TestCobroQR_PagoQueNoCoincide_H2(t *testing.T) {
	e := nuevoEntornoQR(t)
	v, _ := e.vender()
	e.mp.fijar(func() { e.mp.status, e.mp.monto = "processed", 100 })
	e.seguir()
	quiero := "Mercado Pago informa un pago de " + dinero.FormatearPantalla(100) + " y el cobro era de " +
		dinero.FormatearPantalla(totalQR) + ". Revisalo en Mercado Pago."
	ver := func() {
		t.Helper()
		a, err := e.pos.CobroQRActual(conCaja(t))
		if err != nil || a == nil || a.Mensaje != quiero || !a.RevisarPago {
			t.Fatalf("actual = %+v, %v", a, err)
		}
		for nombre, f := range map[string]func() error{
			"verificar": func() error { _, err := e.pos.VerificarCobroQR(conCaja(t)); return err },
			"cancelar":  func() error { _, err := e.pos.CancelarCobroQR(conCaja(t)); return err },
		} {
			err := f()
			if codigoPos(err) != "pago_no_coincide" || !strings.HasSuffix(err.Error(), quiero) {
				t.Fatalf("%s: err = %v", nombre, err)
			}
		}
	}
	ver()
	e.reiniciar()
	e.mp.fijar(func() { e.mp.errConsultar = pagosdominio.ErrMPSinConexion })
	for range 3 {
		e.seguir()
	}
	ver()
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRNoCoincide); n != 1 {
		t.Fatalf("auditorías = %d", n)
	}
	c, err := e.pos.PasarCobroQRAManual(conCaja(t))
	if err != nil || c.Mensaje != quiero {
		t.Fatalf("a mano = %+v, %v", c, err)
	}
	e.mp.fijar(func() { e.mp.errConsultar = nil })
	e.seguir()
	e.quieroEstados(v.ID, "EnCurso/Timeout")
	l, err := e.pos.PagosQRSinCobrar(conCaja(t))
	if err != nil || len(l) != 1 || strings.Contains(l[0].Mensaje, "no le cobres de otra forma") || l[0].Mensaje != quiero {
		t.Fatalf("D6 = %+v, %v", l, err)
	}
}

func TestCobroQR_EnvioInciertoNoQuedaRechazado_H3(t *testing.T) {
	t.Run("sin respuesta y después rechazo", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		e.mp.errCrear = pagosdominio.ErrMPSinConexion
		v, _ := e.vender()
		e.mp.fijar(func() { e.mp.errCrear = pagosdominio.ErrOrdenMPRechazada })
		e.seguir()
		e.quieroEstados(v.ID, "EsperandoPago/Timeout")
	})
	t.Run("rechazo al recuperar tras reiniciar", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v := e.escanear("7791111111111", 1)
		e.mp.alCrear = func() { panic("corte") }
		func() {
			defer func() { _ = recover() }()
			_, _ = e.pos.IniciarCobroQR(conCaja(t), e.pedido())
		}()
		e.mp.alCrear = nil
		e.mp.errCrear = pagosdominio.ErrMPTokenRechazado
		e.reiniciar()
		e.seguir()
		e.quieroEstados(v.ID, "EsperandoPago/Timeout")
	})
}

func TestCobroQR_TimeoutSinOrdenAvisaYAudita_H4(t *testing.T) {
	e := nuevoEntornoQR(t)
	e.mp.errCrear = pagosdominio.ErrMPSinConexion
	v, _ := e.vender()
	e.mp.fijar(func() { e.mp.errCrear = pagosdominio.ErrOrdenMPRechazada })
	e.seguir()
	e.seguir()
	e.seguir()
	e.quieroEstados(v.ID, "EnCurso/Cancelado")
	l := e.sinVenta()
	if len(l) != 1 || !strings.Contains(l[0].Mensaje, "revisá en Mercado Pago") {
		t.Fatalf("avisos pendientes = %+v", l)
	}
	if av := e.avisos.de("cobro_qr_sin_venta"); len(av) != 1 || av[0]["intento_id"] != float64(l[0].IntentoID) {
		t.Fatalf("ws = %v", av)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionCobroQRSinConfirmar); n != 1 {
		t.Fatalf("auditorías = %d", n)
	}
}

func TestCobroQR_EnvioTardioSeCancelaEnLaMismaVuelta_H5(t *testing.T) {
	e := nuevoEntornoQR(t)
	e.mp.errCrear = pagosdominio.ErrMPSinConexion
	v, _ := e.vender()
	e.reloj.Avanzar(11 * time.Minute)
	e.mp.fijar(func() { e.mp.errCrear = nil })
	e.seguir()
	e.quieroEstados(v.ID, "EnCurso/Cancelado")
	if len(e.mp.cancelaciones) != 1 {
		t.Fatalf("cancelaciones = %v", e.mp.cancelaciones)
	}
}

// Si esa cancelación falla, se reintenta pasado un margen tras el vencimiento.
func TestCobroQR_OrdenViejaSeVuelveACancelar_H5(t *testing.T) {
	e := nuevoEntornoQR(t)
	e.mp.errCrear = pagosdominio.ErrMPSinConexion
	v, _ := e.vender()
	e.reloj.Avanzar(11 * time.Minute)
	e.mp.fijar(func() { e.mp.errCrear, e.mp.errCancelar = nil, pagosdominio.ErrMPSinConexion })
	e.seguir()
	e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
	e.mp.fijar(func() { e.mp.errCancelar = nil })
	e.seguir()
	e.quieroEstados(v.ID, "EnCurso/Cancelado")
}

func TestCobroQR_MotivoFinalConsultable_H7_M1(t *testing.T) {
	e := nuevoEntornoQR(t)
	v, c := e.vender()
	if !c.Imprimir {
		t.Fatalf("cobro sin imprimir = %+v", c)
	}
	if u, err := e.pos.UltimoCobroQRFallido(conCaja(t)); err != nil || u != nil {
		t.Fatalf("con el cobro abierto = %+v, %v", u, err)
	}
	e.mp.fijar(func() { e.mp.status = "expired" })
	e.seguir()
	e.reiniciar()
	u, err := e.pos.UltimoCobroQRFallido(conCaja(t))
	if err != nil || u == nil || u.VentaID != v.ID || u.Estado != "Vencido" || u.Mensaje != "El cobro venció." || !u.Imprimir {
		t.Fatalf("último = %+v, %v", u, err)
	}
	e.mp.fijar(func() { e.mp.status = "created" })
	e.iniciar()
	c, err = e.pos.CancelarCobroQR(conCaja(t))
	if err != nil || c.Mensaje != "El cobro se canceló." {
		t.Fatalf("cancelado = %+v, %v", c, err)
	}
}
